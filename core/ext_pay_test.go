package core_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// siteEnv это абонент 1001 с деньгами на балансе и включённая связь с сайтом.
func siteEnv(t *testing.T, balance int64) (*env, int64) {
	t.Helper()
	e, _ := extEnv(t)
	id := newEnvUser(t, e, 1001)
	if balance > 0 {
		if _, err := e.c.AdminAdjust(context.Background(), core.AsActor(1), id, balance, "тест"); err != nil {
			t.Fatal(err)
		}
	}
	return e, id
}

func charge(tg, amount int64, ref string) core.ExtCharge {
	return core.ExtCharge{TgID: tg, Amount: amount, Ref: ref, Title: "Сайт: продление WireGuard, 90 дн."}
}

func (e *env) wantBalance(t *testing.T, tg, want int64) {
	t.Helper()
	if got, err := e.c.ExtBalance(context.Background(), tg); err != nil || got != want {
		t.Fatalf("баланс %d: %d %v, ждали %d", tg, got, err, want)
	}
}

// Покупка на сайте списывает один раз, сколько бы сайт ни повторял, и видна в истории с назначением.
func TestExtPay(t *testing.T) {
	ctx := context.Background()
	e, id := siteEnv(t, 50_000)
	for range 3 {
		if left, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); err != nil || left != 20_400 {
			t.Fatalf("списание: %d %v", left, err)
		}
	}
	e.wantBalance(t, 1001, 20_400)
	l, err := e.st.Ledger(ctx, id, 10)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range l {
		if x.RefType != core.RefSite {
			continue
		}
		n++
		if x.Amount != -29_600 || x.Reason != core.ReasonBuy || !strings.Contains(x.Comment, "WireGuard") {
			t.Fatalf("строка истории: %+v", x)
		}
	}
	if n != 1 {
		t.Fatalf("строк списания: %d", n)
	}
}

// Денег мало: ничего не списано и ref не потрачен, после пополнения тот же платёж проходит.
func TestExtPayShort(t *testing.T) {
	ctx := context.Background()
	e, id := siteEnv(t, 22_100)
	if _, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); !errors.Is(err, core.ErrNotEnoughMoney) {
		t.Fatalf("недостача: %v", err)
	}
	e.wantBalance(t, 1001, 22_100)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(1), id, 7_500, "тест"); err != nil {
		t.Fatal(err)
	}
	if left, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); err != nil || left != 0 {
		t.Fatalf("после пополнения: %d %v", left, err)
	}
}

// Один ref это один платёж: чужой абонент и другая сумма не проходят ни в списании, ни в отмене.
func TestExtPayRefIsOnePayment(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	other := newEnvUser(t, e, 2002)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(1), other, 50_000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExtPay(ctx, charge(1001, 10_000, "p1")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []core.ExtCharge{charge(2002, 10_000, "p1"), charge(1001, 9_900, "p1")} {
		if _, err := e.c.ExtPay(ctx, p); !errors.Is(err, core.ErrExtRef) {
			t.Fatalf("списание %+v: %v", p, err)
		}
		if _, err := e.c.ExtPayVoid(ctx, p); !errors.Is(err, core.ErrExtRef) {
			t.Fatalf("отмена %+v: %v", p, err)
		}
	}
	e.wantBalance(t, 1001, 40_000)
	e.wantBalance(t, 2002, 50_000)
}

// Отмена возвращает деньги один раз, и списать по этому ref больше нельзя.
func TestExtPayVoid(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	if _, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if left, err := e.c.ExtPayVoid(ctx, charge(1001, 29_600, "p1")); err != nil || left != 50_000 {
			t.Fatalf("отмена: %d %v", left, err)
		}
	}
	if _, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); !errors.Is(err, core.ErrExtVoid) {
		t.Fatalf("списание после отмены: %v", err)
	}
	e.wantBalance(t, 1001, 50_000)
}

// Сайт не дождался ответа и отменил раньше, чем списание дошло: деньги не появились и не пропали.
func TestExtPayVoidBeforePay(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	if left, err := e.c.ExtPayVoid(ctx, charge(1001, 29_600, "p1")); err != nil || left != 50_000 {
		t.Fatalf("отмена: %d %v", left, err)
	}
	if _, err := e.c.ExtPay(ctx, charge(1001, 29_600, "p1")); !errors.Is(err, core.ErrExtVoid) {
		t.Fatalf("опоздавшее списание: %v", err)
	}
	e.wantBalance(t, 1001, 50_000)
}

// Отметки о ref вечные: ночная чистка ключей не открывает второе списание и второй возврат.
func TestExtPaySurvivesClean(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	if _, err := e.c.ExtPay(ctx, charge(1001, 10_000, "p1")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExtPay(ctx, charge(1001, 5_000, "p2")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExtPayVoid(ctx, charge(1001, 5_000, "p2")); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(40 * 24 * time.Hour)
	if _, err := e.c.CleanCabinet(ctx); err != nil {
		t.Fatal(err)
	}
	if left, err := e.c.ExtPay(ctx, charge(1001, 10_000, "p1")); err != nil || left != 40_000 {
		t.Fatalf("повтор через месяц: %d %v", left, err)
	}
	if left, err := e.c.ExtPayVoid(ctx, charge(1001, 5_000, "p2")); err != nil || left != 40_000 {
		t.Fatalf("отмена через месяц: %d %v", left, err)
	}
}

// Забаненный за покупки на сайте не платит, но начатое ему возвращается.
func TestExtPayBanned(t *testing.T) {
	ctx := context.Background()
	e, id := siteEnv(t, 50_000)
	if _, err := e.c.ExtPay(ctx, charge(1001, 10_000, "p1")); err != nil {
		t.Fatal(err)
	}
	if err := e.c.Ban(ctx, core.AsActor(1), id, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExtPay(ctx, charge(1001, 10_000, "p2")); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненный: %v", err)
	}
	if left, err := e.c.ExtPayVoid(ctx, charge(1001, 10_000, "p1")); err != nil || left != 50_000 {
		t.Fatalf("возврат забаненному: %d %v", left, err)
	}
}

// Десять одинаковых запросов разом списывают один раз; списание и отмена разом не теряют и не рисуют деньги.
func TestExtPayRace(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { _, _ = e.c.ExtPay(ctx, charge(1001, 10_000, "p1")) })
	}
	wg.Wait()
	e.wantBalance(t, 1001, 40_000)
	for range 5 {
		wg.Go(func() { _, _ = e.c.ExtPay(ctx, charge(1001, 10_000, "p2")) })
		wg.Go(func() { _, _ = e.c.ExtPayVoid(ctx, charge(1001, 10_000, "p2")) })
	}
	wg.Wait()
	e.wantBalance(t, 1001, 40_000)
}

func TestExtPayRejects(t *testing.T) {
	ctx := context.Background()
	e, _ := siteEnv(t, 50_000)
	if _, err := e.c.ExtBalance(ctx, 0); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("баланс без номера: %v", err)
	}
	if _, err := e.c.ExtBalance(ctx, 9999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("баланс незнакомого: %v", err)
	}
	long := charge(1001, 100, "p1")
	long.Title = strings.Repeat("я", 121)
	bad := charge(1001, 100, "p1")
	bad.Title = "\xff"
	cases := []struct {
		p    core.ExtCharge
		want error
	}{
		{charge(9999, 100, "p1"), core.ErrNotFound},
		{charge(0, 100, "p1"), core.ErrInvalid}, {charge(1001, 0, "p1"), core.ErrInvalid},
		{charge(1001, -100, "p1"), core.ErrInvalid}, {charge(1001, 100_000_001, "p1"), core.ErrInvalid},
		{charge(1001, 100, ""), core.ErrInvalid}, {charge(1001, 100, strings.Repeat("x", 65)), core.ErrInvalid},
		{charge(1001, 100, "p\xff"), core.ErrInvalid}, {long, core.ErrInvalid}, {bad, core.ErrInvalid},
	}
	for _, c := range cases {
		if _, err := e.c.ExtPay(ctx, c.p); !errors.Is(err, c.want) {
			t.Fatalf("списание %+v: %v", c.p, err)
		}
		if _, err := e.c.ExtPayVoid(ctx, c.p); !errors.Is(err, c.want) {
			t.Fatalf("отмена %+v: %v", c.p, err)
		}
	}
	e.wantBalance(t, 1001, 50_000)
}
