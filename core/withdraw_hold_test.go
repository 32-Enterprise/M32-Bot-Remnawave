package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Бонус за покупку друга можно вывести через ref.withdraw_hold_days после начисления. До этого абонент видит его
// как «станет доступно позже» с ближайшей датой, а заявка на него не проходит.
func TestWithdrawHold(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.withdraw_hold_days", "14")
	steps := []struct {
		name         string
		wait         time.Duration
		friendBuys   bool
		avail, later int64
		laterAt      time.Time
	}{
		{"друг купил сегодня", 0, true, 0, 1500, t0.Add(14 * day)},
		{"второй друг купил через 13 дней", 13 * day, true, 0, 3000, t0.Add(14 * day)},
		{"первый бонус прошёл удержание", day, false, 1500, 1500, t0.Add(27 * day)},
		{"оба прошли", 13 * day, false, 3000, 0, time.Time{}},
	}
	for _, s := range steps {
		e.clock.Add(s.wait)
		if s.friendBuys {
			e.friendBuysVia(t, "fake")
		}
		m := e.money(t)
		if m.Available != s.avail || m.Later != s.later || !m.LaterAt.Equal(s.laterAt) {
			t.Fatalf("%s: %+v", s.name, m)
		}
		if _, err := e.withdrawAs(m.Available + 100); !errors.Is(err, core.ErrWithdrawTooMuch) {
			t.Fatalf("%s: заявка больше доступного: %v", s.name, err)
		}
	}
}

// Удержание не мешает тратить бонус на подписку сразу. «Станет доступно позже» не больше баланса.
func TestWithdrawHoldSpendNow(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.withdraw_hold_days", "14")
	e.friendBuysVia(t, "fake")
	cheap := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 1000})
	if _, err := e.c.Buy(context.Background(), e.user.ID, cheap.ID, 7); err != nil {
		t.Fatalf("бонус на удержании не тратится на подписку: %v", err)
	}
	if m := e.money(t); m.Balance != 500 || m.Available != 0 || m.Later != 500 {
		t.Fatalf("после покупки: %+v", m)
	}
}

// Удержание не обходится тратой: удержанный бонус остаётся на балансе, а покупка сначала уменьшает то, что уже
// можно вывести. Старый бонус прошёл удержание, свежий нет, абонент тратит сумму старого: вывести нечего, свежий
// бонус станет доступен позже, а возврат платежа за него снимает его с баланса целиком.
func TestWithdrawHoldSpendFirst(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.withdraw_hold_days", "14")
	e.friendBuysVia(t, "fake")
	e.clock.Add(15 * day)
	_, fresh := e.friendBuysVia(t, "fake")
	if m := e.money(t); m.Balance != 3000 || m.Available != 1500 || m.Later != 1500 {
		t.Fatalf("до траты: %+v", m)
	}
	cheap := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 1500})
	if _, err := e.c.Buy(context.Background(), e.user.ID, cheap.ID, 7); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Balance != 1500 || m.Available != 0 || m.Later != 1500 || !m.LaterAt.Equal(t0.Add(29*day)) {
		t.Fatalf("после траты: %+v", m)
	}
	if _, err := e.withdrawAs(1500); !errors.Is(err, core.ErrWithdrawTooMuch) {
		t.Fatalf("вывод удержанного после траты: %v", err)
	}
	if err := refundWays[0].refund(e, fresh); err != nil {
		t.Fatal(err)
	}
	if rows := e.backRows(); len(rows) != 1 || rows[0].Amount != -1500 {
		t.Fatalf("строки снятия %+v", rows)
	}
	if m := e.money(t); m.Balance != 0 || m.Available != 0 || m.Later != 0 {
		t.Fatalf("после возврата: %+v", m)
	}
}

// Возврат платежа за удержанный бонус не задевает уже доступное: снятая доля не считается ещё и удержанной.
func TestWithdrawHoldRefund(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.withdraw_hold_days", "14")
	e.friendBuysVia(t, "fake")
	e.clock.Add(14 * day)
	_, p := e.friendBuysVia(t, "fake")
	e.clock.Add(day)
	if err := refundWays[0].refund(e, p); err != nil {
		t.Fatal(err)
	}
	if m := e.money(t); m.Balance != 1500 || m.Earned != 1500 || m.Available != 1500 || m.Later != 0 || !m.LaterAt.IsZero() {
		t.Fatalf("после возврата удержанного: %+v", m)
	}
}

// Гонка возврата платежа друга и заявки на вывод бонуса за него: что бы ни прошло первым, возврат один, бонус снят
// целиком, баланс не ниже нуля, а прошедшая заявка отклонена самим возвратом.
func TestRefBackRaceWithdraw(t *testing.T) {
	e := newRefBackEnv(t)
	_, p := e.friendBuysVia(t, "fake")
	errs := race(func(i int) error {
		if i%2 == 0 {
			_, err := e.withdrawAs(1500)
			return err
		}
		return refundWays[0].refund(e, p)
	})
	opened := 0
	for i, err := range errs {
		switch {
		case i%2 == 1 && err != nil:
			t.Fatalf("возврат %d: %v", i, err)
		case i%2 == 0 && err == nil:
			opened++
		case i%2 == 0 && !errors.Is(err, core.ErrWithdrawTooMuch) && !errors.Is(err, core.ErrWithdrawOpen):
			t.Fatalf("заявка %d: %v", i, err)
		}
	}
	m := e.money(t)
	if opened > 1 || m.Balance != 0 || m.Earned != 0 || m.Available != 0 || m.Pending != 0 {
		t.Fatalf("заявок %d, деньги %+v", opened, m)
	}
	if rows := e.backRows(); len(rows) != 1 || rows[0].Amount != -1500 {
		t.Fatalf("строки снятия %+v при заявках %d", rows, opened)
	}
}

// Удержанные бонусы освобождаются каждый в свой день, а вывести можно не больше баланса. Баланс меньше удержанного:
// освобождение раннего бонуса ничего не открывает, и «станет доступно позже» называет день, когда вывести
// действительно станет можно.
func TestWithdrawLaterAtWhenBalanceBelowHeld(t *testing.T) {
	e := newRefBackEnv(t)
	setCfg(t, e.env, "ref.withdraw_hold_days", "14")
	e.friendBuysVia(t, "fake")
	e.clock.Add(5 * day)
	e.friendBuysVia(t, "fake")
	cheap := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 2000})
	if _, err := e.c.Buy(context.Background(), e.user.ID, cheap.ID, 7); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name    string
		at      time.Duration
		avail   int64
		later   int64
		laterAt time.Time
	}{
		{"на шестой день", 6 * day, 0, 1000, t0.Add(19 * day)},
		{"ранний бонус освободился", 14*day + time.Minute, 0, 1000, t0.Add(19 * day)},
		{"оба освободились", 19*day + time.Minute, 1000, 0, time.Time{}},
	}
	for _, s := range steps {
		e.clock.Add(t0.Add(s.at).Sub(e.clock.Now()))
		if m := e.money(t); m.Balance != 1000 || m.Available != s.avail || m.Later != s.later || !m.LaterAt.Equal(s.laterAt) {
			t.Fatalf("%s: %+v", s.name, m)
		}
	}
}
