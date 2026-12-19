package core_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// buyerLog запоминает покупателя и описание из каждого запроса к кассе.
type buyerLog struct {
	mu    sync.Mutex
	got   []core.PayBuyer
	descs []string
}

func (b *buyerLog) note(p core.Payment) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.got = append(b.got, p.Buyer)
	b.descs = append(b.descs, p.Description)
}

func (b *buyerLog) descriptions() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.descs...)
}

func (b *buyerLog) all() []core.PayBuyer {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]core.PayBuyer(nil), b.got...)
}

// Кассы, которые запоминают покупателя: обычный счёт, счёт с сохранением способа и подписка кассы.
type plainBuyer struct {
	*gatewaytest.Fake
	log *buyerLog
}

func (g plainBuyer) Create(ctx context.Context, p core.Payment) (core.Invoice, error) {
	g.log.note(p)
	return g.Fake.Create(ctx, p)
}

type savingBuyer struct {
	*gatewaytest.FakeRecurrer
	log *buyerLog
}

func (g savingBuyer) CreateSaving(ctx context.Context, p core.Payment) (core.Invoice, error) {
	g.log.note(p)
	return g.FakeRecurrer.CreateSaving(ctx, p)
}

type subBuyer struct {
	*gatewaytest.FakeSubscriber
	log *buyerLog
}

func (g subBuyer) CreateSubscription(ctx context.Context, p core.Payment, days int) (core.Invoice, error) {
	g.log.note(p)
	return g.FakeSubscriber.CreateSubscription(ctx, p, days)
}

// downBuyer это касса, которая падает при создании счёта: её ошибка уходит в журнал.
type downBuyer struct{ plainBuyer }

func (g downBuyer) Create(ctx context.Context, p core.Payment) (core.Invoice, error) {
	g.log.note(p)
	return core.Invoice{}, errors.New("касса упала")
}

// buyerEnv это ядро с кассой mode и журналом в буфере.
func buyerEnv(t *testing.T, mode string) (*recEnv, *buyerLog, *bytes.Buffer) {
	t.Helper()
	e := newRecEnv(t)
	log := &buyerLog{}
	var g core.Gateway
	switch mode {
	case "счёт":
		g = plainBuyer{Fake: &gatewaytest.Fake{Secret: "s", Paid: map[string]bool{}}, log: log}
	case "счёт с сохранением":
		g = savingBuyer{FakeRecurrer: gatewaytest.NewFakeRecurrer("s"), log: log}
	case "подписка кассы":
		g = subBuyer{FakeSubscriber: gatewaytest.NewFakeSubscriber("s"), log: log}
	case "касса упала":
		g = downBuyer{plainBuyer{Fake: &gatewaytest.Fake{Secret: "s", Paid: map[string]bool{}}, log: log}}
	}
	var out bytes.Buffer
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{g}, Methods: e.cfg, Log: slog.New(slog.NewTextHandler(&out, nil))})
	return e, log, &out
}

// buyerUser заводит абонента: с Telegram, по почте (подтверждённой или нет) или с тем и другим.
func buyerUser(t *testing.T, e *recEnv, tg int64, email string, verified bool) core.User {
	t.Helper()
	ctx := context.Background()
	if email == "" {
		u, err := e.c.Register(ctx, tg, "", "ru")
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	u := core.User{TgID: tg, Email: email, Lang: "ru", RefCode: "b" + strconv.FormatInt(tg, 10), CreatedAt: t0}
	if verified {
		u.EmailVerifiedAt = t0
	}
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		var err error
		u.ID, err = tx.CreateUser(u)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// payAs создаёт платёж в кассе выбранным путём: обычный счёт или с согласием на автоплатёж.
func (e *recEnv) payAs(t *testing.T, mode string, userID int64) (core.Payment, error) {
	t.Helper()
	ctx := context.Background()
	if mode == "счёт" || mode == "касса упала" {
		p, _, err := e.c.CreatePayment(ctx, userID, "fake", price)
		return p, err
	}
	req := core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price}
	p, _, err := e.c.CreateSavingPayment(ctx, userID, "fake", price, "", req)
	return p, err
}

// Касса получает устойчивый адрес покупателя и его номер у нас: Telegram ID с доменом telegram.org, иначе
// подтверждённая почта, иначе пусто. Тот же адрес во втором платеже. В базе и в ответе ядра покупателя нет.
func TestPaymentBuyer(t *testing.T) {
	users := []struct {
		name     string
		tg       int64
		email    string
		verified bool
		want     string
	}{
		{"абонент с Telegram", 5512345678, "", false, "5512345678@telegram.org"},
		{"абонент по почте", 0, "ivan@example.com", true, "ivan@example.com"},
		{"Telegram и почта", 5512345679, "petr@example.com", true, "5512345679@telegram.org"},
		{"почта не подтверждена", 0, "nobody@example.com", false, ""},
	}
	for _, mode := range []string{"счёт", "счёт с сохранением", "подписка кассы"} {
		for _, uc := range users {
			t.Run(mode+": "+uc.name, func(t *testing.T) {
				e, log, out := buyerEnv(t, mode)
				u := buyerUser(t, e, uc.tg, uc.email, uc.verified)
				for range 2 {
					p, err := e.payAs(t, mode, u.ID)
					if err != nil {
						t.Fatal(err)
					}
					if p.Buyer != (core.PayBuyer{}) || e.st.Payment(p.ID).Buyer != (core.PayBuyer{}) {
						t.Fatal("покупатель вышел из ядра или записан в базу")
					}
				}
				got := log.all()
				want := core.PayBuyer{Email: uc.want, UserRef: strconv.FormatInt(u.ID, 10)}
				if len(got) != 2 || got[0] != want || got[1] != want {
					t.Fatalf("касса получила %d запросов, покупатель не тот или разный (%s)", len(got), uc.name)
				}
				if uc.want != "" && strings.Contains(out.String(), uc.want) {
					t.Fatal("адрес покупателя в журнале")
				}
			})
		}
	}
}

// Касса упала: в журнале запись с номером платежа, адреса покупателя в ней нет.
func TestPaymentBuyerNotLogged(t *testing.T) {
	e, log, out := buyerEnv(t, "касса упала")
	u := buyerUser(t, e, 5512345678, "ivan@example.com", true)
	if _, err := e.payAs(t, "касса упала", u.ID); !errors.Is(err, core.ErrGatewayDown) {
		t.Fatalf("ждали ErrGatewayDown, получили %v", err)
	}
	if got := log.all(); len(got) != 1 || got[0].Email == "" {
		t.Fatal("касса не получила покупателя")
	}
	text := out.String()
	if !strings.Contains(text, "касса не создала счёт") {
		t.Fatalf("сбоя кассы нет в журнале: %q", text)
	}
	for _, s := range []string{"telegram.org", "5512345678", "ivan@example.com"} {
		if strings.Contains(text, s) {
			t.Fatal("адрес покупателя в журнале")
		}
	}
}

// Платёж подписки кассы несёт описание для формы оплаты: текст recurring.sub_description с названием тарифа
// на языке абонента, без редактора текстов название тарифа. Обычный счёт и счёт с сохранением способа описания
// не несут: его пишет сама касса.
func TestSubscriptionDescription(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ lang, want string }{{"ru", "Подписка «Месяц»"}, {"en", "“Месяц” subscription"}} {
		t.Run(tc.lang, func(t *testing.T) {
			e, log, _ := buyerEnv(t, "подписка кассы")
			g := subBuyer{FakeSubscriber: gatewaytest.NewFakeSubscriber("s"), log: log}
			e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
				Gateways: []core.Gateway{g}, Methods: e.cfg, Texts: coretest.NewTexts(t)})
			u, err := e.c.Register(ctx, 3003, "", tc.lang)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.payAs(t, "подписка кассы", u.ID); err != nil {
				t.Fatal(err)
			}
			if got := log.descriptions(); len(got) != 1 || got[0] != tc.want {
				t.Fatalf("описание подписки %q, ждали %q", got, tc.want)
			}
		})
	}
	for mode, want := range map[string]string{"подписка кассы": "Месяц", "счёт": "", "счёт с сохранением": ""} {
		t.Run(mode, func(t *testing.T) {
			e, log, _ := buyerEnv(t, mode)
			if _, err := e.payAs(t, mode, e.user.ID); err != nil {
				t.Fatal(err)
			}
			if got := log.descriptions(); len(got) != 1 || got[0] != want {
				t.Fatalf("описание %q, ждали %q", got, want)
			}
		})
	}
}
