package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// trialInPanel выдаёт пробный период и ждёт, пока абонент появится в панели.
func (e *env) trialInPanel(t *testing.T) core.Subscription {
	t.Helper()
	ctx := context.Background()
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || sub.PanelUUID == "" {
		t.Fatalf("пробный не в панели: %+v %v", sub, err)
	}
	return sub
}

// Тариф, купленный на месте пробного, начинается с чистого счётчика трафика, и пока пробный идёт, и после его конца.
// Следующее продление тарифа счётчик не трогает.
func TestTrialToPaidResetsTraffic(t *testing.T) {
	for _, ended := range []bool{false, true} {
		name := map[bool]string{false: "пробный идёт", true: "пробный кончился"}[ended]
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			sub := e.trialInPanel(t)
			if ended {
				e.clock.Add(3*gDay + time.Minute)
				if n, err := e.c.ExpireDue(ctx); err != nil || n != 1 {
					t.Fatalf("пробный не кончился: %d %v", n, err)
				}
				e.process(t)
			}
			tr := e.limitedTariff(t)
			e.topup(t, 10000)
			if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if n := e.panel.TrafficResets(sub.PanelUUID); n != 1 {
				t.Fatalf("счётчик трафика сбрасывался %d раз, ждали 1", n)
			}
			if pu, _ := e.panel.User("u1001"); !pu.Enabled || pu.TrafficBytes != 100<<30 {
				t.Fatalf("абонент в панели: %+v", pu)
			}
			if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if n := e.panel.TrafficResets(sub.PanelUUID); n != 1 {
				t.Fatalf("продление тарифа сбросило счётчик: сбросов %d", n)
			}
		})
	}
}

// Тариф после платного пробного включается с баланса с чистым счётчиком трафика.
func TestAfterTrialResetsTraffic(t *testing.T) {
	e := newTrialEnv(t, "paid")
	e.topup(t, trialPrice+price)
	if _, err := e.buyTrial(t, "trial-key-000000007"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	sub := e.sub(t)
	e.clock.Add(3*gDay + time.Minute)
	if n, err := e.c.ExpireDue(context.Background()); err != nil || n != 0 {
		t.Fatalf("подписка закончилась, хотя денег хватает: %d %v", n, err)
	}
	e.process(t)
	if s := e.sub(t); s.Trial || s.TariffID != e.plan.ID {
		t.Fatalf("тариф после пробного не включился: %+v", s)
	}
	if n := e.panel.TrafficResets(sub.PanelUUID); n != 1 {
		t.Fatalf("счётчик трафика сбрасывался %d раз, ждали 1", n)
	}
}

// Сброс после пробного не проходит: после пяти попыток подписка всё равно синхронизируется, админы получают тревогу.
func TestTrialResetGivesUp(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.trialInPanel(t)
	tr := e.limitedTariff(t)
	e.topup(t, 10000)
	e.panel.FailReset = true
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	for range 6 {
		e.process(t)
		e.clock.Add(31 * time.Minute)
	}
	e.process(t) // тревога ушла в очередь последним прогоном
	if pu, _ := e.panel.User("u1001"); pu.TrafficBytes != 100<<30 {
		t.Fatalf("подписка не синхронизирована: %+v", pu)
	}
	alerts := 0
	for _, a := range e.notes.ToAdmins {
		if a.Key == "admin.traffic_reset_failed" {
			alerts++
		}
	}
	if alerts != 1 {
		t.Fatalf("тревог %d, ждали одну", alerts)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 0 {
		t.Fatalf("в очереди осталось %d", n)
	}
}
