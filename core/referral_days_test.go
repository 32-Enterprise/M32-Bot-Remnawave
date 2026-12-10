package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Режим «дни» (ref.reward=days): за первую покупку приглашённого, оплатившего настоящими деньгами, подписка
// пригласившего длиннее на ref.days дней и приходит notify.ref_days с новой датой. Живая подписка продлевается
// от даты окончания, истёкшая от сегодня, без подписки дней нет. Вторая покупка друга и деньги админа дней
// не дают, денежного бонуса в этом режиме нет, даже если проценты заданы.
func TestReferralDays(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		name    string
		sub     bool // у пригласившего есть подписка на 30 дней
		expired bool // подписка пригласившего закончилась до покупки друга
		paid    bool // друг платит настоящими деньгами, иначе деньги от админа
		days    int  // на сколько дней длиннее подписка пригласившего
	}{
		{name: "друг оплатил", sub: true, paid: true, days: 7},
		{name: "истёкшая от сегодня", sub: true, expired: true, paid: true, days: 7},
		{name: "без подписки", paid: true},
		{name: "деньги админа", sub: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			for k, v := range map[string]string{"ref.reward": "days", "ref.days": "7", "ref.first_percent": "10"} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
			if c.sub {
				e.topup(t, 15000)
				if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
					t.Fatal(err)
				}
			}
			if c.expired {
				e.clock.Add(40 * day)
			}
			before, _ := e.c.Sub(ctx, e.user.ID)
			friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
			if c.paid {
				e.pay(t, friend.ID, 30000)
			} else if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend.ID, 30000, "подарок"); err != nil {
				t.Fatal(err)
			}
			bal := balance(t, e.st, e.user.ID)
			for range 2 {
				if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
					t.Fatal(err)
				}
			}
			if got := balance(t, e.st, e.user.ID) - bal; got != 0 {
				t.Errorf("денежный бонус %d в режиме дней", got)
			}
			sub, err := e.c.Sub(ctx, e.user.ID)
			if !c.sub {
				if !errors.Is(err, core.ErrNotFound) {
					t.Fatalf("без подписки у пригласившего появилась подписка: %+v (%v)", sub, err)
				}
			} else {
				base := before.ExpiresAt
				if c.expired {
					base = e.clock.Now()
				}
				if want := base.Add(time.Duration(c.days) * day); !sub.ExpiresAt.Equal(want) {
					t.Errorf("подписка до %v, ждали %v", sub.ExpiresAt, want)
				}
			}
			e.process(t)
			var notes []core.NotifyTask
			for _, n := range e.notes.ToUsers {
				if n.Key == "notify.ref_days" {
					notes = append(notes, n)
				}
			}
			if c.days == 0 {
				if len(notes) != 0 {
					t.Fatalf("уведомление о днях без дней: %+v", notes)
				}
				return
			}
			want := map[string]string{"days": "7", "until": sub.ExpiresAt.Format("02.01.2006")}
			if len(notes) != 1 || notes[0].UserID != e.user.ID || notes[0].Vars["days"] != want["days"] || notes[0].Vars["until"] != want["until"] {
				t.Fatalf("уведомления о днях %+v, ждали одно пригласившему с %v", notes, want)
			}
		})
	}
}

// Дни пригласившему уходят в панель очередью, как дни от админа.
func TestReferralDaysSyncPanel(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	refDaysMode(t, e, "7")
	e.bought(t)
	tr := e.tariff(t, "Год", core.Period{Days: 365, Price: 15000})
	friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	e.pay(t, friend.ID, 15000)
	e.st.DropTasks()
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 365); err != nil {
		t.Fatal(err)
	}
	if n := e.syncTasks(); n != 2 {
		t.Fatalf("задач синхронизации %d, ждали две: друга и пригласившего", n)
	}
}

// RefReward и RefDays отдают режим и сколько дней получит пригласивший за друга: по умолчанию деньги, и в режиме
// денег дней нет, даже если ref.days задан.
func TestRefDays(t *testing.T) {
	e := newEnv(t)
	if r, n := e.c.RefReward(), e.c.RefDays(); r != core.RefRewardMoney || n != 0 {
		t.Fatalf("по умолчанию режим %q и %d дней", r, n)
	}
	if err := e.cfg.Set("ref.days", "7"); err != nil {
		t.Fatal(err)
	}
	if n := e.c.RefDays(); n != 0 {
		t.Fatalf("в режиме денег ядро отдаёт %d дней", n)
	}
	refDaysMode(t, e, "7")
	if r, n := e.c.RefReward(), e.c.RefDays(); r != core.RefRewardDays || n != 7 {
		t.Fatalf("режим дней: %q и %d дней, ждали days и 7", r, n)
	}
}

// refDaysMode включает режим «дни» с days днями за друга.
func refDaysMode(t *testing.T, e *env, days string) {
	t.Helper()
	for k, v := range map[string]string{"ref.reward": "days", "ref.days": days} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
}
