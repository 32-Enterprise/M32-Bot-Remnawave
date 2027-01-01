package core_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// fakeStarSubs запоминает отмены автоплатежа звёздами в Telegram.
type fakeStarSubs struct {
	mu       sync.Mutex
	canceled []string // «tg:номер списания»
}

func (f *fakeStarSubs) CancelStarSub(_ context.Context, userTg int64, chargeID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.canceled = append(f.canceled, strconv.FormatInt(userTg, 10)+":"+chargeID)
	return nil
}

// newStarSubsEnv это касса Stars с отменой автоплатежа звёздами и абонент, оформивший его на «Месяц» (первое списание sub-1,
// второе sub-2: отменяется подписка по номеру первого).
func newStarSubsEnv(t *testing.T) (*starsEnv, *fakeStarSubs) {
	t.Helper()
	e := newStarsEnv(t)
	f := &fakeStarSubs{}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.gw}, StarSubs: f})
	ctx := context.Background()
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "sub-1", 100, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(30 * 24 * time.Hour)
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "sub-2", 100, false); err != nil {
		t.Fatal(err)
	}
	return e, f
}

func (f *fakeStarSubs) list() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.canceled...)
}

func TestStarSubCanceled(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		do   func(t *testing.T, e *starsEnv)
	}{
		{"бан", func(t *testing.T, e *starsEnv) {
			if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, ""); err != nil {
				t.Fatal(err)
			}
		}},
		{"абонент отключил автоплатёж", func(t *testing.T, e *starsEnv) {
			if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
				t.Fatal(err)
			}
			if err := e.c.DisableRecurring(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
				t.Fatalf("второе отключение: %v", err)
			}
		}},
		{"админ отключил автоплатёж", func(t *testing.T, e *starsEnv) {
			if err := e.c.AdminDisableRecurring(ctx, core.AsActor(owner), e.user.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"абонент перешёл на другой тариф", func(t *testing.T, e *starsEnv) {
			year := e.env.tariff(t, "Год", core.Period{Days: 365, Price: 100000})
			e.topup(t, 100000)
			if _, err := e.c.Buy(ctx, e.user.ID, year.ID, 365); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(30*24*time.Hour + time.Minute)
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "sub-3", 100, false); !errors.Is(err, core.ErrOtherTariff) {
				t.Fatalf("списание за старый тариф: %v", err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, f := newStarSubsEnv(t)
			tc.do(t, e)
			for range 2 {
				if _, err := e.c.ProcessDue(ctx); err != nil {
					t.Fatal(err)
				}
			}
			want := strconv.FormatInt(e.user.TgID, 10) + ":sub-1"
			if got := f.list(); len(got) != 1 || got[0] != want {
				t.Fatalf("отмена в Telegram: %v, ждали [%s]", got, want)
			}
			// Отменённую второй раз не отменяем.
			_ = e.c.Ban(ctx, core.AsActor(owner), e.user.ID, "")
			if _, err := e.c.ProcessDue(ctx); err != nil {
				t.Fatal(err)
			}
			if got := f.list(); len(got) != 1 {
				t.Fatalf("отмена ушла повторно: %v", got)
			}
		})
	}
}

// Без автоплатежа звёздами и согласия отключать нечего, Telegram не зовётся.
func TestNoStarSubNothingToCancel(t *testing.T) {
	e := newStarsEnv(t)
	f := &fakeStarSubs{}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.gw}, StarSubs: f})
	ctx := context.Background()
	if err := e.c.DisableRecurring(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("отключение без автоплатежа: %v", err)
	}
	if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.list(); len(got) != 0 {
		t.Fatalf("отмена без автоплатежа звёздами: %v", got)
	}
}

func TestLiveStarSubsAfterDisable(t *testing.T) {
	ctx := context.Background()
	e, _ := newStarSubsEnv(t)
	subs, err := e.c.LiveStarSubs(ctx, e.user.ID)
	if err != nil || len(subs) != 1 || subs[0].TariffID != e.tariff.ID || subs[0].ChargeID != "sub-1" {
		t.Fatalf("идущие автоплатежи звёздами: %+v %v", subs, err)
	}
	if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if subs, err := e.c.LiveStarSubs(ctx, e.user.ID); err != nil || len(subs) != 0 {
		t.Fatalf("после отключения: %+v %v", subs, err)
	}
}

// Первое списание второго автоплатежа звёздами на тот же тариф, пока идёт первый (по старому счёту): номер первого
// остаётся, и отключение или бан отменяют в Telegram обе подписки. Вторая отменяется сразу, её деньги остаются
// на балансе и срок не продлевают, абонент получает одно сообщение.
func TestSecondStarSubSameTariff(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		stop func(t *testing.T, e *starsEnv)
	}{
		{"отключение", func(t *testing.T, e *starsEnv) {
			if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"бан", func(t *testing.T, e *starsEnv) {
			if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, ""); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, f := newStarSubsEnv(t)
			before, err := e.c.Sub(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			money := balance(t, e.st, e.user.ID)
			for range 2 { // повтор того же списания ничего не добавляет
				if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "second-1", 100, true); err != nil {
					t.Fatal(err)
				}
			}
			tc.stop(t, e)
			for range 2 {
				e.process(t)
			}
			tg := strconv.FormatInt(e.user.TgID, 10)
			got := f.list()
			slices.Sort(got)
			if want := []string{tg + ":second-1", tg + ":sub-1"}; !slices.Equal(got, want) {
				t.Fatalf("отмена в Telegram: %v, ждали %v", got, want)
			}
			after, err := e.c.Sub(ctx, e.user.ID)
			if err != nil || !after.ExpiresAt.Equal(before.ExpiresAt) {
				t.Fatalf("вторая подписка продлила срок: %v → %v (%v)", before.ExpiresAt, after.ExpiresAt, err)
			}
			if b := balance(t, e.st, e.user.ID); b != money+15000 {
				t.Fatalf("деньги второй подписки: баланс %d, ждали %d", b, money+15000)
			}
			if n := notified(e.env, "notify.stars_sub_twice"); n != 1 {
				t.Fatalf("сообщений о второй подписке %d, ждали 1", n)
			}
		})
	}
}

// Пока идёт автоплатёж звёздами на тариф, второй на этот тариф не оформляется. Отключённый не мешает оформить заново.
func TestCheckStarsSubLive(t *testing.T) {
	ctx := context.Background()
	e, _ := newStarSubsEnv(t)
	if err := e.c.CheckStarsSub(ctx, e.user.ID, e.tariff.ID); !errors.Is(err, core.ErrStarsSubOn) {
		t.Fatalf("второй автоплатёж на тот же тариф: %v", err)
	}
	if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.c.CheckStarsSub(ctx, e.user.ID, e.tariff.ID); err != nil {
		t.Fatalf("после отключения: %v", err)
	}
}

// Скрытый тариф не продаётся и автоплатежом звёздами: автоплатёж на него оформляет только тот, у кого этот тариф уже
// есть, как и продление с баланса. Списание на скрытый тариф, которое срок не продлило, отменяет подписку в Telegram,
// как при смене тарифа: следующих списаний без услуги нет, деньги остаются на балансе.
func TestStarSubHiddenTariff(t *testing.T) {
	ctx := context.Background()
	e := newStarsEnv(t)
	f := &fakeStarSubs{}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.gw}, StarSubs: f})
	owns := newEnvUser(t, e.env, 2002) // купил тариф до того, как его скрыли
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), owns, 15000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, owns, e.tariff.ID, 30); err != nil {
		t.Fatal(err)
	}
	hidden := e.tariff
	hidden.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "h-1", 100, true); !errors.Is(err, core.ErrTariffHidden) {
		t.Fatalf("списание на скрытый тариф: %v", err)
	}
	for range 2 {
		e.process(t)
	}
	if got, want := f.list(), strconv.FormatInt(e.user.TgID, 10)+":h-1"; len(got) != 1 || got[0] != want {
		t.Fatalf("отмена в Telegram: %v, ждали [%s]", got, want)
	}
	if subs, err := e.c.LiveStarSubs(ctx, e.user.ID); err != nil || len(subs) != 0 {
		t.Fatalf("автоплатёж звёздами на скрытый тариф остался: %+v %v", subs, err)
	}
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("деньги списания: баланс %d, ждали 15000", b)
	}
	if err := e.c.CheckStarsSub(ctx, e.user.ID, e.tariff.ID); !errors.Is(err, core.ErrTariffHidden) {
		t.Fatalf("автоплатёж на скрытый тариф без подписки: %v", err)
	}
	if err := e.c.CheckStarsSub(ctx, owns, e.tariff.ID); err != nil {
		t.Fatalf("автоплатёж на свой скрытый тариф: %v", err)
	}
}
