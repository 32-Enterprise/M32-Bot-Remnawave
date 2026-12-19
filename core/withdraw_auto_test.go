package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// withdrawal читает заявку из хранилища как есть, с реквизитами.
func (e *refBackEnv) withdrawal(t *testing.T, id int64) core.Withdrawal {
	t.Helper()
	var w core.Withdrawal
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		var err error
		w, err = tx.Withdrawal(id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// Возврат платежа снимает деньги, которых на балансе не хватает, потому что они заморожены в открытой заявке
// на вывод: заявка отклоняется сама (без админа, причина из текстов на языке абонента), её деньги возвращаются
// на баланс и снимаются вместе с остальным. Отменить заявку и потратить снятое потом нельзя. Абонент получает
// уведомление об отказе, админы событие в теме платежей. Баланса хватает: заявка остаётся открытой.
func TestRefundRejectsOpenWithdraw(t *testing.T) {
	cases := []struct {
		name string
		// run готовит деньги и заявку, возвращает платёж и отдаёт, чья заявка и какой её номер.
		run        func(t *testing.T, e *refBackEnv) (who core.User, id int64)
		reason     string // ключ причины; пусто, если заявка должна остаться открытой
		wantBal    int64
		wantRefund core.RefType // строка снятия у владельца заявки
		wantTaken  int64
	}{
		{"друг вернул платёж за бонус в заявке", func(t *testing.T, e *refBackEnv) (core.User, int64) {
			_, p := e.friendBuysVia(t, "fake")
			w := mustWithdraw(t, e, e.user.ID, 1500)
			refund(t, e, p)
			return e.user, w.ID
		}, "ref.withdraw_reason_friend_refund", 0, core.RefRefBack, 1500},
		{"приглашённый вернул платёж, приветственный бонус потрачен", func(t *testing.T, e *refBackEnv) (core.User, int64) {
			setCfg(t, e.env, "ref.welcome_bonus", "5000")
			f, p := e.friendBuysVia(t, "fake")
			// Друг приглашённого покупает, приглашённый зарабатывает 1500 и тратит приветственный бонус.
			g, err := e.c.RegisterRef(context.Background(), 9001, "", "ru", f.RefCode)
			if err != nil {
				t.Fatal(err)
			}
			e.payVia(t, g.ID, "fake", 15000)
			if _, err := e.c.Buy(context.Background(), g.ID, e.tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.AdminAdjust(context.Background(), core.AsActor(owner), f.ID, -5000, "тест"); err != nil {
				t.Fatal(err)
			}
			w := mustWithdraw(t, e, f.ID, 1500)
			refund(t, e, p)
			return f, w.ID
		}, "ref.withdraw_reason_refund", 0, core.RefRefWelcomeBack, 1500},
		{"абонент вернул свой платёж", func(t *testing.T, e *refBackEnv) (core.User, int64) {
			e.friendBuysVia(t, "fake")
			p := e.payVia(t, e.user.ID, "fake", 10000)
			week := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 10000})
			if _, err := e.c.Buy(context.Background(), e.user.ID, week.ID, 7); err != nil {
				t.Fatal(err)
			}
			w := mustWithdraw(t, e, e.user.ID, 1500)
			refund(t, e, p)
			return e.user, w.ID
		}, "ref.withdraw_reason_refund", 0, core.RefRefund, 1500},
		{"баланса хватает, заявка остаётся", func(t *testing.T, e *refBackEnv) (core.User, int64) {
			e.friendBuysVia(t, "fake")
			_, p := e.friendBuysVia(t, "fake")
			w := mustWithdraw(t, e, e.user.ID, 1500)
			refund(t, e, p)
			return e.user, w.ID
		}, "", 0, core.RefRefBack, 1500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			who, id := c.run(t, e)
			w := e.withdrawal(t, id)
			var taken int64
			for _, l := range e.rowsOf(who.ID, c.wantRefund) {
				taken -= l.Amount
			}
			if b := balance(t, e.st, who.ID); b != c.wantBal || taken != c.wantTaken {
				t.Fatalf("баланс %d, снято %d; ждали %d и %d", b, taken, c.wantBal, c.wantTaken)
			}
			if c.reason == "" {
				if w.Status != core.WithdrawOpen {
					t.Fatalf("заявка %+v, ждали открытую", w)
				}
				if _, ok := notifyOf(t, e.env, "notify.withdraw_rejected"); ok {
					t.Fatal("уведомление об отказе без отказа")
				}
				return
			}
			reason := coretest.NewTexts(t).Raw(c.reason, "ru")
			if w.Status != core.WithdrawRejected || w.AdminTg != 0 || w.Reason != reason || reason == "" || w.DecidedAt.IsZero() {
				t.Fatalf("заявка %+v, ждали отказ без админа с причиной %q", w, reason)
			}
			back := e.rowsOf(who.ID, core.RefWithdrawBack)
			if len(back) != 1 || back[0].Amount != w.Amount || back[0].RefID != w.ID {
				t.Fatalf("строки возврата заявки %+v", back)
			}
			n, ok := notifyOf(t, e.env, "notify.withdraw_rejected")
			if !ok || n.UserID != who.ID || n.Vars["amount"] != itoa(int(w.Amount)) || n.Vars["reason"] != reason {
				t.Fatalf("уведомление абоненту %+v", notifyTasks(t, e.env))
			}
			var ev *core.AdminTask
			for _, a := range adminTasks(t, e.env) {
				if a.Key == "admin.withdraw_auto_rejected" {
					ev = &a
				}
			}
			if ev == nil || ev.Topic != core.TopicPayments || ev.Vars["id"] != itoa(int(w.ID)) || ev.Vars["reason"] != reason ||
				ev.Vars["user_id"] != itoa(int(who.ID)) {
				t.Fatalf("событие админам %+v", adminTasks(t, e.env))
			}
			if _, err := e.c.CancelWithdraw(context.Background(), who.ID, id); !errors.Is(err, core.ErrWithdrawDecided) {
				t.Fatalf("отмена отклонённой заявки: %v", err)
			}
			if b := balance(t, e.st, who.ID); b != c.wantBal {
				t.Fatalf("баланс после попытки отмены %d", b)
			}
		})
	}
}

func mustWithdraw(t *testing.T, e *refBackEnv, userID, amount int64) core.Withdrawal {
	t.Helper()
	w, err := e.c.RequestWithdraw(context.Background(), userID, amount, details, coretest.Key())
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func refund(t *testing.T, e *refBackEnv, p core.Payment) {
	t.Helper()
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
}

// Возврат платежа друга снимает бонус, на котором стоит открытая заявка, а баланса хватает только потому, что на нём
// лежат удержанный свежий бонус или свои деньги абонента: заявку больше не покрывает заработанное без выплаченного
// и удержанного, поэтому она отклоняется сама, а бонус снимается с её денег. Удержанное остаётся на балансе для
// возврата платежа свежего друга, свои деньги не уходят выводом.
func TestRefundRejectsUncoveredWithdraw(t *testing.T) {
	cases := []struct {
		name string
		// run готовит деньги и заявку на 1500, отдаёт платёж друга, бонус за который в заявке, и платёж за удержанный.
		run          func(t *testing.T, e *refBackEnv) (old, fresh core.Payment)
		bal, later   int64 // после возврата старого платежа
		finalBal     int64 // после возврата свежего
		finalTakenBy int64 // снято строками «бонус за друга снят» за оба возврата
	}{
		{"на балансе удержанный бонус", func(t *testing.T, e *refBackEnv) (core.Payment, core.Payment) {
			setCfg(t, e.env, "ref.withdraw_hold_days", "14")
			_, old := e.friendBuysVia(t, "fake")
			e.clock.Add(15 * day)
			_, fresh := e.friendBuysVia(t, "fake")
			return old, fresh
		}, 1500, 1500, 0, 3000},
		{"на балансе свои деньги", func(t *testing.T, e *refBackEnv) (core.Payment, core.Payment) {
			_, old := e.friendBuysVia(t, "fake")
			e.payVia(t, e.user.ID, "fake", 5000)
			return old, core.Payment{}
		}, 5000, 0, 5000, 1500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newRefBackEnv(t)
			old, fresh := c.run(t, e)
			w := mustWithdraw(t, e, e.user.ID, 1500)
			e.clock.Add(day)
			refund(t, e, old)
			got := e.withdrawal(t, w.ID)
			reason := coretest.NewTexts(t).Raw("ref.withdraw_reason_friend_refund", "ru")
			if got.Status != core.WithdrawRejected || got.AdminTg != 0 || got.Reason != reason {
				t.Fatalf("заявка %+v, ждали отказ без админа", got)
			}
			if m := e.money(t); m.Balance != c.bal || m.Pending != 0 || m.Available != 0 || m.Later != c.later {
				t.Fatalf("после возврата старого платежа: %+v", m)
			}
			if fresh.ID != 0 {
				refund(t, e, fresh)
			}
			var taken int64
			for _, l := range e.backRows() {
				taken -= l.Amount
			}
			if b := e.balance(t); b != c.finalBal || taken != c.finalTakenBy {
				t.Fatalf("баланс %d, снято %d; ждали %d и %d", b, taken, c.finalBal, c.finalTakenBy)
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
		})
	}
}
