package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/stars"
)

// emailEnv это окружение с абонентом без Telegram и подключённой почтой.
type emailEnv struct {
	*env
	mail *coretest.Mailer
	u    core.User
}

func newEmailEnv(t *testing.T) *emailEnv {
	t.Helper()
	st := newStore(t)
	e := &env{st: st, clock: coretest.NewClock(t0), cfg: newConfig(t),
		panel: coretest.NewPanel(), notes: &coretest.Notifier{Users: st}}
	m := &coretest.Mailer{}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Mailer: m, OwnerID: owner})
	var id int64
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{Email: "ivan@example.com", EmailVerifiedAt: t0, Lang: "ru", RefCode: "mail1", CreatedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := e.st.User(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	e.user = u
	return &emailEnv{env: e, mail: m, u: u}
}

// Почтовый абонент покупает подписку: в панели он называется e<номер> не короче трёх знаков (e01), подтверждение
// уходит письмом, не в Telegram.
func TestEmailUserBuys(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	sub, err := e.c.Sub(ctx, e.u.ID)
	if err != nil || sub.PanelUUID == "" {
		t.Fatalf("подписка не попала в панель: %+v (%v)", sub, err)
	}
	pu, ok := e.panel.User(mailName(e.u.ID))
	if !ok || e.u.ID >= 10 {
		t.Fatalf("в панели нет абонента %s", mailName(e.u.ID))
	}
	if pu.TgID != 0 {
		t.Fatal("в панель ушёл Telegram ID у абонента без Telegram")
	}
}

func TestEmailUserNotifiedByMailOnly(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if err := e.c.SendToUser(ctx, core.AsActor(owner), e.u.ID, "привет"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if len(e.notes.ToUsers) != 0 {
		t.Fatalf("абоненту без Telegram ушло сообщение бота: %+v", e.notes.ToUsers)
	}
	msgs := e.mail.Messages()
	if len(msgs) != 1 || msgs[0].To != "ivan@example.com" || msgs[0].Key != "notify.support_reply" || msgs[0].Lang != "ru" {
		t.Fatalf("письмо не то: %+v", msgs)
	}
}

func TestMailTaskKeepsUntilSent(t *testing.T) {
	e := newEmailEnv(t)
	if err := e.c.SendToUser(context.Background(), core.AsActor(owner), e.u.ID, "привет"); err != nil {
		t.Fatal(err)
	}
	e.mail.Fail = errors.New("smtp упал")
	e.process(t)
	if e.st.Pending(core.KindMail) != 1 {
		t.Fatal("упавшее письмо не осталось в очереди")
	}
	e.mail.Fail = nil
	e.clock.Add(time.Minute)
	e.process(t)
	if len(e.mail.Messages()) != 1 || e.st.Pending(core.KindMail) != 0 {
		t.Fatalf("письмо не ушло после повтора: %+v", e.mail.Messages())
	}
}

// Почта выключена: задача письма закрывается, очередь не копит письма, которые никто не отправит.
func TestMailTaskDroppedWhenMailOff(t *testing.T) {
	e := newEmailEnv(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	if err := c.SendToUser(context.Background(), core.AsActor(owner), e.u.ID, "привет"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if e.st.Pending(core.KindMail) != 0 {
		t.Fatal("задача письма осталась при выключенной почте")
	}
}

func TestTelegramUserGetsNoMailByDefault(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	var id int64
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{TgID: 77, Email: "tg@example.com", EmailVerifiedAt: t0, Lang: "ru", RefCode: "mail2", CreatedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.SendToUser(ctx, core.AsActor(owner), id, "привет"); err != nil {
		t.Fatal(err)
	}
	for _, task := range e.st.Tasks() {
		if task.Kind == core.KindMail {
			t.Fatal("абоненту с Telegram письмо поставлено без его выбора")
		}
	}
}

func TestEmailUserTrialOffByDefault(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if _, err := e.c.Trial(ctx, e.u.ID); !errors.Is(err, core.ErrTrialOff) {
		t.Fatalf("пробный почтовому абоненту: ждали ErrTrialOff, получили %v", err)
	}
	if e.c.TrialOpen(e.u, false) {
		t.Fatal("кнопка пробного открыта почтовому абоненту")
	}
	if err := e.cfg.Set("trial.email", "true"); err != nil {
		t.Fatal(err)
	}
	if !e.c.TrialOpen(e.u, false) {
		t.Fatal("trial.email включён, а пробный закрыт")
	}
	if _, err := e.c.Trial(ctx, e.u.ID); err != nil {
		t.Fatalf("пробный при trial.email: %v", err)
	}
}

// Подписку на канал проверяют по Telegram ID: абоненту без Telegram при заданном trial.channel пробный
// не предлагается, а на запрос ядро отвечает «пробный недоступен».
func TestEmailUserTrialClosedByChannel(t *testing.T) {
	e := newEmailEnv(t)
	for k, v := range map[string]string{"trial.email": "true", "trial.channel": "@chan"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Channels: yesChannel{}, OwnerID: owner})
	if c.TrialOpen(e.u, false) {
		t.Fatal("канал задан, а абоненту без Telegram пробный предложен")
	}
	if _, err := c.Trial(context.Background(), e.u.ID); !errors.Is(err, core.ErrTrialOff) {
		t.Fatalf("канал задан, а у абонента нет Telegram: ждали ErrTrialOff, получили %v", err)
	}
	// Платный пробный канал не проверяет: в режиме both он остаётся.
	for k, v := range map[string]string{"trial.mode": "both", "trial.price": "1000", "trial.paid_days": "3"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if !c.TrialOpen(e.u, false) {
		t.Fatal("режим both: платный пробный закрыт абоненту без Telegram")
	}
	if _, err := c.Trial(context.Background(), e.u.ID); !errors.Is(err, core.ErrTrialOff) {
		t.Fatalf("режим both: пробный без оплаты абоненту без Telegram, ждали ErrTrialOff, получили %v", err)
	}
}

type yesChannel struct{}

func (yesChannel) IsMember(context.Context, string, int64) (bool, error) { return true, nil }

// Событие панели с именем e<номер> находит абонента без Telegram только с совпадающим пользователем панели.
func TestPanelEventFindsEmailUser(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	sub, err := e.c.Sub(ctx, e.u.ID)
	if err != nil || sub.PanelUUID == "" {
		t.Fatalf("подписка не в панели: %+v %v", sub, err)
	}
	name := mailName(e.u.ID)
	for _, wrong := range []string{"", "чужой-uuid"} {
		before := e.st.Pending(core.KindMail)
		if err := e.c.HandlePanelEvent(ctx, core.PanelEvent{Scope: "user", Name: core.EventTrafficLimited, Username: name, PanelUUID: wrong}); err != nil {
			t.Fatal(err)
		}
		if e.st.Pending(core.KindMail) != before {
			t.Fatalf("событие с uuid %q принято по одному имени", wrong)
		}
	}
	if err := e.c.HandlePanelEvent(ctx, core.PanelEvent{Scope: "user", Name: core.EventTrafficLimited, Username: name, PanelUUID: sub.PanelUUID}); err != nil {
		t.Fatal(err)
	}
	var task core.MailTask
	last := e.st.Tasks()[len(e.st.Tasks())-1]
	if err := json.Unmarshal(last.Payload, &task); err != nil || task.UserID != e.u.ID || task.Key != "notify.traffic_limited" {
		t.Fatalf("задача не та: %v %+v", err, task)
	}
}

func i64s(n int64) string { return strconv.FormatInt(n, 10) }

// mailName это имя абонента без Telegram в панели: e<номер>, не короче трёх знаков.
func mailName(id int64) string { return fmt.Sprintf("e%02d", id) }

// Кассы, привязанные к Telegram, не показываются абоненту без Telegram и не создают платёж.
func TestTelegramOnlyGatewaysHiddenFromEmailUser(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("manual.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("manual.details", "Карта 0000"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("stars.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
		Gateways: []core.Gateway{manual.New(e.cfg), stars.New(e.cfg)}, OwnerID: owner})
	tgUser := e.newUser(t, 1234, "")
	names := func(u core.User) (out []string) {
		for _, g := range c.GatewaysFor(u) {
			out = append(out, g.Name)
		}
		return
	}
	if got := names(e.u); len(got) != 1 || got[0] != "manual" {
		t.Fatalf("почтовому абоненту показаны кассы %v", got)
	}
	if got := names(tgUser); len(got) != 2 {
		t.Fatalf("абоненту с Telegram показаны кассы %v", got)
	}
	if _, _, err := c.CreatePayment(ctx, e.u.ID, "stars", 10000); !errors.Is(err, core.ErrNoGateway) {
		t.Fatalf("платёж Stars без Telegram: %v", err)
	}
	if _, _, err := c.CreatePayment(ctx, e.u.ID, "manual", 10000); err != nil {
		t.Fatalf("ручная касса почтовому абоненту: %v", err)
	}
}
