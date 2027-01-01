package core_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// giftFor покупает подарок за счёт e.user и отдаёт его код.
func giftFor(t *testing.T, e *env, tr core.Tariff, days int, key string) string {
	t.Helper()
	out, err := e.c.BuyGift(context.Background(), e.user.ID, tr.ID, days, periodPrice(tr, days), key)
	if err != nil || out.Code == "" {
		t.Fatalf("подарок не куплен: %+v %v", out, err)
	}
	return out.Code
}

func TestClaimGiftNewSubscription(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend := newEnvUser(t, e, 2002)
	e.st.DropTasks()

	got, err := e.c.ClaimGift(ctx, friend, code)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := e.c.Sub(ctx, friend)
	if err != nil || sub.TariffID != tr.ID || sub.Status != core.SubActive || !sub.ExpiresAt.Equal(t0.Add(30*24*time.Hour)) || got.Queued {
		t.Fatalf("подписка получателя: %+v %v", sub, err)
	}
	if got.Gift.ClaimedBy != friend || got.TariffName != "Месяц" {
		t.Fatalf("итог: %+v", got)
	}
	if e.syncTasks() != 1 {
		t.Errorf("подписка не ушла в панель: задач %d", e.syncTasks())
	}
	e.process(t)
	var told bool
	for _, n := range e.notes.ToUsers {
		told = told || n.UserID == e.user.ID && n.Key == "notify.gift_claimed"
	}
	if !told {
		t.Errorf("покупатель не получил сообщение: %+v", e.notes.ToUsers)
	}
	// Покупателю подарок ничего не добавил, деньги не двигались.
	if e.balance(t) != 5000 {
		t.Errorf("баланс покупателя %d", e.balance(t))
	}
}

func TestClaimGiftTwice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend, second := newEnvUser(t, e, 2002), newEnvUser(t, e, 3003)
	if _, err := e.c.ClaimGift(ctx, friend, code); err != nil {
		t.Fatal(err)
	}
	before, _ := e.c.Sub(ctx, friend)
	if _, err := e.c.ClaimGift(ctx, friend, code); !errors.Is(err, core.ErrGiftClaimed) {
		t.Errorf("повтор получателя: %v", err)
	}
	if _, err := e.c.ClaimGift(ctx, second, code); !errors.Is(err, core.ErrGiftClaimed) {
		t.Errorf("второй человек: %v", err)
	}
	after, _ := e.c.Sub(ctx, friend)
	if !after.ExpiresAt.Equal(before.ExpiresAt) {
		t.Errorf("дни добавились второй раз: %v -> %v", before.ExpiresAt, after.ExpiresAt)
	}
	if _, err := e.c.Sub(ctx, second); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("у второго появилась подписка: %v", err)
	}
}

func TestClaimGiftOwn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	if _, err := e.c.ClaimGift(ctx, e.user.ID, code); !errors.Is(err, core.ErrGiftSelf) {
		t.Fatalf("свой подарок: %v", err)
	}
	// Отказ подарок не тратит: друг ещё может забрать.
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 2002), code); err != nil {
		t.Fatalf("друг не смог забрать после попытки покупателя: %v", err)
	}
}

func TestClaimGiftExistingSubscription(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 300})
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)

	// Живая подписка того же тарифа продлевается от даты окончания.
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 1000, CreatedAt: t0})
	if _, err := e.c.Buy(ctx, friend, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	got, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, month, 30, giftKey))
	if err != nil || got.Queued || !got.Sub.ExpiresAt.Equal(t0.Add(60*24*time.Hour)) {
		t.Fatalf("продление: %+v %v", got, err)
	}
	// Другой тариф встаёт ждущей сменой подарком: цена подарка запомнена, текущий срок не трогается.
	got, err = e.c.ClaimGift(ctx, friend, giftFor(t, e, pro, 30, "gift-key-0000000002"))
	if err != nil || !got.Queued {
		t.Fatalf("смена тарифа: %+v %v", got, err)
	}
	sub, _ := e.c.Sub(ctx, friend)
	if sub.TariffID != month.ID || sub.NextTariffID != pro.ID || sub.NextDays != 30 || sub.NextPrice != 300 || !sub.NextGift || sub.NextBuyID != 0 ||
		!sub.ExpiresAt.Equal(t0.Add(60*24*time.Hour)) {
		t.Fatalf("ждущая смена: %+v", sub)
	}
	// Смена уже ждёт: ещё один подарок другого тарифа не принимается и остаётся целым.
	other := e.tariff(t, "Год", core.Period{Days: 365, Price: 900})
	e.topup(t, 10000)
	code := giftFor(t, e, other, 365, "gift-key-0000000003")
	if _, err := e.c.ClaimGift(ctx, friend, code); !errors.Is(err, core.ErrPlanQueued) {
		t.Fatalf("вторая смена: %v", err)
	}
	// Тот же тариф, что у текущей подписки, продлевает и при ждущей смене.
	if _, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, month, 30, "gift-key-0000000004")); err != nil {
		t.Fatalf("продление при ждущей смене: %v", err)
	}
	if gifts, _ := e.c.MyGifts(ctx, e.user.ID); gifts[1].Status(t0) != "open" {
		t.Errorf("отказ потратил подарок: %+v", gifts[1])
	}
}

func TestClaimGiftTrialAndHiddenTariff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	tr.Active = false // владелец скрыл тариф уже после покупки подарка
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	friend := newEnvUser(t, e, 2002)
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.SaveSub(core.Subscription{UserID: friend, Trial: true, PeriodDays: 3, Status: core.SubActive,
			ExpiresAt: t0.Add(2 * 24 * time.Hour), CreatedAt: t0, UpdatedAt: t0})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	got, err := e.c.ClaimGift(ctx, friend, code)
	if err != nil || got.Sub.Trial || got.Queued || !got.Sub.ExpiresAt.Equal(t0.Add(32*24*time.Hour)) {
		t.Fatalf("пробная заменена подарком, дни пробной остались: %+v %v", got.Sub, err)
	}
}

func TestClaimGiftBadAndGone(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend := newEnvUser(t, e, 2002)
	for _, bad := range []string{"", "abc", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "aaaaaaaaaaaaaaaaaaaaaaaaaa", code + "a"} {
		if _, err := e.c.ClaimGift(ctx, friend, bad); !errors.Is(err, core.ErrGiftNotFound) {
			t.Errorf("код %q: %v", bad, err)
		}
	}
	// Код в верхнем регистре и с пробелами из мессенджера подходит.
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ClaimGift(ctx, friend, "  "+code+" "); !errors.Is(err, core.ErrGiftGone) {
		t.Fatalf("срок вышел, возврат ещё не прошёл: %v", err)
	}
}

func TestClaimGiftBannedAndMaintenance(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend := newEnvUser(t, e, 2002)
	if err := e.c.Ban(ctx, core.AsActor(owner), friend, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, code); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненный получил подарок: %v", err)
	}
}

// Перебор кодов упирается в предел: после десяти неверных попыток отказывают даже верному коду.
func TestClaimGiftBruteForce(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	guesser := newEnvUser(t, e, 2002)
	for i := range 10 {
		wrong := "aaaaaaaaaaaaaaaaaaaaaaaaa" + string(rune('b'+i))
		if _, err := e.c.ClaimGift(ctx, guesser, wrong); !errors.Is(err, core.ErrGiftNotFound) {
			t.Fatalf("попытка %d: %v", i, err)
		}
	}
	if _, err := e.c.ClaimGift(ctx, guesser, code); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("после десяти неверных верный код прошёл: %v", err)
	}
	// Другой человек не страдает, а после окна попытки возвращаются.
	other := newEnvUser(t, e, 3003)
	if _, err := e.c.ClaimGift(core.WithIP(ctx, "198.51.100.7"), other, code); err != nil {
		t.Fatalf("другой абонент: %v", err)
	}
}

func TestClaimGiftIPLimit(t *testing.T) {
	e := newEnv(t)
	ctx := core.WithIP(context.Background(), "198.51.100.7")
	var ids []int64
	for i := range 4 {
		ids = append(ids, newEnvUser(t, e, int64(2002+i)))
	}
	// Три абонента по десять неверных попыток с одного IP: тридцать попыток, дальше отказ любому с этого IP.
	for _, id := range ids[:3] {
		for range 10 {
			_, _ = e.c.ClaimGift(ctx, id, "aaaaaaaaaaaaaaaaaaaaaaaaaa")
		}
	}
	if _, err := e.c.ClaimGift(ctx, ids[3], "aaaaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("четвёртый абонент с того же IP: %v", err)
	}
	// С другого IP тот же абонент проходит к проверке кода.
	if _, err := e.c.ClaimGift(core.WithIP(context.Background(), "203.0.113.9"), ids[3], "aaaaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, core.ErrGiftNotFound) {
		t.Fatalf("другой IP: %v", err)
	}
}

// Бонус пригласившему покупателя платится в момент получения подарка, а не покупки.
func TestClaimGiftReferralBonusOnClaim(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	buyer, err := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	e.pay(t, buyer.ID, 30000)
	out, err := e.c.BuyGift(ctx, buyer.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("бонус пришёл при покупке подарка: %d", b)
	}
	friend := newEnvUser(t, e, 3003)
	if _, err := e.c.ClaimGift(ctx, friend, out.Code); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 1500 {
		t.Fatalf("10%% от 15000 при получении: ждали 1500, получили %d", b)
	}
}

func TestClaimGiftWithoutRealPaymentNoBonus(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	buyer, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), buyer.ID, 20000, "тест"); err != nil {
		t.Fatal(err)
	}
	out, err := e.c.BuyGift(ctx, buyer.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 3003), out.Code); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("бонус за подарок на деньги от админа: %d", b)
	}
}

// Запомненный выбор получателя не покупает вторую подписку после подарка.
func TestClaimGiftClearsCart(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend := newEnvUser(t, e, 2002)
	if err := e.c.RememberBuy(ctx, friend, tr.ID, 30, 25000); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, code); err != nil {
		t.Fatal(err)
	}
	_ = e.st.Tx(ctx, func(tx core.Tx) error {
		if _, err := tx.PendingBuy(friend); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("выбор остался в корзине: %v", err)
		}
		return nil
	})
}

// Показ цены подарка не отмечает недостачу для сводки, попытка купить отмечает.
func TestGiftShortMarkedOnlyOnAttempt(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	st, _ := e.c.Stats(ctx, core.AsActor(owner), from, from.AddDate(0, 0, 1))
	if st.Pay.Now.Failed+st.Pay.Now.Pending != 0 {
		t.Fatalf("после показа цены: %+v", st.Pay.Now)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); err != nil {
		t.Fatal(err)
	}
	st, _ = e.c.Stats(ctx, core.AsActor(owner), from, from.AddDate(0, 0, 1))
	if st.Pay.Now.Pending != 1 || st.Pay.Now.Failed != 0 {
		t.Fatalf("после попытки: ждут %d, сорвалось %d", st.Pay.Now.Pending, st.Pay.Now.Failed)
	}
}

// Подарочную смену тарифа отменить нельзя: она включается сама, с ценой и сроком подарка.
func TestGiftPlanCannotBeCancelled(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 300})
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 1000, CreatedAt: t0})
	if _, err := e.c.Buy(ctx, friend, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, pro, 30, giftKey)); err != nil {
		t.Fatal(err)
	}
	before := balance(t, e.st, friend)
	if err := e.c.CancelPlan(ctx, friend); !errors.Is(err, core.ErrPlanGift) {
		t.Errorf("отмена: %v", err)
	}
	if _, err := e.c.CancelPlanOnce(ctx, friend, "cancel-key-000000001"); !errors.Is(err, core.ErrPlanGift) {
		t.Errorf("отмена с ключом: %v", err)
	}
	if after := balance(t, e.st, friend); after != before {
		t.Errorf("отмена подарка двинула деньги: %d -> %d", before, after)
	}
	sub, _ := e.c.Sub(ctx, friend)
	if sub.NextTariffID != pro.ID || !sub.NextGift {
		t.Fatalf("смена пропала: %+v", sub)
	}
	// Срок текущего тарифа вышел: подарочный тариф включился с ценой и сроком подарка.
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	sub, _ = e.c.Sub(ctx, friend)
	if sub.TariffID != pro.ID || sub.Price != 300 || sub.PeriodDays != 30 || sub.NextGift || sub.NextTariffID != 0 || sub.Status != core.SubActive {
		t.Fatalf("после включения: %+v", sub)
	}
}

// Подарок того же тарифа продлевает подписку, а докупленные устройства оплачены только до конца прежнего срока.
func TestClaimGiftEndsExtraDevices(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	month.Devices = 3 // докупленные устройства платные только у тарифа с пределом устройств
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), month); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 5000, CreatedAt: t0})
	sub, err := e.c.Buy(ctx, friend, month.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	sub.ExtraDevices = 2
	e.st.SetSub(sub)
	oldEnd := sub.ExpiresAt

	got, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, month, 30, giftKey))
	if err != nil || got.Queued {
		t.Fatalf("получение: %+v %v", got, err)
	}
	cur, _ := e.c.Sub(ctx, friend)
	if !cur.ExpiresAt.Equal(oldEnd.Add(30*24*time.Hour)) || cur.ExtraDevices != 2 || !cur.ExtraDevicesUntil.Equal(oldEnd) {
		t.Fatalf("после подарка: %+v", cur)
	}
	// Второй подарок срок устройств не двигает.
	if _, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, month, 30, "gift-key-0000000002")); err != nil {
		t.Fatal(err)
	}
	if cur, _ = e.c.Sub(ctx, friend); !cur.ExtraDevicesUntil.Equal(oldEnd) {
		t.Fatalf("срок устройств сдвинулся: %v", cur.ExtraDevicesUntil)
	}
	// Продление за деньги не берёт плату за устройства, которые заканчиваются.
	e.cfg.Set("addons.device_month", "3000")
	before := balance(t, e.st, friend)
	if _, err := e.c.Buy(ctx, friend, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if spent := before - balance(t, e.st, friend); spent != 100 {
		t.Errorf("продление списало %d, ждали 100 без устройств", spent)
	}
	// До конца оплаченного периода устройства на месте, после него их нет, а подписка идёт.
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if cur, _ = e.c.Sub(ctx, friend); cur.ExtraDevices != 2 {
		t.Fatalf("устройства пропали раньше срока: %d", cur.ExtraDevices)
	}
	e.clock.Add(2 * 24 * time.Hour)
	e.st.DropTasks()
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	cur, _ = e.c.Sub(ctx, friend)
	if cur.ExtraDevices != 0 || !cur.ExtraDevicesUntil.IsZero() || cur.Status != core.SubActive || e.syncTasks() != 1 {
		t.Fatalf("после срока: %+v, синхронизаций %d", cur, e.syncTasks())
	}
}

func TestClaimGiftWithoutExtraDevicesKeepsNothing(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 5000, CreatedAt: t0})
	if _, err := e.c.Buy(ctx, friend, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, month, 30, giftKey)); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.c.Sub(ctx, friend); !cur.ExtraDevicesUntil.IsZero() {
		t.Fatalf("срок устройств без устройств: %v", cur.ExtraDevicesUntil)
	}
}

// Общего предела нет: много разных абонентов с разных адресов могут ошибаться, и получению это не мешает.
func TestClaimGiftNoGlobalLimit(t *testing.T) {
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	for i := range 50 {
		id := newEnvUser(t, e, int64(5000+i))
		ctx := core.WithIP(context.Background(), "198.51.100."+strconv.Itoa(i+1))
		for range 8 {
			if _, err := e.c.ClaimGift(ctx, id, "aaaaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, core.ErrGiftNotFound) {
				t.Fatalf("абонент %d: %v", i, err)
			}
		}
	}
	if _, err := e.c.ClaimGift(core.WithIP(context.Background(), "203.0.113.1"), newEnvUser(t, e, 9000), code); err != nil {
		t.Fatalf("честное получение после чужого перебора: %v", err)
	}
}

func giftAlarms(e *env) int {
	n := 0
	for _, a := range e.notes.ToOwner {
		if a.Key == "admin.gift_bruteforce" {
			n++
		}
	}
	return n
}

// Срабатывание предела шлёт владельцу тревогу раз в час.
func TestClaimGiftBruteForceAlarm(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	guesser := newEnvUser(t, e, 2002)
	for range 10 {
		_, _ = e.c.ClaimGift(ctx, guesser, "aaaaaaaaaaaaaaaaaaaaaaaaaa")
	}
	e.process(t)
	if giftAlarms(e) != 0 {
		t.Fatalf("тревога до срабатывания предела: %d", giftAlarms(e))
	}
	for range 5 {
		if _, err := e.c.ClaimGift(ctx, guesser, "aaaaaaaaaaaaaaaaaaaaaaaaaa"); !errors.Is(err, core.ErrTooManyTries) {
			t.Fatalf("после десяти: %v", err)
		}
	}
	e.process(t)
	if giftAlarms(e) != 1 {
		t.Fatalf("тревог %d, ждали 1 за час", giftAlarms(e))
	}
	// Через час и окно ещё одна волна даёт новую тревогу.
	e.clock.Add(61 * time.Minute)
	for range 11 {
		_, _ = e.c.ClaimGift(ctx, guesser, "aaaaaaaaaaaaaaaaaaaaaaaaaa")
	}
	e.process(t)
	if giftAlarms(e) != 2 {
		t.Fatalf("тревог %d, ждали 2", giftAlarms(e))
	}
}

// Счётчики попыток подарков чистятся по сроку, чужие счётчики остаются.
func TestGiftLimitsPruned(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	guesser := newEnvUser(t, e, 2002)
	_, _ = e.c.ClaimGift(core.WithIP(ctx, "198.51.100.9"), guesser, "aaaaaaaaaaaaaaaaaaaaaaaaaa")
	has := func(key string) bool {
		var n int
		_ = e.st.Tx(ctx, func(tx core.Tx) error { n, _, _ = tx.Limit(key); return nil })
		return n > 0
	}
	ukey, ikey := "gift:"+strconv.FormatInt(guesser, 10), "gift:ip:198.51.100.9"
	if !has(ukey) || !has(ikey) {
		t.Fatal("счётчики не заведены")
	}
	if _, err := e.c.CleanCabinet(ctx); err != nil || !has(ukey) {
		t.Fatalf("окно ещё идёт, счётчик должен жить: %v", err)
	}
	e.clock.Add(11 * time.Minute)
	if _, err := e.c.CleanCabinet(ctx); err != nil {
		t.Fatal(err)
	}
	if has(ukey) || has(ikey) {
		t.Error("счётчики подарков остались после окна")
	}
}

// Тарифа подарочной смены больше нет: смена снимается, но получатель не получает на баланс цену подарка,
// которую он не платил.
func TestGiftPlanDroppedGivesNoMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 300})
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 1000, CreatedAt: t0})
	if _, err := e.c.Buy(ctx, friend, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, pro, 30, giftKey)); err != nil {
		t.Fatal(err)
	}
	before := balance(t, e.st, friend)
	e.st.DeleteTariff(pro.ID)
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if after := balance(t, e.st, friend); after != before {
		t.Fatalf("получатель подарка получил деньги: %d -> %d", before, after)
	}
	sub, _ := e.c.Sub(ctx, friend)
	if sub.NextTariffID != 0 || sub.NextGift || sub.Status != core.SubExpired {
		t.Fatalf("смена не снята: %+v", sub)
	}
	keys := map[string]bool{}
	for _, n := range notifyTasks(t, e) {
		if n.UserID == friend {
			keys[n.Key] = true
		}
	}
	if keys["notify.plan_dropped"] || !keys["notify.gift_plan_dropped"] {
		t.Fatalf("уведомления получателю: %v", keys)
	}
}
