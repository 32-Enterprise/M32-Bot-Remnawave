package core_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/redact"
)

// leakSecret это «секрет», который чужая ошибка несёт в своём тексте.
const leakSecret = "tok_live_SEKRET_0042"

// lastErrStore запоминает тексты ошибок, которые ядро пишет в задачи очереди.
type lastErrStore struct {
	core.Store
	mu  sync.Mutex
	got []string
}

func (s *lastErrStore) TaskFailed(ctx context.Context, id int64, attempts int, next time.Time, lastErr string) error {
	s.mu.Lock()
	s.got = append(s.got, lastErr)
	s.mu.Unlock()
	return s.Store.TaskFailed(ctx, id, attempts, next, lastErr)
}

// leakyNotifier не доставляет сообщения админам: его ошибка несёт секрет в тексте.
type leakyNotifier struct {
	*coretest.Notifier
	err error
}

func (n leakyNotifier) Admin(context.Context, core.AdminTask) error { return n.err }

var errLeak = errors.New("Telegram отказал: токен " + leakSecret + " не подошёл" + strings.Repeat(".", 400))

// Ошибка задачи очереди ложится в базу без секрета: без фильтра секретов только кодом, с фильтром очищенной.
func TestTaskErrorKeepsSecretOut(t *testing.T) {
	ctx := context.Background()
	set := &redact.Set{}
	set.Add(leakSecret)
	for name, filter := range map[string]core.SecretFilter{"без фильтра": nil, "с фильтром": set} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			st := &lastErrStore{Store: e.st}
			c := core.New(core.Deps{Store: st, Clock: e.clock, Config: e.cfg, Panel: e.panel,
				Notifier: leakyNotifier{e.notes, errLeak}, OwnerID: owner, Secrets: filter})
			if err := c.ReportError(ctx, "admin.error", nil); err != nil {
				t.Fatal(err)
			}
			if _, err := c.ProcessDue(ctx); err != nil {
				t.Fatal(err)
			}
			if len(st.got) == 0 {
				t.Fatal("задача не упала: проверять нечего")
			}
			for _, got := range st.got {
				if strings.Contains(got, leakSecret) {
					t.Fatalf("в базу ушёл секрет: %q", got)
				}
				if filter == nil && got != core.ErrInternal.Code {
					t.Fatalf("без фильтра в базе не код, а %q", got)
				}
				if filter != nil && (!strings.Contains(got, "Telegram отказал") || len(got) > 300) {
					t.Fatalf("с фильтром подсказка админу не та: %q", got)
				}
			}
		})
	}
	// Ошибка ядра без фильтра пишется своим кодом.
	e := newEnv(t)
	st := &lastErrStore{Store: e.st}
	c := core.New(core.Deps{Store: st, Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: leakyNotifier{e.notes, core.ErrForbidden}, OwnerID: owner})
	if err := c.ReportError(ctx, "admin.error", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if len(st.got) == 0 || st.got[0] != core.ErrForbidden.Code {
		t.Fatalf("ошибка ядра в базе: %q", st.got)
	}
}

// Отказ настройки и текста объясняет ядро своими словами: ни значения, ни подставленного текста в пояснении нет.
func TestDetailHasNoValue(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	var d interface{ Detail() string }
	for key, value := range map[string]string{
		"admin.allow_ips": "10.0.0.1," + leakSecret,
		"trial.days":      leakSecret,
		"addons.traffic":  "10:100,10:" + leakSecret,
		"summary.tz":      "Europe/" + leakSecret,
	} {
		_, err := e.c.SetSetting(ctx, core.AsActor(owner), key, value)
		if !errors.Is(err, core.ErrBadSetting) || !errors.As(err, &d) || d.Detail() == "" {
			t.Fatalf("%s: ждали отказ с пояснением, получили %v", key, err)
		}
		if strings.Contains(err.Error(), leakSecret) {
			t.Fatalf("%s: значение в ответе: %v", key, err)
		}
	}
	err := setText(ctx, e.c, owner, "trial.done", "ru", "Ещё {"+leakSecret+"}")
	if !errors.Is(err, core.ErrBadText) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "{days}") {
		t.Fatalf("текст с чужой подстановкой: %v", err)
	}
	if strings.Contains(err.Error(), leakSecret) {
		t.Fatalf("подставленный текст в ответе: %v", err)
	}
	err = setText(ctx, e.c, owner, "trial.done", "ru", "Пробный закончился")
	if !errors.Is(err, core.ErrBadText) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "{days}") {
		t.Fatalf("текст без обязательной подстановки: %v", err)
	}
	err = setText(ctx, e.c, owner, "trial.done", "ru", "Ещё {days|день||"+leakSecret+"}")
	if !errors.Is(err, core.ErrBadText) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "формы числа") {
		t.Fatalf("формы числа с пустой формой: %v", err)
	}
	if strings.Contains(err.Error(), leakSecret) {
		t.Fatalf("подставленный текст в ответе: %v", err)
	}
}
