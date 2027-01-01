package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (e *env) promo(t *testing.T, p core.Promo) core.Promo {
	t.Helper()
	p.Active = true
	out, err := e.c.SavePromo(context.Background(), core.AsActor(owner), p)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPromoMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "SUMMER", Kind: core.PromoMoney, Value: 10000, MaxUses: 1000})
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "  summer "); err != nil {
		t.Fatal(err)
	}
	hist, _ := e.c.History(ctx, e.user.ID, 1)
	if b := balance(t, e.st, e.user.ID); b != 10000 || hist[0].Reason != core.ReasonPromo || hist[0].Comment != "SUMMER" {
		t.Fatalf("баланс %d, история %+v", b, hist)
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "SUMMER"); !errors.Is(err, core.ErrPromoUsed) {
		t.Fatalf("повторная активация: ждали ErrPromoUsed, получили %v", err)
	}
	if b := balance(t, e.st, e.user.ID); b != 10000 {
		t.Fatalf("повтор изменил баланс: %d", b)
	}
}

func TestPromoDays(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	sub := e.bought(t)
	e.promo(t, core.Promo{Code: "WEEK07", Kind: core.PromoDays, Value: 7, MaxUses: 10})
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "week07"); err != nil {
		t.Fatal(err)
	}
	after, _ := e.c.Sub(ctx, e.user.ID)
	if !after.ExpiresAt.Equal(sub.ExpiresAt.Add(7 * 24 * time.Hour)) {
		t.Fatalf("ждали +7 дней: было %v, стало %v", sub.ExpiresAt, after.ExpiresAt)
	}
}

func TestPromoDaysWithoutSub(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.promo(t, core.Promo{Code: "NOTARIFF", Kind: core.PromoDays, Value: 7, MaxUses: 10})
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "NOTARIFF"); !errors.Is(err, core.ErrPromoNeedSub) {
		t.Fatalf("код без тарифа и без подписки: ждали ErrPromoNeedSub, получили %v", err)
	}
	e.promo(t, core.Promo{Code: "FREE07", Kind: core.PromoDays, Value: 7, MaxUses: 10, TariffID: tr.ID})
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "FREE07"); err != nil {
		t.Fatal(err)
	}
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || sub.TariffID != tr.ID || !sub.ExpiresAt.Equal(t0.Add(7*24*time.Hour)) || e.syncTasks() != 1 {
		t.Fatalf("подписка по коду не та: %+v (%v), задач %d", sub, err, e.syncTasks())
	}
}

func TestPromoLimits(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "ONE001", Kind: core.PromoMoney, Value: 100, MaxUses: 1})
	e.promo(t, core.Promo{Code: "OLD001", Kind: core.PromoMoney, Value: 100, MaxUses: 1000, ExpiresAt: t0.Add(-time.Second)})
	e.promo(t, core.Promo{Code: "NEWBIE", Kind: core.PromoMoney, Value: 100, MaxUses: 1000, NewOnly: true})

	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "ONE001"); err != nil {
		t.Fatal(err)
	}
	other, _ := e.c.Register(ctx, 2002, "petr", "ru")
	if _, err := e.c.ApplyPromo(ctx, other.ID, "ONE001"); !errors.Is(err, core.ErrPromoExhausted) {
		t.Fatalf("лимит исчерпан: ждали ErrPromoExhausted, получили %v", err)
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "OLD001"); !errors.Is(err, core.ErrPromoExpired) {
		t.Fatalf("код истёк: ждали ErrPromoExpired, получили %v", err)
	}
	e.bought(t)
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "NEWBIE"); !errors.Is(err, core.ErrPromoNewOnly) {
		t.Fatalf("старому абоненту код для новых: ждали ErrPromoNewOnly, получили %v", err)
	}
	if _, err := e.c.ApplyPromo(ctx, other.ID, "NEWBIE"); err != nil {
		t.Fatalf("новому абоненту код для новых: %v", err)
	}
}

func TestPromoBruteForce(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "REAL01", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	for i := range 10 {
		if _, err := e.c.ApplyPromo(ctx, e.user.ID, "GUESS1"+string(rune('A'+i))); !errors.Is(err, core.ErrPromoNotFound) {
			t.Fatalf("попытка %d: ждали ErrPromoNotFound, получили %v", i+1, err)
		}
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "REAL01"); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("после 10 неверных верный код должен отклоняться: %v", err)
	}
	e.clock.Add(10 * time.Minute)
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "REAL01"); err != nil {
		t.Fatalf("после окна верный код должен пройти: %v", err)
	}
}

// Текст не по виду кода (длинный, кириллица, пробелы) отвечает «такого нет» и не тратит попытку: перебором он не бывает.
func TestPromoMalformedNotCounted(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "REAL01", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	for _, code := range []string{strings.Repeat("A", 33), "промокод", "две части", "a.b.c.d", "", "AB"} {
		for range 6 {
			if _, err := e.c.ApplyPromo(ctx, e.user.ID, code); !errors.Is(err, core.ErrPromoNotFound) {
				t.Fatalf("%q: ждали ErrPromoNotFound, получили %v", code, err)
			}
		}
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "real01"); err != nil {
		t.Fatalf("попытки потрачены на текст не по виду кода: %v", err)
	}
}

func TestPromoValidation(t *testing.T) {
	e := newEnv(t)
	for _, p := range []core.Promo{
		{Code: "AB", Kind: core.PromoMoney, Value: 1, MaxUses: 1000},
		{Code: "SPACE CODE", Kind: core.PromoMoney, Value: 1, MaxUses: 1000},
		{Code: "ZERO00", Kind: core.PromoMoney, Value: 0, MaxUses: 1000},
		{Code: "KIND01", Kind: "gift01", Value: 1},
		{Code: "MONEYTARIFF", Kind: core.PromoMoney, Value: 1, MaxUses: 1000, TariffID: 1},
	} {
		if _, err := e.c.SavePromo(context.Background(), core.AsActor(owner), p); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%q: ждали ErrInvalid, получили %v", p.Code, err)
		}
	}
}

func TestPromoParallelGuessesCounted(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var checked atomic.Int32
	for i := range 40 {
		wg.Go(func() {
			if _, err := e.c.ApplyPromo(ctx, e.user.ID, fmt.Sprintf("GUESS%02d", i)); !errors.Is(err, core.ErrTooManyTries) {
				checked.Add(1)
			}
		})
	}
	wg.Wait()
	if n := checked.Load(); n > 10 {
		t.Fatalf("пачка параллельных кодов проверена %d раз, предел 10", n)
	}
}

func TestPromoSuccessNotCounted(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for i := range 12 {
		e.promo(t, core.Promo{Code: fmt.Sprintf("GOOD%02d", i), Kind: core.PromoMoney, Value: 1, MaxUses: 1000})
		if _, err := e.c.ApplyPromo(ctx, e.user.ID, fmt.Sprintf("good%02d", i)); err != nil {
			t.Fatalf("верный код %d отклонён: %v", i, err)
		}
	}
}

func TestPromoBruteForceFromManyAccounts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "SECRET99", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	blocked := false
	for i := range 40 {
		u, err := e.c.Register(ctx, int64(5000+i), "bot", "ru")
		if err != nil {
			t.Fatal(err)
		}
		for j := range 10 {
			if _, err := e.c.ApplyPromo(ctx, u.ID, fmt.Sprintf("TRY%03d%02d", i, j)); errors.Is(err, core.ErrTooManyTries) {
				blocked = true
			}
		}
	}
	if !blocked {
		t.Fatal("перебор с 40 аккаунтов не упёрся в общий предел")
	}
	fresh, _ := e.c.Register(ctx, 9999, "real", "ru")
	if _, err := e.c.ApplyPromo(ctx, fresh.ID, "SECRET99"); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("во время перебора код должен быть закрыт для всех: %v", err)
	}
	e.process(t)
	n := 0
	for _, a := range e.notes.ToAdmins {
		if a.Key == "admin.promo_bruteforce" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("тревог о переборе %d, ждали 1", n)
	}
}

// Закончившийся, истёкший, выключенный или уже использованный код не подбор: попытку он не тратит ни у абонента, ни у всех.
func TestPromoSpentCodeNotCountedAsGuess(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.promo(t, core.Promo{Code: "HOT100", Kind: core.PromoMoney, Value: 100, MaxUses: 1})
	e.promo(t, core.Promo{Code: "OLD001", Kind: core.PromoMoney, Value: 100, MaxUses: 1000, ExpiresAt: t0.Add(-time.Second)})
	e.promo(t, core.Promo{Code: "NEEDSUB", Kind: core.PromoDays, Value: 7, MaxUses: 10})
	off := e.promo(t, core.Promo{Code: "OFF001", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	if _, err := e.c.SetPromoActive(ctx, core.AsActor(owner), off.ID, false); err != nil {
		t.Fatal(err)
	}
	e.promo(t, core.Promo{Code: "GOOD01", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	e.promo(t, core.Promo{Code: "USED01", Kind: core.PromoMoney, Value: 100, MaxUses: 1000})
	for _, code := range []string{"HOT100", "USED01"} {
		if _, err := e.c.ApplyPromo(ctx, e.user.ID, code); err != nil {
			t.Fatal(err)
		}
	}
	for range 11 {
		for code, want := range map[string]error{"USED01": core.ErrPromoUsed, "HOT100": core.ErrPromoExhausted, "OLD001": core.ErrPromoExpired, "NEEDSUB": core.ErrPromoNeedSub, "OFF001": core.ErrPromoNotFound} {
			if _, err := e.c.ApplyPromo(ctx, e.user.ID, code); !errors.Is(err, want) {
				t.Fatalf("%s: ждали %v, получили %v", code, want, err)
			}
		}
	}
	for i := range 300 {
		u, err := e.c.Register(ctx, int64(7000+i), "fan", "ru")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.ApplyPromo(ctx, u.ID, "HOT100"); !errors.Is(err, core.ErrPromoExhausted) {
			t.Fatalf("абонент %d: ждали ErrPromoExhausted, получили %v", i, err)
		}
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "GOOD01"); err != nil {
		t.Fatalf("действующий код после чужих закончившихся: %v", err)
	}
	e.process(t)
	for _, a := range e.notes.ToAdmins {
		if a.Key == "admin.promo_bruteforce" {
			t.Fatal("закончившийся код поднял тревогу о подборе")
		}
	}
}

// Код на дни без предела активаций не сохраняется и не включается молча с одной активацией: отказ говорит, чего не хватает.
func TestDaysPromoZeroUsesNotSilentlyOne(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for uses, text := range map[int]string{0: "нужен лимит активаций", 101: "не больше 100"} {
		p, err := e.c.SavePromo(ctx, core.AsActor(owner), core.Promo{Code: "WEEK07", Kind: core.PromoDays, Value: 7, MaxUses: uses, Active: true})
		if !errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), text) {
			t.Errorf("лимит %d: ждали отказ с «%s», получили %+v, %v", uses, text, p, err)
		}
	}
	// Так код на дни без предела приходит при переносе из другого бота: выключенным.
	var id int64
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		var err error
		id, err = tx.SavePromo(core.Promo{Code: "MOVED7", Kind: core.PromoDays, Value: 7, Uses: 3, CreatedAt: t0})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SetPromoActive(ctx, core.AsActor(owner), id, true); !errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), "нужен лимит активаций") {
		t.Fatalf("включение кода без предела: ждали отказ с пояснением, получили %v", err)
	}
	page, err := e.c.Promos(ctx, core.AsActor(owner), 0)
	if err != nil || len(page.Items) != 1 || page.Items[0].Active || page.Items[0].MaxUses != 0 {
		t.Fatalf("код без предела изменился: %+v, %v", page.Items, err)
	}
}
