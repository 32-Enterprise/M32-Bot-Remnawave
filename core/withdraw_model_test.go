package core_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// friendBuys заводит друга по ссылке абонента e.user: друг платит price настоящими деньгами и покупает тариф
// за эту цену. Пригласивший получает бонус за покупку друга (10% по умолчанию).
func friendBuys(t *testing.T, e *env, tg int64, tr core.Tariff, price int64) core.User {
	t.Helper()
	ctx := context.Background()
	f, err := e.c.RegisterRef(ctx, tg, "", "ru", e.user.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	e.pay(t, f.ID, price)
	if _, err := e.c.Buy(ctx, f.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	return f
}

// «Заработано на друзьях» одно правило для абонента, для «Кто сколько привёл» и для вывода: бонусы за покупки
// и за подарки друзей. Бонус, который абонент сам получил как приглашённый, и деньги админа сюда не входят.
func TestRefEarnedOneRule(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	boss, err := e.c.Register(ctx, 900, "boss", "ru")
	if err != nil {
		t.Fatal(err)
	}
	// Сам Иван пришёл по ссылке и получил бонус приглашённого: он не заработан на друзьях.
	e.user.ReferrerID = boss.ID
	e.st.SetUser(e.user)
	if err := e.cfg.Set("ref.welcome_bonus", "700"); err != nil {
		t.Fatal(err)
	}
	e.pay(t, e.user.ID, 1000)
	e.topup(t, 5000)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	friend := friendBuys(t, e, 2001, tr, 15000) // 10% с первой покупки: 1500
	e.pay(t, friend.ID, 15000)
	out, err := e.c.BuyGift(ctx, friend.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 3003), out.Code); err != nil {
		t.Fatal(err)
	}
	// Подарок не первая покупка, а процент со следующих покупок пока 0: бонуса нет.
	if err := e.cfg.Set("ref.each_percent", "5"); err != nil {
		t.Fatal(err)
	}
	e.pay(t, friend.ID, 15000)
	out, err = e.c.BuyGift(ctx, friend.ID, tr.ID, 30, periodPrice(tr, 30), giftKey+"2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 3004), out.Code); err != nil {
		t.Fatal(err)
	}
	const earned = 1500 + 750 // 10% с первой покупки и 5% со второго подарка
	st, err := e.c.RefStats(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	m, err := e.c.RefMoney(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	list, err := e.c.RefLeaders(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	var leader int64 = -1
	for _, r := range list {
		if r.UserID == e.user.ID {
			leader = r.Earned
		}
	}
	if st.Earned != earned || m.Earned != earned || leader != earned {
		t.Fatalf("заработано: у абонента %d, к выводу %d, в списке %d, ждали %d", st.Earned, m.Earned, leader, earned)
	}
}

// Можно вывести = max(0, min(баланс − удержанное, заработано − выплачено − в заявке − удержанное)): не больше
// заработанного на друзьях и не больше баланса, выплаченное и замороженное в заявке вычитаются. Здесь удержания нет,
// удержанное проверяют тесты удержания.
func TestRefMoneyAvailable(t *testing.T) {
	cases := []struct {
		name                    string
		balance, paid, open     int64
		wantAvailable, wantOpen int64
	}{
		{"баланс больше заработанного", 5000, 0, 0, 1500, 0},
		{"часть потрачена на подписку", 300, 0, 0, 300, 0},
		{"выплачено и в заявке", 5000, 400, 200, 900, 200},
		{"выведено всё", 5000, 1500, 0, 0, 0},
		{"пусто", 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			setCfg(t, e, "ref.withdraw_hold_days", "0")
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
			friendBuys(t, e, 2001, tr, 15000)
			u, err := e.st.User(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			u.Balance = c.balance
			e.st.SetUser(u)
			addWithdrawal(t, e, c.paid, core.WithdrawPaid)
			addWithdrawal(t, e, c.open, core.WithdrawOpen)
			m, err := e.c.RefMoney(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := core.RefMoney{Balance: c.balance, Earned: 1500, Paid: c.paid, Pending: c.open, Available: c.wantAvailable}
			if !reflect.DeepEqual(m, want) {
				t.Fatalf("деньги за друзей %+v, ждали %+v", m, want)
			}
		})
	}
}

// addWithdrawal пишет заявку прямо в хранилище: открытую или сразу закрытую со статусом status.
func addWithdrawal(t *testing.T, e *env, amount int64, status core.WithdrawStatus) {
	t.Helper()
	if amount == 0 {
		return
	}
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		id, err := tx.CreateWithdrawal(core.Withdrawal{UserID: e.user.ID, Amount: amount, Details: "Карта 0000 0000 0000 1234",
			CreatedAt: e.clock.Now()})
		if err != nil || status == core.WithdrawOpen {
			return err
		}
		ok, err := tx.CloseWithdrawal(core.Withdrawal{ID: id, Status: status, AdminTg: owner, DecidedAt: e.clock.Now()})
		if err == nil && !ok {
			err = errors.New("заявка не закрылась")
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Открытая заявка у абонента одна: вторую хранилище не пускает. Закрытую заявку второй раз не закрыть,
// после её закрытия можно открыть новую.
func TestWithdrawalOneOpen(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	at := e.clock.Now()
	w := core.Withdrawal{UserID: e.user.ID, Amount: 500, Details: "Карта 0000 0000 0000 1234", CreatedAt: at}
	var id int64
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		var err error
		id, err = tx.CreateWithdrawal(w)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateWithdrawal(w)
		return err
	})
	if !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("вторая открытая заявка: %v", err)
	}
	err = e.st.Tx(ctx, func(tx core.Tx) error {
		open, err := tx.OpenWithdrawal(e.user.ID)
		if err != nil {
			return err
		}
		want := w
		want.ID, want.Status = id, core.WithdrawOpen
		if open != want {
			t.Errorf("открытая заявка %+v, ждали %+v", open, want)
		}
		close := core.Withdrawal{ID: id, Status: core.WithdrawRejected, Reason: "нет реквизитов", AdminTg: owner, DecidedAt: at}
		if ok, err := tx.CloseWithdrawal(close); err != nil || !ok {
			t.Errorf("закрытие: %v %v", ok, err)
		}
		if ok, err := tx.CloseWithdrawal(close); err != nil || ok {
			t.Errorf("второе закрытие: %v %v", ok, err)
		}
		if _, err := tx.OpenWithdrawal(e.user.ID); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("открытая после закрытия: %v", err)
		}
		got, err := tx.Withdrawal(id)
		want.Status, want.Reason, want.AdminTg, want.DecidedAt = core.WithdrawRejected, "нет реквизитов", owner, at
		if err != nil || got != want {
			t.Errorf("закрытая заявка %+v %v, ждали %+v", got, err, want)
		}
		_, err = tx.CreateWithdrawal(w)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
