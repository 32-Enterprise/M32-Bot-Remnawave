package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Без порогов напоминаний абоненты о скором конце не получают ничего.
func TestRemindOffWithoutMarks(t *testing.T) {
	e := newEnv(t)
	e.bought(t)
	if err := e.cfg.Set("remind.days", ""); err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	e.clock.Add(29 * 24 * time.Hour)
	if n, err := e.c.RemindDue(context.Background()); err != nil || n != 0 {
		t.Fatalf("напоминаний %d (%v), ждали 0", n, err)
	}
	if got := e.st.Pending(core.KindNotifyUser); got != 0 {
		t.Fatalf("в очереди %d уведомлений", got)
	}
}

// Процесс останавливают посреди рассылки: сообщение не считается неудачным, следующий прогон отправляет его.
func TestBroadcastStopsOnShutdown(t *testing.T) {
	e := newBcEnv(t)
	b := e.running(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e.sender.Fail = map[int64]error{10000: context.Canceled}
	if _, err := e.c.RunBroadcast(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("остановка: %v", err)
	}
	e.sender.Fail = nil
	for range 3 {
		e.clock.Add(time.Second)
		if _, err := e.c.RunBroadcast(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.c.BroadcastByID(context.Background(), core.AsActor(owner), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Failed != 0 || got.Sent != 2 {
		t.Fatalf("после остановки: отправлено %d, неудач %d", got.Sent, got.Failed)
	}
}

// Срок жизни подарка из настройки вне пределов 1..365 становится 30 днями: подарок не живёт вечно и не гаснет сразу.
func TestGiftTTLBounds(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct {
		value string
		days  int
	}{{"7", 7}, {"365", 365}} {
		if err := e.cfg.Set("gifts.ttl_days", tc.value); err != nil {
			t.Fatal(err)
		}
		if got := e.c.GiftTTLDays(); got != tc.days {
			t.Fatalf("настройка %s: срок %d, ждали %d", tc.value, got, tc.days)
		}
	}
	cfg := coretest.NewConfig(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: outOfRange{cfg}, OwnerID: owner})
	if got := c.GiftTTLDays(); got != 30 {
		t.Fatalf("срок вне пределов: %d, ждали 30", got)
	}
}

// outOfRange отдаёт срок подарка вне пределов: так бывает, если в базе осталась старая строка настройки.
type outOfRange struct{ core.Config }

func (o outOfRange) Int(key string) int64 {
	if key == "gifts.ttl_days" {
		return 1000
	}
	return o.Config.Int(key)
}

// Ссылка отписки перестаёт действовать, когда у абонента сменилась почта; опрос входа без номера просто «истёк».
func TestUnsubAfterEmailChangeAndEmptyPoll(t *testing.T) {
	ctx := context.Background()
	e := newEmailEnv(t)
	mailOn(t, e)
	e.withURL()
	if !e.c.EmailOn() {
		t.Fatal("почта включена, а EmailOn false")
	}
	tok := remindToken(t, e)
	u, err := e.st.User(ctx, e.u.ID)
	if err != nil {
		t.Fatal(err)
	}
	u.Email = "new@example.com"
	e.st.SetUser(u)
	if _, err := e.c.UnsubscribeLang(ctx, tok); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("ссылка после смены почты: %v", err)
	}
	if res, err := e.c.WebLoginPoll(ctx, "", webInfo); err != nil || res.State != core.LoginExpired || res.Token != "" {
		t.Fatalf("опрос без номера: %+v %v", res, err)
	}
}
