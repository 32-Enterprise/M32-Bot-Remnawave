package core_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// daysEnv это режим «дни» с 7 днями за друга, у пригласившего (e.user) годовая подписка, друг пришёл по его ссылке.
func daysEnv(t *testing.T, e *env) (core.Subscription, core.User) {
	t.Helper()
	ctx := context.Background()
	refDaysMode(t, e, "7")
	year := e.tariff(t, "Год", core.Period{Days: 365, Price: 1000})
	e.topup(t, 1000)
	sub, err := e.c.Buy(ctx, e.user.ID, year.ID, 365)
	if err != nil {
		t.Fatal(err)
	}
	friend, err := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	return sub, friend
}

// refDaysGot это сколько дней начислено пригласившему по отметкам ref_days (список «Кто сколько привёл»)
// и на сколько сдвинулся конец его подписки от before.
func refDaysGot(t *testing.T, e *env, before core.Subscription) (marked int, moved time.Duration) {
	t.Helper()
	ctx := context.Background()
	list, err := e.c.RefLeaders(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range list {
		if r.UserID == e.user.ID {
			marked = r.Days
		}
	}
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return marked, sub.ExpiresAt.Sub(before.ExpiresAt)
}

func wantRefDays(t *testing.T, e *env, before core.Subscription, days int, when string) {
	t.Helper()
	marked, moved := refDaysGot(t, e, before)
	if marked != days || moved != time.Duration(days)*24*time.Hour {
		t.Fatalf("%s: отмечено %d дней, подписка длиннее на %v, ждали %d дней", when, marked, moved, days)
	}
}

// Подарок: дни пригласившему приходят, когда подарок друга забрали, а не при покупке: до этого он может
// вернуться деньгами.
func TestReferralDaysGift(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	before, friend := daysEnv(t, e)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.pay(t, friend.ID, 15000)
	out, err := e.c.BuyGift(ctx, friend.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	wantRefDays(t, e, before, 0, "подарок куплен")
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 3003), out.Code); err != nil {
		t.Fatal(err)
	}
	wantRefDays(t, e, before, 7, "подарок забрали")
}

// Платный пробный: в режиме денег это покупка с бонусом, как раньше. В режиме дней пробный не первая покупка
// и права не сжигает: дни приходят за покупку тарифа после него.
func TestReferralDaysPaidTrial(t *testing.T) {
	for _, mode := range []string{"money", "days"} {
		t.Run(mode, func(t *testing.T) {
			e := newTrialEnv(t, "paid")
			ctx := context.Background()
			before, friend := daysEnv(t, e.env)
			if err := e.cfg.Set("ref.reward", mode); err != nil {
				t.Fatal(err)
			}
			e.pay(t, friend.ID, trialPrice+price)
			bal := e.balance(t)
			if _, err := e.c.BuyTrial(ctx, friend.ID, e.plan.ID, 30, trialPrice, "trial-key-000000001"); err != nil {
				t.Fatal(err)
			}
			if mode == "money" {
				if got := e.balance(t) - bal; got != trialPrice/10 {
					t.Fatalf("бонус за платный пробный %d, ждали 10%% от цены", got)
				}
				return
			}
			wantRefDays(t, e.env, before, 0, "платный пробный")
			if _, err := e.c.Buy(ctx, friend.ID, e.plan.ID, 30); err != nil {
				t.Fatal(err)
			}
			wantRefDays(t, e.env, before, 7, "тариф после пробного")
			if e.balance(t) != bal {
				t.Fatalf("в режиме дней пригласившему пришли деньги: %d", e.balance(t)-bal)
			}
			// Пробный того, кого никто не приглашал, бонусов не трогает.
			alone := newEnvUser(t, e.env, 3003)
			e.pay(t, alone, trialPrice)
			if _, err := e.c.BuyTrial(ctx, alone, e.plan.ID, 30, trialPrice, "trial-key-000000002"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Отложенная смена тарифа: первая покупка друга это смена, которая ждёт конца его подписки. Дни приходят в день
// смены, когда отменить её уже нельзя, а не в день оплаты.
func TestReferralDaysQueuedPlan(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	before, friend := daysEnv(t, e)
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	// Подписку другу подарил сам пригласивший: подарок от него не первая покупка друга.
	e.topup(t, 15000)
	if _, err := e.c.ClaimGift(ctx, friend.ID, giftFor(t, e, month, 30, giftKey)); err != nil {
		t.Fatal(err)
	}
	e.pay(t, friend.ID, 1000)
	sub, err := e.c.Buy(ctx, friend.ID, before.TariffID, 365)
	if err != nil || sub.NextTariffID != before.TariffID {
		t.Fatalf("смена не ждёт: %+v %v", sub, err)
	}
	wantRefDays(t, e, before, 0, "смена оплачена")
	e.clock.Add(31 * day)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	wantRefDays(t, e, before, 7, "смена включилась")
}

// Мягкий доступ: дни пригласившему считаются от старой даты окончания, мягкий доступ снимается, панель
// узнаёт новую дату.
func TestReferralDaysGrace(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	graceOn(t, e)
	refDaysMode(t, e, "7")
	before := e.boughtLimited(t)
	e.clock.Add(31 * gDay)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); s.GraceUntil.IsZero() {
		t.Fatalf("пригласивший не в мягком доступе: %+v", s)
	}
	friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	tr := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 5000})
	e.pay(t, friend.ID, 5000)
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 7); err != nil {
		t.Fatal(err)
	}
	wantRefDays(t, e, before, 7, "в мягком доступе")
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.Status != core.SubActive || !got.GraceUntil.IsZero() {
		t.Fatalf("мягкий доступ не снят: %+v", got)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !pu.Enabled || !pu.ExpireAt.Equal(got.ExpiresAt) {
		t.Fatalf("в панели: %+v, ждали до %v", pu, got.ExpiresAt)
	}
}

// Повторные оплаты и покупки друга дней не добавляют: дни только за первую, уведомление одно.
func TestReferralDaysOnce(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	before, friend := daysEnv(t, e)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 5000})
	for range 3 {
		e.pay(t, friend.ID, 5000)
		if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
	}
	wantRefDays(t, e, before, 7, "три покупки")
	if st, err := e.c.RefStats(ctx, e.user.ID); err != nil || st.Days != 7 || st.Earned != 0 {
		t.Fatalf("цифры приглашений %+v %v, ждали 7 дней и 0 денег", st, err)
	}
	n := 0
	for _, k := range notifyKeys(t, e) {
		if k == "notify.ref_days" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("уведомлений о днях %d, ждали одно", n)
	}
}

// Две покупки друга одновременно: дни и отметка о них один раз. Тестовое хранилище выполняет транзакции
// по одной, поэтому гонка проверяется на SQLite.
func TestReferralDaysRace(t *testing.T) {
	if os.Getenv("WORKER_CORE_STORE") != "sqlite" {
		t.Skip("гонки проверяются на SQLite: WORKER_CORE_STORE=sqlite")
	}
	e := newEnv(t)
	ctx := context.Background()
	before, friend := daysEnv(t, e)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 5000})
	e.pay(t, friend.ID, 5000*racers)
	for i, err := range race(func(int) error {
		_, err := e.c.Buy(ctx, friend.ID, tr.ID, 30)
		return err
	}) {
		if err != nil {
			t.Fatalf("покупка %d: %v", i, err)
		}
	}
	wantRefDays(t, e, before, 7, "гонка покупок")
}
