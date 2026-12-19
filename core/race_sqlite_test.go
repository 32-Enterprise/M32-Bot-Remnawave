package core_test

import (
	"errors"
	"math/rand/v2"
	"os"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// racers это сколько запросов одновременно делают одно и то же действие.
const racers = 20

// raceWorld это сценарий денег на SQLite для гонок. Тестовое хранилище выполняет транзакции по одной,
// гонка на нём ничего не проверит, поэтому без WORKER_CORE_STORE=sqlite тест пропускается.
func raceWorld(t *testing.T, users int) *world {
	t.Helper()
	if os.Getenv("WORKER_CORE_STORE") != "sqlite" {
		t.Skip("гонки проверяются на SQLite: WORKER_CORE_STORE=sqlite")
	}
	w := newWorld(t, randPick{rand.New(rand.NewPCG(1, 2))})
	for len(w.users) < users {
		if err := w.register(); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// race запускает fn в racers горутинах разом и отдаёт ошибки по номеру горутины.
func race(fn func(i int) error) []error {
	errs := make([]error, racers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range racers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = fn(i)
		}()
	}
	close(start)
	wg.Wait()
	return errs
}

// raceResult проверяет итог гонки: ровно одно действие прошло, остальные получили отказ с кодом
// (или «уже сделано»), инварианты денег сходятся.
func raceResult(t *testing.T, w *world, done []bool, errs []error) {
	t.Helper()
	n := 0
	seen := map[string]int{}
	for i, err := range errs {
		if err != nil {
			seen[err.Error()]++
		}
		var ce *core.Error
		if err != nil && !errors.As(err, &ce) {
			t.Errorf("горутина %d: ошибка без кода: %v", i, err)
		}
		if done[i] {
			n++
		}
	}
	t.Logf("прошло %d, отказы %v", n, seen)
	if n != 1 {
		t.Errorf("действие прошло %d раз из %d, ждали ровно один", n, racers)
	}
	if err := w.check(); err != nil {
		t.Fatal(err)
	}
}

func (w *world) topupOnce(t *testing.T, uid, amount int64) {
	t.Helper()
	if _, _, err := w.c.AdminAdjustOnce(w.ctx, core.AsActor(owner), uid, amount, "гонка", "race-topup-000000001"); err != nil {
		t.Fatal(err)
	}
	w.adjusts[uid]++
}

func (w *world) balanceOf(t *testing.T, uid int64) int64 {
	t.Helper()
	u, err := w.st.User(w.ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	return u.Balance
}

func TestRaceCreditSamePayment(t *testing.T) {
	w := raceWorld(t, 1)
	uid := w.users[0].ID
	p, _, err := w.c.CreatePayment(w.ctx, uid, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	w.pays = append(w.pays, p)
	errs := race(func(int) error {
		return w.c.Credit(w.ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid})
	})
	// Повтор вебхука отвечает кассе «принято» без ошибки, поэтому прошедшее зачисление видно по истории денег.
	done := make([]bool, racers)
	topups := 0
	for _, e := range w.st.AllLedger() {
		if e.RefType == "payment" && e.RefID == p.ID {
			topups++
		}
	}
	for i := range min(topups, racers) {
		done[i] = true
	}
	raceResult(t, w, done, errs)
	for i, err := range errs {
		if err != nil {
			t.Errorf("горутина %d: повтор вебхука вернул ошибку: %v", i, err)
		}
	}
}

func TestRaceBuySameKey(t *testing.T) {
	w := raceWorld(t, 1)
	uid, tr := w.users[0].ID, w.tariffs[0]
	w.topupOnce(t, uid, 50000)
	done := make([]bool, racers)
	errs := race(func(i int) error {
		out, err := w.c.BuyOrRemember(w.ctx, uid, tr.ID, 30, tr.Periods[0].Price, "race-buy-0000000001")
		done[i] = err == nil && !out.Replayed && out.Short == nil
		return err
	})
	raceResult(t, w, done, errs)
	if b := w.balanceOf(t, uid); b != 50000-tr.Periods[0].Price {
		t.Errorf("баланс %d после одной покупки", b)
	}
}

func TestRacePromoLimitOne(t *testing.T) {
	w := raceWorld(t, racers)
	if _, err := w.c.SavePromo(w.ctx, core.AsActor(owner), core.Promo{Code: "ONLY-ONE", Kind: core.PromoMoney, Value: 7000, MaxUses: 1, Active: true}); err != nil {
		t.Fatal(err)
	}
	done := make([]bool, racers)
	errs := race(func(i int) error {
		_, err := w.c.ApplyPromo(w.ctx, w.users[i].ID, "ONLY-ONE")
		done[i] = err == nil
		return err
	})
	raceResult(t, w, done, errs)
}

func TestRaceClaimOneGift(t *testing.T) {
	w := raceWorld(t, racers+1)
	buyer, tr := w.users[racers].ID, w.tariffs[0]
	w.topupOnce(t, buyer, 50000)
	out, err := w.c.BuyGift(w.ctx, buyer, tr.ID, 30, periodPrice(tr, 30), "race-gift-000000001")
	if err != nil || out.Code == "" {
		t.Fatalf("подарок: %+v %v", out, err)
	}
	done := make([]bool, racers)
	errs := race(func(i int) error {
		_, err := w.c.ClaimGift(w.ctx, w.users[i].ID, out.Code)
		done[i] = err == nil
		return err
	})
	raceResult(t, w, done, errs)
}

func TestRaceAdminAdjustSameKey(t *testing.T) {
	w := raceWorld(t, 1)
	uid := w.users[0].ID
	done := make([]bool, racers)
	errs := race(func(i int) error {
		_, replayed, err := w.c.AdminAdjustOnce(w.ctx, core.AsActor(owner), uid, 12000, "гонка", "race-adjust-0000001")
		done[i] = err == nil && !replayed
		return err
	})
	w.adjusts[uid] = 1
	raceResult(t, w, done, errs)
	if b := w.balanceOf(t, uid); b != 12000 {
		t.Errorf("баланс %d после одного начисления", b)
	}
}
