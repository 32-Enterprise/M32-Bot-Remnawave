package core_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// remindsSent отдаёт напоминания из очереди коротко: вид без «notify.» и число из подстановки, «remind:3», «trial_ending:3».
func remindsSent(t *testing.T, e *env) []string {
	t.Helper()
	var out []string
	for _, n := range notifyTasks(t, e) {
		key := n.Key[len("notify."):]
		out = append(out, key+":"+n.Vars["days"]+n.Vars["hours"])
	}
	return out
}

// Напоминания по сроку подписки. Порог «через N дней» не шлётся, если пробный сам не длиннее N дней; платной
// и перенесённой подписке пороги не режутся: срок последней покупки не её настоящая длина. Пробному одно напоминание
// за remind.trial_hours часов до конца (здесь 3), если порог меньше срока пробного; в этом окне дневные пороги
// ему не шлются.
func TestRemindByPeriod(t *testing.T) {
	cases := []struct {
		name string
		cfg  map[string]string
		sub  core.Subscription // срок и признаки, остальное ставит тест
		life time.Duration     // от выдачи до конца
		runs []time.Duration   // за сколько до конца гонять напоминания, по порядку
		want []string
	}{
		{name: "пробный на 1 день", sub: core.Subscription{Trial: true, PeriodDays: 1}, life: day,
			runs: []time.Duration{day, 23 * time.Hour, 3*time.Hour + time.Minute, 3 * time.Hour, time.Hour},
			want: []string{"trial_ending:3"}},
		{name: "пробный на 3 дня", sub: core.Subscription{Trial: true, PeriodDays: 3}, life: 3 * day,
			runs: []time.Duration{3 * day, 2 * day, day, 3 * time.Hour, time.Hour},
			want: []string{"remind:1", "trial_ending:3"}},
		{name: "месячная", sub: core.Subscription{PeriodDays: 30, Price: 100}, life: 30 * day,
			runs: []time.Duration{4 * day, 3 * day, day, 3 * time.Hour},
			want: []string{"remind:3", "remind:1"}},
		{name: "перенесённая без срока", sub: core.Subscription{Imported: true}, life: 3 * day,
			runs: []time.Duration{3 * day, day},
			want: []string{"remind:3", "remind:1"}},
		{name: "порог не меньше срока пробного пропущен", cfg: map[string]string{"remind.days": "7,3,1"},
			sub: core.Subscription{Trial: true, PeriodDays: 7}, life: 7 * day,
			runs: []time.Duration{7 * day, 4 * day, 3 * day, day},
			want: []string{"remind:3", "remind:1"}},
		{name: "платной пороги не режутся сроком покупки", cfg: map[string]string{"remind.days": "7,3,1"},
			sub: core.Subscription{PeriodDays: 7, Price: 100}, life: 7 * day,
			runs: []time.Duration{7 * day, 4 * day, 3 * day, day},
			want: []string{"remind:7", "remind:3", "remind:1"}},
		{name: "докупка 3 дней к месячной не убирает порог 3", sub: core.Subscription{PeriodDays: 3, Price: 100}, life: 23 * day,
			runs: []time.Duration{4 * day, 3 * day, day},
			want: []string{"remind:3", "remind:1"}},
		{name: "пробный с добавленными днями длиннее порогов", sub: core.Subscription{Trial: true, PeriodDays: 1}, life: 8 * day,
			runs: []time.Duration{3 * day, day, 3 * time.Hour},
			want: []string{"remind:3", "remind:1", "trial_ending:3"}},
		{name: "порог часов не меньше срока пробного", cfg: map[string]string{"remind.trial_hours": "24"},
			sub: core.Subscription{Trial: true, PeriodDays: 1}, life: day,
			runs: []time.Duration{day, 23 * time.Hour, 3 * time.Hour, time.Hour}},
		{name: "порог часов больше срока, дневной остаётся", cfg: map[string]string{"remind.trial_hours": "72"},
			sub: core.Subscription{Trial: true, PeriodDays: 3}, life: 3 * day,
			runs: []time.Duration{3 * day, 2 * day, day, time.Hour},
			want: []string{"remind:1"}},
		{name: "0 выключает напоминание пробного", cfg: map[string]string{"remind.trial_hours": "0"},
			sub: core.Subscription{Trial: true, PeriodDays: 1}, life: day,
			runs: []time.Duration{3 * time.Hour, time.Hour}},
		{name: "пустой remind.days", cfg: map[string]string{"remind.days": ""},
			sub: core.Subscription{Trial: true, PeriodDays: 3}, life: 3 * day,
			runs: []time.Duration{day, 3 * time.Hour, time.Hour},
			want: []string{"trial_ending:3"}},
		{name: "часов осталось меньше настройки", sub: core.Subscription{Trial: true, PeriodDays: 1}, life: day,
			runs: []time.Duration{90 * time.Minute, 10 * time.Minute},
			want: []string{"trial_ending:2"}},
		{name: "платной на день порог 1 остаётся", sub: core.Subscription{PeriodDays: 1, Price: 100}, life: day,
			runs: []time.Duration{day, 3 * time.Hour, time.Hour},
			want: []string{"remind:1"}},
		{name: "платный пробный с тарифом после", sub: core.Subscription{Trial: true, PeriodDays: 3, AfterTariffID: 7}, life: 3 * day,
			runs: []time.Duration{day, 3 * time.Hour},
			want: []string{"remind:1"}},
		{name: "окно пробного шире дневных порогов", cfg: map[string]string{"remind.trial_hours": "72"},
			sub: core.Subscription{Trial: true, PeriodDays: 7}, life: 7 * day,
			runs: []time.Duration{4 * day, 3 * day, day, time.Hour},
			want: []string{"trial_ending:72"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			if err := e.cfg.Set("remind.trial_hours", "3"); err != nil {
				t.Fatal(err)
			}
			for k, v := range tc.cfg {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			s := tc.sub
			s.UserID, s.Status, s.ExpiresAt, s.CreatedAt, s.UpdatedAt = e.user.ID, core.SubActive, t0.Add(tc.life), t0, t0
			if err := e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SaveSub(s); return err }); err != nil {
				t.Fatal(err)
			}
			for _, left := range tc.runs {
				e.clock.Add(s.ExpiresAt.Add(-left).Sub(e.clock.Now()))
				if _, err := e.c.RemindDue(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if got := remindsSent(t, e); !slices.Equal(got, tc.want) {
				t.Fatalf("напоминания %v, ждали %v", got, tc.want)
			}
		})
	}
}

// Пробный на 1 день только что включён: «через 1 день» не приходит, за 3 часа до конца (remind.trial_hours 3)
// приходит напоминание о конце пробного, а после конца сообщение о конце пробного своим текстом.
func TestTrialOneDayReminders(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for k, v := range map[string]string{"trial.days": "1", "remind.trial_hours": "3"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	sub, err := e.c.Trial(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	if n, err := e.c.RemindDue(ctx); err != nil || n != 0 {
		t.Fatalf("сразу после включения напоминаний %d (%v)", n, err)
	}
	e.clock.Add(21 * time.Hour)
	if n, err := e.c.RemindDue(ctx); err != nil || n != 1 {
		t.Fatalf("за 3 часа до конца напоминаний %d (%v)", n, err)
	}
	e.clock.Add(3*time.Hour + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	got := notifyTasks(t, e)
	keys := []string{}
	for _, n := range got {
		keys = append(keys, n.Key)
	}
	if !slices.Equal(keys, []string{"notify.trial_ending", "notify.trial_expired"}) || got[0].Vars["hours"] != "3" || got[0].UserID != sub.UserID {
		t.Fatalf("уведомления: %+v", got)
	}
}

// Конец пробного приходит своим текстом, конец платной подписки прежним.
func TestExpiredKeyByTrial(t *testing.T) {
	cases := []struct {
		name  string
		trial bool
		want  string
	}{
		{name: "пробный", trial: true, want: "notify.trial_expired"},
		{name: "платная", want: "notify.expired"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			s := core.Subscription{UserID: e.user.ID, PeriodDays: 30, Price: 100, Trial: tc.trial, Status: core.SubActive,
				ExpiresAt: t0.Add(day), CreatedAt: t0, UpdatedAt: t0}
			if err := e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SaveSub(s); return err }); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(day + time.Minute)
			if n, err := e.c.ExpireDue(ctx); err != nil || n != 1 {
				t.Fatalf("истекло %d (%v)", n, err)
			}
			if got := notifyKeys(t, e); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("уведомления %v, ждали %s", got, tc.want)
			}
		})
	}
}

// Новые напоминания у старых установок выключены: пробному за часы до конца ничего не приходит, пока владелец
// не задаст remind.trial_hours.
func TestTrialHoursDefaultOff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(sub.ExpiresAt.Add(-time.Hour).Sub(e.clock.Now()))
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got := remindsSent(t, e); slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "trial_ending") }) {
		t.Fatalf("по умолчанию пришло %v", got)
	}
}
