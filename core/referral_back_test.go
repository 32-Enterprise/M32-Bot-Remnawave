package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
	"github.com/32-Enterprise/worker/pay/stars"
)

// refBackEnv это пригласивший e.user и кассы, через которые платит друг: обычная касса с вебхуком (fake) и звёзды.
// Вывод включён, порог 1 ₽, удержания нет (его проверяют свои тесты). Тариф на месяц за 150 ₽ даёт пригласившему
// 10% с первой покупки друга: 1500.
type refBackEnv struct {
	*env
	tr core.Tariff
	tg int64
}

func newRefBackEnv(t *testing.T) *refBackEnv {
	t.Helper()
	e := newEnv(t)
	setCfg(t, e, "fake.enabled", "true", "stars.enabled", "true", "ref.withdraw", "true", "ref.withdraw_min", "100",
		"ref.withdraw_hold_days", "0")
	gw := stars.New(e.cfg)
	gw.Refunder = func(context.Context, int64, string) error { return nil }
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{&gatewaytest.Fake{Secret: "s", Paid: map[string]bool{}}, gw}})
	return &refBackEnv{env: e, tr: e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000}), tg: 5000}
}

// friend заводит друга по ссылке пригласившего.
func (e *refBackEnv) friend(t *testing.T) core.User {
	t.Helper()
	e.tg++
	f, err := e.c.RegisterRef(context.Background(), e.tg, "", "ru", e.user.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// payVia проводит оплату абонента через кассу gateway и отдаёт оплаченный платёж.
func (e *refBackEnv) payVia(t *testing.T, userID int64, gateway string, amount int64) core.Payment {
	t.Helper()
	ctx := context.Background()
	p, inv, err := e.c.CreatePayment(ctx, userID, gateway, amount)
	if err != nil {
		t.Fatal(err)
	}
	ext := p.ExternalID
	if gateway == "stars" {
		ext = "charge-" + itoa(int(p.ID))
	}
	if err := e.c.Credit(ctx, gateway, core.GatewayEvent{PaymentID: p.ID, ExternalID: ext, ExtAmount: inv.ExtAmount,
		Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	return e.st.Payment(p.ID)
}

// friendBuysVia заводит друга, который платит через кассу gateway и покупает месяц: пригласивший получает 1500.
func (e *refBackEnv) friendBuysVia(t *testing.T, gateway string) (core.User, core.Payment) {
	t.Helper()
	f := e.friend(t)
	p := e.payVia(t, f.ID, gateway, 15000)
	if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	return f, p
}

func (e *refBackEnv) money(t *testing.T) core.RefMoney {
	t.Helper()
	m, err := e.c.RefMoney(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// backRows отдаёт строки «бонус за друга снят» пригласившего.
func (e *refBackEnv) backRows() []core.LedgerEntry {
	var out []core.LedgerEntry
	for _, l := range e.st.AllLedger() {
		if l.UserID == e.user.ID && l.RefType == core.RefRefBack {
			out = append(out, l)
		}
	}
	return out
}

// refundWay это путь, которым платёж друга становится возвращённым.
type refundWay struct {
	name    string
	gateway string
	refund  func(e *refBackEnv, p core.Payment) error
}

var refundWays = []refundWay{
	{"вебхук кассы о возврате", "fake", func(e *refBackEnv, p core.Payment) error {
		return e.c.Credit(context.Background(), "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount,
			Status: core.PayRefunded})
	}},
	{"возврат звёзд из Telegram", "stars", func(e *refBackEnv, p core.Payment) error {
		return e.c.Credit(context.Background(), "stars", core.GatewayEvent{ExternalID: p.ExternalID, Status: core.PayRefunded})
	}},
	{"владелец возвращает звёзды", "stars", func(e *refBackEnv, p core.Payment) error {
		return e.c.RefundStars(context.Background(), core.AsActor(owner), p.ID)
	}},
}

// Возврат платежа друга любым путём снимает бонус за этот платёж строкой «бонус за друга снят» в той же транзакции:
// с баланса, сколько есть, и из «заработано на друзьях» целиком. Повтор возврата второй строки не даёт.
func TestRefBackOnRefund(t *testing.T) {
	for _, w := range refundWays {
		t.Run(w.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			_, p := e.friendBuysVia(t, w.gateway)
			if m := e.money(t); m.Earned != 1500 || m.Available != 1500 || m.Balance != 1500 {
				t.Fatalf("до возврата: %+v", m)
			}
			if err := w.refund(e, p); err != nil {
				t.Fatal(err)
			}
			_ = w.refund(e, e.st.Payment(p.ID)) // повтор возврата: звёзды откажут, касса промолчит
			rows := e.backRows()
			if len(rows) != 1 || rows[0].Amount != -1500 || rows[0].RefID != p.ID || rows[0].Reason != core.ReasonRefBack {
				t.Fatalf("строки снятия: %+v", rows)
			}
			st, err := e.c.RefStats(context.Background(), e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if m := e.money(t); m.Earned != 0 || m.Available != 0 || m.Balance != 0 || st.Earned != 0 {
				t.Fatalf("после возврата: %+v, в «Друзьях» %d", m, st.Earned)
			}
		})
	}
}

// Денег на балансе меньше бонуса: снимается сколько есть, баланс не уходит ниже нуля, а недостача уменьшает
// «заработано», поэтому «можно вывести» не растёт, пока её не покроют новые бонусы.
func TestRefBackShortfall(t *testing.T) {
	cases := []struct {
		name     string
		before   func(t *testing.T, e *refBackEnv)
		wantBack int64 // снято с баланса
	}{
		{"потратил часть на подписку", func(t *testing.T, e *refBackEnv) {
			cheap := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 1000})
			if _, err := e.c.Buy(context.Background(), e.user.ID, cheap.ID, 7); err != nil {
				t.Fatal(err)
			}
		}, 500},
		{"вывел всё", func(t *testing.T, e *refBackEnv) {
			w, err := e.withdrawAs(1500)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.PayWithdraw(context.Background(), core.AsActor(owner), w.ID); err != nil {
				t.Fatal(err)
			}
		}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			_, p := e.friendBuysVia(t, "fake")
			c.before(t, e)
			if err := refundWays[0].refund(e, p); err != nil {
				t.Fatal(err)
			}
			var back int64
			for _, r := range e.backRows() {
				back -= r.Amount
			}
			m := e.money(t)
			if back != c.wantBack || m.Balance != 0 || m.Earned != 0 || m.Available != 0 {
				t.Fatalf("снято %d, ждали %d; деньги %+v", back, c.wantBack, m)
			}
			// Следующий друг покупает: его бонус сначала покрывает выведенное сверх заработанного.
			e.friendBuysVia(t, "fake")
			wantAvail := int64(1500)
			if m.Paid > 0 {
				wantAvail = 0
			}
			if m := e.money(t); m.Earned != 1500 || m.Available != wantAvail {
				t.Fatalf("после нового бонуса: %+v, ждали можно вывести %d", m, wantAvail)
			}
		})
	}
}

func (e *refBackEnv) withdrawAs(amount int64) (core.Withdrawal, error) {
	return e.withdraw(amount, details)
}

// Друг оплатил покупку двумя платежами: бонус делится по ним пропорционально деньгам, возврат одного снимает
// только его долю.
func TestRefBackPartialPayment(t *testing.T) {
	e := newRefBackEnv(t)
	f := e.friend(t)
	e.payVia(t, f.ID, "fake", 10000)
	small := e.payVia(t, f.ID, "fake", 5000)
	if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := refundWays[0].refund(e, small); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Earned != 1000 || m.Balance != 1000 || m.Available != 1000 {
		t.Fatalf("после возврата платежа на 50 ₽: %+v, ждали 1000", m)
	}
}

// Деньги возвращённого платежа больше не считаются потраченными настоящими деньгами: новая оплата друга снова даёт
// процент пригласившему.
func TestRefBackRealMoneyAgain(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.each_percent", "10")
	f, p := e.friendBuysVia(t, "fake")
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
	e.payVia(t, f.ID, "fake", 15000)
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Earned != 1500 || m.Balance != 1500 {
		t.Fatalf("за новую оплату после возврата: %+v, ждали 1500", m)
	}
}

// Заявка открыта, потом друг вернул платёж: деньги заявки уже не на балансе, снимать нечего, но «заработано» стало
// меньше. Отказ возвращает деньги на баланс, а новая заявка уже не проходит.
func TestRefBackOpenWithdraw(t *testing.T) {
	e := newRefBackEnv(t)
	_, p := e.friendBuysVia(t, "fake")
	w, err := e.withdrawAs(1500)
	if err != nil {
		t.Fatal(err)
	}
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Balance != 0 || m.Earned != 0 || m.Pending != 1500 || m.Available != 0 || len(e.backRows()) != 0 {
		t.Fatalf("после возврата с открытой заявкой: %+v", m)
	}
	if _, err := e.c.RejectWithdraw(context.Background(), core.AsActor(owner), w.ID, "друг вернул платёж"); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Balance != 1500 || m.Available != 0 {
		t.Fatalf("после отказа: %+v", m)
	}
	if _, err := e.withdrawAs(1500); err == nil {
		t.Fatal("заявка на снятый бонус прошла")
	}
}

// В режиме дней дни подписки за друга при возврате его платежа не снимаются: подписка пригласившего не меняется.
func TestRefBackDaysKept(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.reward", "days", "ref.days", "7")
	e.topup(t, 15000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	_, p := e.friendBuysVia(t, "fake")
	sub, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := t0.Add(37 * 24 * time.Hour); !sub.ExpiresAt.Equal(want) {
		t.Fatalf("дни за друга: срок %v, ждали %v", sub.ExpiresAt, want)
	}
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
	after, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ExpiresAt.Equal(sub.ExpiresAt) || len(e.backRows()) != 0 || balance(t, e.st, e.user.ID) != 0 {
		t.Fatalf("после возврата: срок %v, строки снятия %v", after.ExpiresAt, e.backRows())
	}
}
