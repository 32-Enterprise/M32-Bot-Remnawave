package core_test

import (
	"context"
	"testing"
)

// trial.auto включает пробный при первом входе. Выдать нельзя (настройка выключена, пробный выключен, уже брал,
// подписка есть): started ложно и без ошибки, бот покажет обычный первый экран.
func TestAutoTrial(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		set    map[string]string
		before func(*testing.T, *env)
		want   bool
	}{
		{name: "новый абонент", set: map[string]string{"trial.auto": "true"}, want: true},
		{name: "настройка выключена", set: map[string]string{"trial.auto": "false"}},
		{name: "пробный выключен", set: map[string]string{"trial.auto": "true", "trial.enabled": "false"}},
		{name: "уже брал", set: map[string]string{"trial.auto": "true"}, before: func(t *testing.T, e *env) {
			if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "подписка уже есть", set: map[string]string{"trial.auto": "true"}, before: func(t *testing.T, e *env) { e.bought(t) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			for k, v := range c.set {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if c.before != nil {
				c.before(t, e)
			}
			u, err := e.c.UserByTg(ctx, 1001)
			if err != nil {
				t.Fatal(err)
			}
			sub, started, err := e.c.AutoTrial(ctx, u)
			if err != nil || started != c.want {
				t.Fatalf("started %v, err %v, ждали %v", started, err, c.want)
			}
			if c.want && (!sub.Trial || sub.ID == 0) {
				t.Fatalf("пробный не выдан: %+v", sub)
			}
			if c.want {
				u, _ = e.c.UserByTg(ctx, 1001)
				if _, again, err := e.c.AutoTrial(ctx, u); again || err != nil {
					t.Fatalf("второй вход: started %v, err %v", again, err)
				}
			}
		})
	}
}

func TestAutoTrialDefaultOff(t *testing.T) {
	e := newEnv(t)
	if _, started, err := e.c.AutoTrial(context.Background(), e.user); started || err != nil {
		t.Fatalf("по умолчанию пробный сам не включается: %v %v", started, err)
	}
}

// Платящему /start не стоит запроса в Telegram: при канале пробного подписка на канал не проверяется, если пробный
// ему всё равно не положен.
func TestAutoTrialSkipsChannelForSubscriber(t *testing.T) {
	ctx := context.Background()
	ch := &fakeChannels{member: true}
	e := channelEnv(t, ch)
	if err := e.cfg.Set("trial.auto", "true"); err != nil {
		t.Fatal(err)
	}
	e.bought(t)
	u, err := e.c.UserByTg(ctx, 1001)
	if err != nil {
		t.Fatal(err)
	}
	if _, started, err := e.c.AutoTrial(ctx, u); started || err != nil {
		t.Fatalf("started %v, err %v", started, err)
	}
	if len(ch.asked) != 0 {
		t.Fatalf("при подписке спросили канал: %v", ch.asked)
	}
}
