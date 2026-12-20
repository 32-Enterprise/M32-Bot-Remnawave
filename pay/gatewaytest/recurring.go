package gatewaytest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay"
)

// RecurCase описывает кассу с автоплатежом для общего набора RunRecurring.
type RecurCase struct {
	// Gateway это касса с заполненными ключами, она ходит в фейковый API.
	Gateway pay.Recurrer
	// Amount это цена тарифа и сумма платежа в копейках, которая проходит пределы кассы.
	Amount int64
	// Method это ссылка на способ оплаты, которую фейковый API отдаёт при сохранении и принимает при списании.
	Method string
	// Declined это ссылка на способ, по которому фейковый API отказывает в списании.
	Declined string
	// Saved собирает подписанный вебхук «платёж p оплачен, способ method сохранён».
	Saved func(p core.Payment, extAmount int64, method string) *http.Request
	// NoIdempotency говорит, что касса не умеет дедуплицировать списания по ключу. Ядро не повторяет вызов
	// для одной попытки, поэтому такая касса допустима, но это записывается в документации кассы.
	NoIdempotency bool
	// Charged собирает подписанный вебхук «списание p прошло». p уже несёт номер платежа в кассе.
	Charged func(p core.Payment, extAmount int64) *http.Request
	// Charges отдаёт, сколько запросов списания дошло до фейкового API: по нему набор видит, что списания не было.
	Charges func() int
}

// envSeq нумерует стенды набора.
var envSeq atomic.Int64

type recEnv struct {
	*env
	tariff core.Tariff
	clock  *coretest.Clock
}

func newRecEnv(t *testing.T, tc RecurCase) *recEnv {
	t.Helper()
	return newAutopayEnv(t, tc.Gateway, tc.Amount)
}

// newAutopayEnv собирает стенд с автоплатежом: касса g включена, тариф «Месяц» на 30 дней стоит amount.
func newAutopayEnv(t *testing.T, g pay.Gateway, amount int64) *recEnv {
	t.Helper()
	cfg := coretest.NewConfig(t)
	for k, v := range map[string]string{g.Name() + ".enabled": "true", "recurring.enabled": "true"} {
		if err := cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	st := coretest.NewStore()
	// У каждого стенда своё время: ключи списаний, которые касса помнит, не повторяются между стендами.
	clock := coretest.NewClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).Add(time.Duration(envSeq.Add(1)) * time.Minute))
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	const owner = 1
	c := core.New(core.Deps{Store: st, Clock: clock, Config: cfg, Gateways: []core.Gateway{g}, Methods: cfg, OwnerID: owner, Log: log})
	u, err := c.Register(context.Background(), 1001, "ivan", "ru")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := c.SaveTariff(context.Background(), c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: amount}}, Squads: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	return &recEnv{env: &env{c: c, st: st, user: u, h: pay.Handler(c, []pay.Gateway{g}, log)}, tariff: tr, clock: clock}
}

// subscribe оплачивает «Месяц» с согласием через вебхук кассы и покупает его.
func (e *recEnv) subscribe(t *testing.T, tc RecurCase, method string) {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, tc.Gateway.Name(), tc.Amount, "",
		core.ConsentRequest{TariffID: e.tariff.ID, Days: 30, Agree: true, Amount: tc.Amount})
	if err != nil {
		t.Fatal(err)
	}
	saved := e.st.Payment(p.ID)
	if code := e.post(tc.Saved(saved, saved.ExtAmount, method)); code != http.StatusOK {
		t.Fatalf("вебхук сохранения: код %d", code)
	}
	if _, err := coretest.Buy(ctx, e.c, e.user.ID, e.tariff.ID, 30); err != nil {
		t.Fatal(err)
	}
}

// RunRecurring прогоняет общий набор для кассы с автоплатежом: сохранение способа, списание, отказ, отзыв.
// Он идёт через настоящее ядро и обработчик вебхуков, поэтому проверяет и подпись, и сумму.
func RunRecurring(t *testing.T, tc RecurCase) {
	ctx := context.Background()
	if tc.Charges == nil {
		t.Fatal("набору нужен счётчик списаний Charges")
	}

	t.Run("счёт с сохранением способа", func(t *testing.T) {
		e := newRecEnv(t, tc)
		_, inv, err := e.c.CreateSavingPayment(ctx, e.user.ID, tc.Gateway.Name(), tc.Amount, "",
			core.ConsentRequest{TariffID: e.tariff.ID, Days: 30, Agree: true, Amount: tc.Amount})
		if err != nil {
			t.Fatal(err)
		}
		if inv.URL == "" || inv.ExtAmount != tc.Amount || inv.ExtCurrency == "" {
			t.Fatalf("счёт не тот: %+v", inv)
		}
	})

	t.Run("согласие после оплаты, способ зашифрован", func(t *testing.T) {
		e := newRecEnv(t, tc)
		e.subscribe(t, tc, tc.Method)
		cs, err := e.c.LiveConsent(ctx, e.user.ID)
		if err != nil || cs.Status != core.ConsentActive || cs.Amount != tc.Amount || cs.Gateway != tc.Gateway.Name() {
			t.Fatalf("согласие: %+v (%v)", cs, err)
		}
		if cs.MethodEnc == "" || strings.Contains(cs.MethodEnc, tc.Method) {
			t.Fatal("способ оплаты хранится открытым")
		}
	})

	t.Run("списание перед окончанием подтверждается вебхуком", func(t *testing.T) {
		e := newRecEnv(t, tc)
		e.subscribe(t, tc, tc.Method)
		sub, _ := e.c.Sub(ctx, e.user.ID)
		e.clock.Add(sub.ExpiresAt.Add(-24 * time.Hour).Sub(e.clock.Now()))
		if n, err := e.c.ChargeDue(ctx); err != nil || n != 1 {
			t.Fatalf("списаний %d (%v)", n, err)
		}
		if again, _ := e.c.Sub(ctx, e.user.ID); !again.ExpiresAt.Equal(sub.ExpiresAt) {
			t.Fatal("подписка продлена без подтверждения кассы")
		}
		var charged core.Payment
		for id := int64(1); id < 50; id++ {
			if p := e.st.Payment(id); p.ID != 0 && p.Status == core.PayPending && p.UserID == e.user.ID {
				charged = p
			}
		}
		if charged.ID == 0 || charged.Amount != tc.Amount || charged.ExtAmount != tc.Amount {
			t.Fatalf("платёж списания не тот: %+v", charged)
		}
		if code := e.post(tc.Charged(charged, charged.ExtAmount-1)); code == http.StatusOK && e.sub(t, ctx).ExpiresAt.After(sub.ExpiresAt) {
			t.Fatal("списание на неверную сумму продлило подписку")
		}
		if code := e.post(tc.Charged(charged, charged.ExtAmount)); code != http.StatusOK {
			t.Fatalf("вебхук списания: код %d", code)
		}
		if got := e.sub(t, ctx).ExpiresAt; !got.Equal(sub.ExpiresAt.Add(30 * 24 * time.Hour)) {
			t.Fatalf("срок после списания %v", got)
		}
	})

	t.Run("отказ кассы засчитывается", func(t *testing.T) {
		e := newRecEnv(t, tc)
		e.subscribe(t, tc, tc.Declined)
		sub, _ := e.c.Sub(ctx, e.user.ID)
		e.clock.Add(sub.ExpiresAt.Add(-24 * time.Hour).Sub(e.clock.Now()))
		if _, err := e.c.ChargeDue(ctx); err != nil {
			t.Fatal(err)
		}
		cs, err := e.c.LiveConsent(ctx, e.user.ID)
		if err != nil || cs.Fails != 1 {
			t.Fatalf("отказ не засчитан: %+v (%v)", cs, err)
		}
		if got := e.sub(t, ctx).ExpiresAt; !got.Equal(sub.ExpiresAt) {
			t.Fatal("отказ продлил подписку")
		}
	})

	t.Run("отключение отзывает способ у кассы", func(t *testing.T) {
		e := newRecEnv(t, tc)
		e.subscribe(t, tc, tc.Method)
		if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
		list, _ := e.c.Consents(ctx, e.user.ID)
		if len(list) != 1 || list[0].Status != core.ConsentRevoked || list[0].MethodEnc != "" {
			t.Fatalf("после отключения: %+v", list)
		}
		if err := tc.Gateway.Revoke(ctx, tc.Method); err != nil {
			t.Fatalf("повторный отзыв (касса уже забыла способ): %v", err)
		}
	})

	t.Run("повтор списания с тем же ключом не списывает дважды", func(t *testing.T) {
		if tc.NoIdempotency {
			t.Skip("касса не дедуплицирует списания, ядро не повторяет вызов")
		}
		p := core.Payment{ID: 777, Amount: tc.Amount, ExtAmount: tc.Amount, ExtCurrency: "RUB"}
		a, err := tc.Gateway.Charge(ctx, tc.Method, p, "idem-key-1", Allow)
		if err != nil {
			t.Fatal(err)
		}
		b, err := tc.Gateway.Charge(ctx, tc.Method, p, "idem-key-1", Allow)
		if err != nil || a.ExternalID != b.ExternalID {
			t.Fatalf("повтор с тем же ключом дал другой платёж: %+v %+v (%v)", a, b, err)
		}
	})

	t.Run("способ без значения не уходит в кассу", func(t *testing.T) {
		if _, err := tc.Gateway.Charge(ctx, "", core.Payment{ID: 1, Amount: tc.Amount}, "k", Allow); err == nil {
			t.Fatal("списание без способа оплаты принято")
		}
	})

	runChargeGuards(t, tc)
}

// runChargeGuards проверяет, что касса не списывает без разрешения ядра: без проверок, с отказом, со сбоем
// проверки и с пустым ключом. Сбой проверки это ошибка, а не отказ: ядро тогда не тратит попытку.
func runChargeGuards(t *testing.T, tc RecurCase) {
	for _, c := range chargeGuardCases(tc) {
		t.Run("не списывает: "+c.name, func(t *testing.T) {
			if msg := c.run(tc); msg != "" {
				t.Fatal(msg)
			}
		})
	}
}

type guardCase struct {
	name    string
	id      int64
	key     string
	hooks   core.ChargeHooks
	refused bool // касса отвечает отказом, а не ошибкой
}

func chargeGuardCases(tc RecurCase) []guardCase {
	deny := core.ChargeHooks{Allowed: func() (bool, error) { return false, nil }, RecordExt: Allow.RecordExt}
	broken := core.ChargeHooks{Allowed: func() (bool, error) { return false, errors.New("база недоступна") }, RecordExt: Allow.RecordExt}
	out := []guardCase{
		{"без проверок ядра", 901, "guard-key-1", core.ChargeHooks{}, false},
		{"согласие отключено", 902, "guard-key-2", deny, true},
		{"сбой проверки согласия", 903, "guard-key-3", broken, false},
		{"пустой ключ", 904, "", Allow, false},
	}
	if tc.NoIdempotency { // касса без ключа повтора списывает только с записанным номером
		out = append(out, guardCase{"без записи номера", 905, "guard-key-5", core.ChargeHooks{Allowed: Allow.Allowed}, false})
	}
	return out
}

// run зовёт списание и говорит, что не так. Пусто: касса не списала и ответила как надо.
func (c guardCase) run(tc RecurCase) string {
	before := tc.Charges()
	p := core.Payment{ID: c.id, Amount: tc.Amount, ExtAmount: tc.Amount, ExtCurrency: "RUB"}
	res, err := tc.Gateway.Charge(context.Background(), tc.Method, p, c.key, c.hooks)
	switch n := tc.Charges(); {
	case n != before:
		return fmt.Sprintf("касса списала: запросов списания %d, было %d", n, before)
	case c.refused && (err != nil || !res.Declined):
		return fmt.Sprintf("ждали отказ: %+v (%v)", res, err)
	case !c.refused && (err == nil || res.Declined):
		return fmt.Sprintf("ждали ошибку без отказа: %+v (%v)", res, err)
	}
	return ""
}

func (e *recEnv) sub(t *testing.T, ctx context.Context) core.Subscription {
	t.Helper()
	s, err := e.c.Sub(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
