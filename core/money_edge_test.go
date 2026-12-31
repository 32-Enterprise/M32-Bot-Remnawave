package core_test

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Ручная правка на краях: сумма, после которой баланс стал бы выше потолка MaxAdjustBalance, перешёл бы через край
// int64 или ушёл в минус, отклоняется без строки истории и журнала; правка ровно до потолка и списание ровно до нуля
// проходят.
func TestAdminAdjustBounds(t *testing.T) {
	cases := []struct {
		name    string
		amount  int64
		want    error
		balance int64
	}{
		{"плюс почти MaxInt64 переполнил бы баланс", math.MaxInt64 - 100, core.ErrInvalid, 10000},
		{"плюс MaxInt64", math.MaxInt64, core.ErrInvalid, 10000},
		{"ровно до потолка", core.MaxAdjustBalance - 10000, nil, core.MaxAdjustBalance},
		{"потолок плюс копейка", core.MaxAdjustBalance - 10000 + 1, core.ErrInvalid, 10000},
		{"минус MinInt64", math.MinInt64, core.ErrNotEnoughMoney, 10000},
		{"минус MinInt64 плюс один", math.MinInt64 + 1, core.ErrNotEnoughMoney, 10000},
		{"списание больше баланса на копейку", -10001, core.ErrNotEnoughMoney, 10000},
		{"списание ровно до нуля", -10000, nil, 0},
		{"ноль", 0, core.ErrZeroAmount, 10000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			e.topup(t, 10000)
			audit := countAudit(e, "balance.adjust")
			_, err := e.c.AdminAdjust(context.Background(), core.AsActor(owner), e.user.ID, tc.amount, "проверка края")
			if !errors.Is(err, tc.want) {
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			}
			if b := e.balance(t); b != tc.balance {
				t.Fatalf("баланс %d, ждали %d", b, tc.balance)
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			wantAudit := audit
			if tc.want == nil {
				wantAudit++
			}
			if got := countAudit(e, "balance.adjust"); got != wantAudit {
				t.Fatalf("записей журнала %d, ждали %d", got, wantAudit)
			}
		})
	}
}

// Потолок ручной правки держит только правку: пополнение через кассу поверх потолка зачисляется, списание правкой
// с баланса выше потолка проходит, а прибавка к нему отклоняется с пояснением для админа.
func TestAdminAdjustCapKeepsTopups(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, core.MaxAdjustBalance, "до потолка"); err != nil {
		t.Fatal(err)
	}
	e.pay(t, 5000)
	if b := e.balance(t); b != core.MaxAdjustBalance+5000 {
		t.Fatalf("баланс %d, ждали %d", b, core.MaxAdjustBalance+5000)
	}
	_, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, 1, "ещё копейка")
	var d interface{ Detail() string }
	if !errors.Is(err, core.ErrInvalid) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "100 000 000") {
		t.Fatalf("прибавка выше потолка: ждали ErrInvalid с потолком в пояснении, получили %v", err)
	}
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, -5000, "вернуть"); err != nil {
		t.Fatalf("списание с баланса выше потолка: %v", err)
	}
	if b := e.balance(t); b != core.MaxAdjustBalance {
		t.Fatalf("баланс %d, ждали %d", b, core.MaxAdjustBalance)
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}

// Умная корзина после пополнения: выбор, который уже не купить (тариф удалён или скрыт), стирается, деньги остаются;
// выбор, который купить пока нельзя (бан, мало денег), ждёт следующего раза.
func TestSmartCartKeepsOrDrops(t *testing.T) {
	cases := []struct {
		name  string
		price int64
		spoil func(t *testing.T, e *payEnv, tr core.Tariff)
		kept  bool
	}{
		{"тариф удалён", 15000, func(t *testing.T, e *payEnv, tr core.Tariff) { e.st.DeleteTariff(tr.ID) }, false},
		{"тариф скрыт", 15000, func(t *testing.T, e *payEnv, tr core.Tariff) {
			tr.Active = false
			if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), tr); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"бан", 15000, func(t *testing.T, e *payEnv, _ core.Tariff) {
			if err := e.c.Ban(context.Background(), core.AsActor(owner), e.user.ID, "тест"); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"мало денег", 50000, func(*testing.T, *payEnv, core.Tariff) {}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			ctx := context.Background()
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: tc.price})
			if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, tc.price); err != nil {
				t.Fatal(err)
			}
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 15000)
			if err != nil {
				t.Fatal(err)
			}
			tc.spoil(t, e, tr)
			ext := e.st.Payment(p.ID).ExternalID
			if err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: ext, ExtAmount: 15000, Status: core.PayPaid}); err != nil {
				t.Fatal(err)
			}
			if _, kept := e.c.PendingChoice(ctx, e.user.ID); kept != tc.kept {
				t.Fatalf("выбор сохранён %v, ждали %v", kept, tc.kept)
			}
			if b := e.balance(t); b != 15000 {
				t.Fatalf("баланс %d: деньги должны остаться", b)
			}
			if _, err := e.c.Sub(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
				t.Fatalf("подписка появилась: %v", err)
			}
		})
	}
}

// Подтверждение платежа из админки: помощник с правом зачисляет и владелец получает тревогу, платёж не ручной кассы
// так не зачислить.
func TestConfirmPaymentByHelperAndGateway(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	helperWith(t, e.env, 50, core.PermGrant)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "manual", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.ConfirmPayment(ctx, core.AsActor(50), p.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if alerts(e.env, "admin.helper_money") != 1 || e.balance(t) != 10000 {
		t.Fatalf("тревог %d, баланс %d", alerts(e.env, "admin.helper_money"), e.balance(t))
	}
	other, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 20000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.ConfirmPayment(ctx, core.AsActor(owner), other.ID); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("платёж кассы подтверждён руками: %v", err)
	}
	if e.st.Payment(other.ID).Status != core.PayPending || e.balance(t) != 10000 {
		t.Fatal("платёж кассы изменился")
	}
}

// Автоплатёж звёздами: неполное списание отклоняется, цена в звёздах за 30 дней округляется вверх
// и есть, только когда он и звёзды включены.
func TestStarsInputs(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	for _, in := range []struct {
		charge string
		stars  int64
	}{{"", 100}, {"c-1", 0}, {"c-1", -5}} {
		if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, in.charge, in.stars, false); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("%+v: ждали ErrInvalid, получили %v", in, err)
		}
	}
	starsFor := func(tr core.Tariff) int64 {
		t.Helper()
		n, err := e.c.StarsFor30(ctx, e.user.ID, tr)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := starsFor(e.tariff); got != 0 {
		t.Fatalf("автоплатёж звёздами выключен, а цена %d", got)
	}
	for k, v := range map[string]string{"stars.subscription": "true", "stars.rate": "140"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if got := starsFor(e.tariff); got != 108 { // 15000 / 140 = 107.1, вверх
		t.Fatalf("звёзд за 30 дней %d, ждали 108", got)
	}
	if got := starsFor(core.Tariff{Periods: []core.Period{{Days: 7, Price: 100}}}); got != 0 {
		t.Fatalf("без срока 30 дней цена %d", got)
	}
	if b := e.balance(t); b != 0 {
		t.Fatalf("отклонённые списания изменили баланс: %d", b)
	}
}
