package core_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

var payUsers atomic.Int64

// makePays создаёт n платежей через ручную кассу в текущий момент часов, paid из них оплачены. Нулевой userID
// значит «каждый от нового абонента»: на одного ядро выставляет не больше нескольких счетов в окно.
func makePays(t *testing.T, c *core.Core, userID int64, n, paid int) {
	t.Helper()
	ctx := context.Background()
	for i := range n {
		id := userID
		if id == 0 {
			u, err := c.Register(ctx, 100000+payUsers.Add(1), "p", "ru")
			if err != nil {
				t.Fatal(err)
			}
			id = u.ID
		}
		p, _, err := c.CreatePayment(ctx, id, "manual", 10000)
		if err != nil {
			t.Fatal(err)
		}
		if i < paid {
			if err := c.ConfirmManual(ctx, core.AsActor(owner), p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Сценарий спеки: за неделю 100 платежей, оплачено 80, неделей раньше 70 из 100: доля 80 %, +10 пунктов.
func TestPayStatsWeekOverWeek(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	e.clock.Add(-4 * 24 * time.Hour) // 28 декабря
	makePays(t, c, 0, 100, 70)
	e.clock.Add(7 * 24 * time.Hour) // 4 января
	makePays(t, c, 0, 100, 80)

	st, err := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(8))
	if err != nil {
		t.Fatal(err)
	}
	p := st.Pay
	if p.Now.Created != 100 || p.Now.Paid != 80 || !p.Now.HasRate || p.Now.RatePct != 80 {
		t.Errorf("неделя: %+v", p.Now)
	}
	if p.Prev.Created != 100 || p.Prev.Paid != 70 || p.Prev.RatePct != 70 || !p.PrevFrom.Equal(janDay(1).AddDate(0, 0, -7)) {
		t.Errorf("прошлая неделя: %+v с %v", p.Prev, p.PrevFrom)
	}
	if !p.HasDelta || p.RateDelta != 10 {
		t.Errorf("разница: %+v", p)
	}
}

func TestPayStatsTable(t *testing.T) {
	for _, tc := range []struct {
		name              string
		prevN, prevPaid   int
		nowN, nowPaid     int
		rate, prevRate    int
		hasRate, hasDelta bool
		delta             int
	}{
		{"доля растёт", 10, 5, 10, 8, 80, 50, true, true, 30},
		{"доля падает", 10, 9, 10, 6, 60, 90, true, true, -30},
		{"без изменений", 4, 2, 6, 3, 50, 50, true, true, 0},
		{"округление 2 из 3", 3, 1, 3, 2, 67, 33, true, true, 34},
		{"нет платежей сейчас", 5, 5, 0, 0, 0, 100, false, false, 0},
		{"нет прошлого периода", 0, 0, 4, 1, 25, 0, true, false, 0},
		{"совсем пусто", 0, 0, 0, 0, 0, 0, false, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			e, c, _ := statsEnv(t)
			e.clock.Add(-3 * 24 * time.Hour) // 29 декабря
			makePays(t, c, 0, tc.prevN, tc.prevPaid)
			e.clock.Add(4 * 24 * time.Hour) // 2 января
			makePays(t, c, 0, tc.nowN, tc.nowPaid)
			// Период 1-3 января, прошлый 29-31 декабря.
			st, err := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(4))
			if err != nil {
				t.Fatal(err)
			}
			p := st.Pay
			if p.Now.HasRate != tc.hasRate || (tc.hasRate && p.Now.RatePct != tc.rate) || p.HasDelta != tc.hasDelta || (tc.hasDelta && p.RateDelta != tc.delta) {
				t.Errorf("доля %+v, разница %d (%v), ждали %d %% и %d (%v)", p.Now, p.RateDelta, p.HasDelta, tc.rate, tc.delta, tc.hasDelta)
			}
			if p.Prev.Created != tc.prevN || p.Prev.Paid != tc.prevPaid || (p.Prev.HasRate && p.Prev.RatePct != tc.prevRate) {
				t.Errorf("прошлый период %+v", p.Prev)
			}
		})
	}
}

// Возвраты считаются в день возврата.
func TestPayStatsRefunds(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	u, _ := c.UserByTg(ctx, 1001)
	p, inv, err := c.CreatePayment(ctx, u.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "r-1", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(24 * time.Hour)
	if err := c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
	day1, _ := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(2))
	day2, _ := c.Stats(ctx, core.AsActor(owner), janDay(2), janDay(3))
	if day1.Pay.Now.Refunds != 0 || day2.Pay.Now.Refunds != 1 || day2.Pay.Now.RefundSum != 30000 {
		t.Errorf("возвраты: день 1 %+v, день 2 %+v", day1.Pay.Now, day2.Pay.Now)
	}
	// Возвращённый платёж остаётся оплаченным в день создания: возврат не портит долю.
	if day1.Pay.Now.Paid != 1 || day1.Pay.Now.RatePct != 100 {
		t.Errorf("доля дня 1: %+v", day1.Pay.Now)
	}
	// Для второго дня прошлый период это первый.
	if day2.Pay.Prev.Refunds != 0 || day2.Pay.Prev.Paid != 1 {
		t.Errorf("прошлый для дня 2: %+v", day2.Pay.Prev)
	}
}

// Неудачная покупка это недостача без оплаты в течение суток после неё.
func TestPayStatsFailedPurchases(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	rich, _ := c.Register(ctx, 3001, "rich", "ru")
	short := func(userID int64, key string) {
		t.Helper()
		out, err := c.BuyOrRemember(ctx, userID, tr.ID, 30, tr.Periods[0].Price, key)
		if err != nil || out.Short == nil {
			t.Fatalf("недостача не вышла: %+v %v", out, err)
		}
	}
	// 1. Недостача и оплата через час: не неудача.
	short(e.user.ID, "short-key-0000000001")
	e.clock.Add(time.Hour)
	makePays(t, c, e.user.ID, 1, 1)
	// 2. Недостача и тишина: неудача. Повторные нажатия в тот же день считаются один раз.
	short(rich.ID, "short-key-0000000002")
	short(rich.ID, "short-key-0000000003")
	// 3. Недостача, оплата только через двое суток: неудача.
	other, _ := c.Register(ctx, 3002, "late", "ru")
	short(other.ID, "short-key-0000000004")
	e.clock.Add(48 * time.Hour)
	makePays(t, c, other.ID, 1, 1)

	st, err := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(5))
	if err != nil {
		t.Fatal(err)
	}
	if st.Pay.Now.Failed != 2 {
		t.Errorf("неудачных покупок %d, ждали 2", st.Pay.Now.Failed)
	}
}

func TestPayStatsFromBotCart(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	if err := c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 25000); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GiftQuote(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	st, _ := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(2))
	if st.Pay.Now.Pending != 1 { // показ цены подарка ничего не отмечает, только запомненный выбор подписки
		t.Errorf("ждущих оплаты %d, ждали 1", st.Pay.Now.Pending)
	}
}

// Итог дня в теме «Сводка» несёт долю оплат и разницу с позавчера.
func TestSummaryCarriesPayStats(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	e.clock.Add(-24 * time.Hour) // 31 декабря: позавчера для итога 2 января
	makePays(t, c, 0, 4, 2)      // 50 %
	e.clock.Add(24 * time.Hour)  // 1 января, вчера
	makePays(t, c, 0, 5, 4)      // 80 %
	e.st.DropTasks()
	e.clock.Add(21 * time.Hour) // 2 января, 9:00
	if n, err := c.SendSummary(ctx); err != nil || n != 1 {
		t.Fatalf("итог: %d %v", n, err)
	}
	got := summaryTasks(t, e)
	if len(got) != 1 {
		t.Fatalf("итогов %d", len(got))
	}
	v := got[0].Vars
	if v["paid"] != "4" || v["created"] != "5" || v["rate"] != "80 %" || v["rate_delta"] != "+30" || v["failed"] != "0" || v["refunds"] != "0" {
		t.Fatalf("подстановки: %+v", v)
	}
}

// Без платежей прочерк: делить не на что.
func TestSummaryPayStatsEmpty(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	e.st.DropTasks()
	e.clock.Add(21 * time.Hour)
	if _, err := c.SendSummary(ctx); err != nil {
		t.Fatal(err)
	}
	v := summaryTasks(t, e)[0].Vars
	if v["rate"] != "-" || v["rate_delta"] != "-" || v["created"] != "0" {
		t.Fatalf("подстановки: %+v", v)
	}
}

// Пополнил Stars, купил подарок, платёж возвращён: подарок закрыт, денег из ничего не появилось.
func TestRefundClosesOpenGift(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	p, inv, err := c.CreatePayment(ctx, e.user.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "gift-ch", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	out, err := c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	// Пока платёж не возвращён, подарок живой.
	if err := c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ClaimGift(ctx, newEnvUser(t, e.env, 2002), out.Code); !errors.Is(err, core.ErrGiftGone) {
		t.Fatalf("подарок оплаченного и возвращённого платежа получен: %v", err)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("баланс %d, ждали 0", b)
	}
	hist, _ := c.History(ctx, e.user.ID, 20)
	var plus int64
	for _, h := range hist {
		if h.RefType == "gift_refund" {
			t.Errorf("подарок вернулся деньгами: %+v", h)
		}
		if h.Amount > 0 {
			plus += h.Amount
		}
	}
	if plus != 30000 { // только само зачисление платежа
		t.Errorf("плюсовых движений на %d, ждали 30000", plus)
	}
	gifts, _ := c.MyGifts(ctx, e.user.ID)
	if gifts[0].Status(e.clock.Now()) != "refunded" {
		t.Errorf("статус подарка %s", gifts[0].Status(e.clock.Now()))
	}
}

// Остаток покрывают новые подарки, а полученный подарок не закрывается.
func TestRefundKeepsClaimedGift(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 10000})
	p, inv, _ := c.CreatePayment(ctx, e.user.ID, "stars", 30000)
	if err := c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "gift-ch2", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	old, _ := c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if _, err := c.ClaimGift(ctx, newEnvUser(t, e.env, 2002), old.Code); err != nil {
		t.Fatal(err)
	}
	fresh1, _ := c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002")
	fresh2, _ := c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000003")
	// На балансе 0, остаток 30000: закрываются оба открытых, полученный остаётся.
	if err := c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
	for _, g := range []core.GiftOutcome{fresh1, fresh2} {
		if _, err := c.ClaimGift(ctx, newEnvUser(t, e.env, 3000+g.Gift.ID), g.Code); !errors.Is(err, core.ErrGiftGone) {
			t.Errorf("открытый подарок не закрыт: %v", err)
		}
	}
	gifts, _ := c.MyGifts(ctx, e.user.ID)
	var claimed int
	for _, g := range gifts {
		if g.Status(e.clock.Now()) == "claimed" {
			claimed++
		}
	}
	if claimed != 1 {
		t.Errorf("полученных подарков %d, ждали 1", claimed)
	}
}

// Недостача моложе суток ещё может оплатиться: она ждёт и не считается сорвавшейся, через сутки становится сорвавшейся.
func TestPayStatsFreshShortIsPending(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	if out, err := c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, tr.Periods[0].Price, "short-key-0000000001"); err != nil || out.Short == nil {
		t.Fatalf("недостача: %+v %v", out, err)
	}
	e.clock.Add(time.Hour)
	st, _ := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(2))
	if st.Pay.Now.Failed != 0 || st.Pay.Now.Pending != 1 {
		t.Fatalf("через час: %+v", st.Pay.Now)
	}
	e.clock.Add(24 * time.Hour)
	st, _ = c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(2))
	if st.Pay.Now.Failed != 1 || st.Pay.Now.Pending != 0 {
		t.Fatalf("через сутки: %+v", st.Pay.Now)
	}
}

// Отметки недостач живут 30 дней, потом чистятся вместе с кабинетными.
func TestShortMarksPruned(t *testing.T) {
	ctx := context.Background()
	e, c, _ := statsEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	if _, err := c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, tr.Periods[0].Price, "short-key-0000000001"); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		st, _ := c.Stats(ctx, core.AsActor(owner), janDay(1), janDay(2))
		return st.Pay.Now.Failed + st.Pay.Now.Pending
	}
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := c.CleanCabinet(ctx); err != nil || count() != 1 {
		t.Fatalf("через 29 дней: %d %v", count(), err)
	}
	e.clock.Add(2 * 24 * time.Hour)
	if _, err := c.CleanCabinet(ctx); err != nil || count() != 0 {
		t.Fatalf("через 31 день: %d %v", count(), err)
	}
}
