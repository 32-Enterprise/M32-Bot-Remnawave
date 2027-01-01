package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// rowsOf отдаёт строки истории абонента вида kind.
func (e *refBackEnv) rowsOf(userID int64, kind core.RefType) []core.LedgerEntry {
	var out []core.LedgerEntry
	for _, l := range e.st.AllLedger() {
		if l.UserID == userID && l.RefType == kind {
			out = append(out, l)
		}
	}
	return out
}

// Приглашённый вернул платёж, и его оплат стало меньше порога: приветственный бонус снимается строкой «возврат»
// раньше денег платежа, один раз. Новая оплата второй раз бонус не даёт.
func TestRefWelcomeBack(t *testing.T) {
	for _, w := range refundWays {
		t.Run(w.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			setCfg(t, e.env, "ref.welcome_bonus", "5000")
			f, p := e.friendBuysVia(t, w.gateway)
			if b := balance(t, e.st, f.ID); b != 5000 {
				t.Fatalf("у друга до возврата %d, ждали приветственный бонус 5000", b)
			}
			if err := w.refund(e, p); err != nil {
				t.Fatal(err)
			}
			_ = w.refund(e, e.st.Payment(p.ID))
			rows := e.rowsOf(f.ID, core.RefRefWelcomeBack)
			if len(rows) != 1 || rows[0].Amount != -5000 || rows[0].RefID != f.ID || rows[0].Reason != core.ReasonRefund {
				t.Fatalf("строки снятия приветственного бонуса: %+v", rows)
			}
			if b := balance(t, e.st, f.ID); b != 0 {
				t.Fatalf("у друга после возврата %d", b)
			}
			e.payVia(t, f.ID, w.gateway, 15000)
			if b := balance(t, e.st, f.ID); b != 15000 {
				t.Fatalf("после новой оплаты %d, приветственный бонус второй раз не положен", b)
			}
		})
	}
}

// Оплат после возврата хватает до порога: приветственный бонус остаётся.
func TestRefWelcomeKept(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.welcome_bonus", "5000")
	f := e.friend(t)
	first := e.payVia(t, f.ID, "fake", 15000)
	e.payVia(t, f.ID, "fake", 15000)
	if err := refundWays[0].refund(e, first); err != nil {
		t.Fatal(err)
	}
	if rows := e.rowsOf(f.ID, core.RefRefWelcomeBack); len(rows) != 0 {
		t.Fatalf("бонус снят, хотя оплат хватает до порога: %+v", rows)
	}
	if b := balance(t, e.st, f.ID); b != 20000 {
		t.Fatalf("у друга %d, ждали 150 ₽ оплаты и 50 ₽ бонуса", b)
	}
}

// Возврат не оставил настоящих денег в покупках друга: его следующая покупка снова первая, и пригласивший получает
// бонус за первую покупку, даже когда за следующие покупки бонуса нет (ref.each_percent по умолчанию 0). Покупка
// за деньги второго, невозвращённого платежа тоже считается первой.
func TestRefFirstBuyAgain(t *testing.T) {
	cases := []struct {
		name  string
		extra bool // друг заранее заплатил вторым платежом на 300 ₽: возврат первого снимет 150 ₽ с баланса, 150 ₽ останется
	}{
		{"новая оплата после возврата", false},
		{"второй платёж лежал на балансе", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			f := e.friend(t)
			p := e.payVia(t, f.ID, "fake", 15000)
			if c.extra {
				e.payVia(t, f.ID, "fake", 30000)
			}
			if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if err := refundWays[0].refund(e, p); err != nil {
				t.Fatal(err)
			}
			if m := e.money(t); m.Earned != 0 {
				t.Fatalf("после возврата: %+v", m)
			}
			if !c.extra {
				e.payVia(t, f.ID, "fake", 15000)
			}
			e.clock.Add(31 * 24 * time.Hour)
			if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if m := e.money(t); m.Earned != 1500 || m.Balance != 1500 {
				t.Fatalf("за покупку после возврата: %+v, ждали 1500 за первую покупку", m)
			}
		})
	}
}

// Бонус за первую покупку друга записан без долей по платежам, как в базе, обновлённой с версии без них. Возврат
// платежа бонус не снимает и следующую покупку друга первой не делает: второго бонуса за первую покупку нет.
func TestRefFirstBuyKeptForBonusWithoutShares(t *testing.T) {
	for _, w := range refundWays {
		t.Run(w.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			f, p := e.friendBuysVia(t, w.gateway)
			e.st.ForgetRefShares()
			if err := w.refund(e, p); err != nil {
				t.Fatal(err)
			}
			if m := e.money(t); m.Earned != 1500 || m.Balance != 1500 {
				t.Fatalf("после возврата: %+v, бонус без долей остаётся", m)
			}
			e.payVia(t, f.ID, w.gateway, 15000)
			e.clock.Add(31 * 24 * time.Hour)
			if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if m := e.money(t); m.Earned != 1500 || m.Balance != 1500 {
				t.Fatalf("после новой покупки: %+v, ждали один бонус 1500", m)
			}
		})
	}
}

// refDaysEnv это режим дней: пригласивший купил месяц, друг купил месяц, и пригласившему пришло 7 дней.
func refDaysEnv(t *testing.T) (*refBackEnv, core.User, core.Payment) {
	t.Helper()
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.reward", "days", "ref.days", "7")
	e.topup(t, 15000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	f, p := e.friendBuysVia(t, "fake")
	if want := t0.Add(37 * 24 * time.Hour); !e.subEnd(t).Equal(want) {
		t.Fatalf("дни за друга: срок %v, ждали %v", e.subEnd(t), want)
	}
	return e, f, p
}

func (e *refBackEnv) subEnd(t *testing.T) time.Time {
	t.Helper()
	sub, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return sub.ExpiresAt
}

func (e *refBackEnv) refDays(t *testing.T) int {
	t.Helper()
	st, err := e.c.RefStats(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return st.Days
}

// В режиме дней возврат первой покупки друга снимает дни с пригласившего: срок идущей подписки короче, но не раньше
// этого момента; уже прошедшие дни не снимаются. «Друзья» дней больше не считают, а новая покупка друга даёт их снова.
func TestRefDaysBack(t *testing.T) {
	cases := []struct {
		name  string
		after time.Duration // сколько прошло от покупки друга до возврата
		want  time.Duration // срок пригласившего после возврата, от t0
	}{
		{"сразу", 0, 30 * 24 * time.Hour},
		{"подписка почти кончилась", 35 * 24 * time.Hour, 35 * 24 * time.Hour},
		{"подписка кончилась", 40 * 24 * time.Hour, 37 * 24 * time.Hour},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, f, p := refDaysEnv(t)
			e.clock.Add(c.after)
			if err := refundWays[0].refund(e, p); err != nil {
				t.Fatal(err)
			}
			if got := e.subEnd(t); !got.Equal(t0.Add(c.want)) {
				t.Fatalf("срок после возврата %v, ждали %v", got, t0.Add(c.want))
			}
			if d := e.refDays(t); d != 0 {
				t.Fatalf("в «Друзьях» %d дней после возврата", d)
			}
			if len(e.backRows()) != 0 || balance(t, e.st, e.user.ID) != 0 {
				t.Fatalf("в режиме дней деньги не двигаются: %+v", e.backRows())
			}
			e.payVia(t, f.ID, "fake", 15000)
			e.clock.Add(31 * 24 * time.Hour)
			before := e.subEnd(t)
			if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if d := e.refDays(t); d != 7 || !e.subEnd(t).After(before) {
				t.Fatalf("новая покупка друга: дней %d, срок %v (был %v)", d, e.subEnd(t), before)
			}
		})
	}
}

// Друг вернул первый платёж, но вторая покупка оплачена его настоящими деньгами: дни за друга остаются.
func TestRefDaysKeptAfterRealBuy(t *testing.T) {
	e, f, p := refDaysEnv(t)
	e.payVia(t, f.ID, "fake", 15000)
	if _, err := e.c.Buy(context.Background(), f.ID, e.tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
	if got, want := e.subEnd(t), t0.Add(37*24*time.Hour); !got.Equal(want) || e.refDays(t) != 7 {
		t.Fatalf("срок %v, ждали %v; дней в «Друзьях» %d", got, want, e.refDays(t))
	}
}
