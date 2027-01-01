package core_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/paypalych"
	"github.com/32-Enterprise/worker/pay/stars"
)

// newAttentionEnv это ядро с ручной кассой, Stars и кассой Pally и привязанной группой уведомлений:
// без сигналов «Нужно внимание» пуст. Первая настройка скрыта, как у бота, который уже работает: её сигнал
// проверяет TestAttentionSetup.
func newAttentionEnv(t *testing.T) *consoleEnv {
	t.Helper()
	ctx := context.Background()
	e := newConsoleEnv(t)
	e.set(t, "setup.done", "true")
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Sender: e.sender, Gateways: []core.Gateway{manual.New(e.cfg), stars.New(e.cfg), paypalych.New(e.cfg, "", nil)}})
	code, err := e.c.NewChatCode(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.BindChat(ctx, core.AsActor(owner), -100500, code); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	return e
}

// signalsLine это сигналы строкой: вид, экран, что открыть, число, сумма, с какого момента (минуты от t0), абоненты.
func signalsLine(list []core.Signal) string {
	var out []string
	for _, s := range list {
		line := s.Kind + ">" + s.Screen
		if s.Target != "" {
			line += " " + s.Target + " «" + s.Title + "»"
		}
		line += fmt.Sprintf(" n=%d", s.Count)
		if s.Amount != 0 {
			line += fmt.Sprintf(" sum=%d", s.Amount)
		}
		if !s.Since.IsZero() {
			line += fmt.Sprintf(" since=%v", s.Since.Sub(t0))
		}
		if len(s.Users) > 0 {
			line += fmt.Sprintf(" users=%v", s.Users)
		}
		out = append(out, line)
	}
	return strings.Join(out, "; ")
}

// stuckTask кладёт в очередь сообщение абоненту, которое не ушло за два часа.
func (e *consoleEnv) stuckTask(t *testing.T, userID int64) {
	t.Helper()
	body, err := json.Marshal(core.NotifyTask{UserID: userID, Key: "trial.done"})
	if err != nil {
		t.Fatal(err)
	}
	err = e.st.Tx(context.Background(), func(tx core.Tx) error {
		_, err := tx.Enqueue(core.KindNotifyUser, body, e.clock.Now().Add(-2*time.Hour))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Каждый сигнал по отдельности, все сразу глазами владельца и помощников, «всё в порядке».
func TestAttention(t *testing.T) {
	ctx := context.Background()
	pendings := func(t *testing.T, e *consoleEnv) {
		e.pending(t, 3001, 25000)
		e.pending(t, 3002, 15050)
		e.process(t)
		e.clock.Add(time.Hour)
		e.pending(t, 3003, 99900) // ждёт меньше часа
	}
	noKeys := func(t *testing.T, e *consoleEnv) {
		for k, v := range map[string]string{"paypalych.enabled": "true", "paypalych.title": "Pally"} {
			if err := e.cfg.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	request := func(t *testing.T, e *consoleEnv) {
		if _, err := e.c.RequestAddHelper(ctx, core.AsActor(owner), 80, []core.Perm{core.PermStats}, "helper password 1"); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(time.Minute)
		if _, err := e.c.RequestAddHelper(ctx, core.AsActor(owner), 81, []core.Perm{core.PermUsers}, "helper password 2"); err != nil {
			t.Fatal(err)
		}
	}
	stuck := func(t *testing.T, e *consoleEnv) { e.stuckTask(t, e.user.ID) }
	unbind := func(t *testing.T, e *consoleEnv) {
		if err := e.c.UnbindChat(ctx, core.AsActor(owner)); err != nil {
			t.Fatal(err)
		}
	}
	maintenance := func(t *testing.T, e *consoleEnv) {
		if err := e.cfg.Set("maintenance.on", "true"); err != nil {
			t.Fatal(err)
		}
	}
	// Без группы абонент видит контакт поддержки: с ним поддержка не тупик. Выключенная поддержка тоже не тупик.
	withContact := func(t *testing.T, e *consoleEnv) {
		unbind(t, e)
		if err := e.cfg.Set("support.contact", "@help"); err != nil {
			t.Fatal(err)
		}
	}
	// Группа есть, а тема «Поддержка» выключена: вопрос туда не уходит, и без контакта абонент видит «некуда писать».
	topicOff := func(t *testing.T, e *consoleEnv) {
		if err := e.cfg.Set("notify.support", "false"); err != nil {
			t.Fatal(err)
		}
	}
	topicOffContact := func(t *testing.T, e *consoleEnv) {
		topicOff(t, e)
		if err := e.cfg.Set("support.contact", "help@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	supportOff := func(t *testing.T, e *consoleEnv) {
		unbind(t, e)
		if err := e.cfg.Set("feature.support", "false"); err != nil {
			t.Fatal(err)
		}
	}
	// Почта включена, а SMTP заполнен не весь: без адреса сервера или отправителя.
	mailOnly := func(t *testing.T, e *consoleEnv) {
		if err := e.cfg.Set("mail.enabled", "true"); err != nil {
			t.Fatal(err)
		}
	}
	mailNoFrom := func(t *testing.T, e *consoleEnv) {
		mailOnly(t, e)
		if err := e.cfg.Set("mail.host", "smtp.example.com"); err != nil {
			t.Fatal(err)
		}
	}
	mailReady := func(t *testing.T, e *consoleEnv) {
		mailNoFrom(t, e)
		if err := e.cfg.Set("mail.from", "no-reply@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	// Пробный включён, а сквады пробного не выбраны: пробный не выдаётся. Выключенный пробный без сквадов не сигнал.
	noTrialSquads := func(t *testing.T, e *consoleEnv) {
		if err := e.cfg.Set("trial.squads", ""); err != nil {
			t.Fatal(err)
		}
	}
	trialOff := func(t *testing.T, e *consoleEnv) {
		noTrialSquads(t, e)
		if err := e.cfg.Set("trial.enabled", "false"); err != nil {
			t.Fatal(err)
		}
	}
	all := func(t *testing.T, e *consoleEnv) {
		for _, f := range []func(*testing.T, *consoleEnv){pendings, noKeys, stuck, unbind, mailOnly, maintenance, request, noTrialSquads} {
			f(t, e)
		}
	}
	const (
		wantPending = "pending_payments>payments n=2 sum=40050 since=0s"
		wantNoKeys  = "gateway_no_keys>gateways paypalych «Pally» n=1"
		wantStuck   = "stuck_tasks>users telegram «» n=1 users=[1]"
		wantNoChat  = "no_chat>notifications n=1"
		wantNoSup   = "no_support>settings support.contact «» n=1"
		wantNoMail  = "mail_no_smtp>settings mail.host «» n=1"
		wantMaint   = "maintenance>maintenance n=1"
		wantTrial   = "trial_no_squads>settings trial.squads «» n=1"
	)
	cases := []struct {
		name  string
		setup func(*testing.T, *consoleEnv)
		actor int64
		perms []core.Perm
		want  string
	}{
		{"всё в порядке", nil, owner, nil, ""},
		{"платежи ждут дольше часа", pendings, owner, nil, wantPending},
		{"касса без ключей", noKeys, owner, nil, wantNoKeys},
		{"заявки ждут «Да»", request, owner, nil, "requests>team add_admin «» n=2 since=0s"},
		{"зависшие задачи", stuck, owner, nil, wantStuck},
		{"группа не привязана, контакта нет: поддержка в тупике", unbind, owner, nil, wantNoChat + "; " + wantNoSup},
		{"группа не привязана, контакт есть", withContact, owner, nil, wantNoChat},
		{"группа не привязана, поддержка выключена", supportOff, owner, nil, wantNoChat},
		{"группа есть, тема поддержки выключена, контакта нет: тупик", topicOff, owner, nil, wantNoSup},
		{"группа есть, тема поддержки выключена, контакт есть", topicOffContact, owner, nil, ""},
		{"почта включена без SMTP-сервера", mailOnly, owner, nil, wantNoMail},
		{"почта включена без отправителя", mailNoFrom, owner, nil, "mail_no_smtp>settings mail.from «» n=1"},
		{"почта включена и настроена", mailReady, owner, nil, ""},
		{"техработы", maintenance, owner, nil, wantMaint},
		{"пробный без сквадов", noTrialSquads, owner, nil, wantTrial},
		{"пробный выключен, сквадов нет", trialOff, owner, nil, ""},
		{"всё сразу у владельца", all, owner, nil, strings.Join([]string{wantPending, wantNoKeys,
			"requests>team add_admin «» n=2 since=1h0m0s", wantStuck, wantNoChat, wantNoSup, wantNoMail, wantTrial, wantMaint}, "; ")},
		{"помощник с правом абонентов", all, 50, []core.Perm{core.PermUsers}, wantStuck},
		{"помощник с правом статистики", all, 50, []core.Perm{core.PermStats}, wantPending},
		{"помощник со всеми правами", all, 50, core.HelperPerms, wantPending + "; " + wantStuck},
		{"помощник без нужных прав", all, 50, []core.Perm{core.PermPromo, core.PermBroadcast}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newAttentionEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			if tc.perms != nil {
				e.addHelper(t, tc.actor, tc.perms...)
			}
			before := len(e.st.Audit())
			got, err := e.c.Attention(ctx, core.AsActor(tc.actor))
			if err != nil {
				t.Fatal(err)
			}
			if line := signalsLine(got); line != tc.want {
				t.Errorf("сигналы:\n%s\nждали:\n%s", line, tc.want)
			}
			if got == nil {
				t.Error("без сигналов ждали пустой список, а не nil")
			}
			if n := len(e.st.Audit()) - before; n != 0 {
				t.Errorf("чтение сигналов записало журнал: %d", n)
			}
		})
	}
}

// Заявка, на которую ответили или срок которой вышел, больше не ждёт «Да». Вид заявки без своего экрана ведёт в журнал.
func TestAttentionRequestsDone(t *testing.T) {
	ctx := context.Background()
	e := newAttentionEnv(t)
	e.c.OnApproved("export", core.PermStats, func(context.Context, []byte) error { return nil })
	p, err := e.c.RequestAction(ctx, core.AsActor(owner), "export", map[string]string{"what": "users"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.c.Attention(ctx, core.AsActor(owner))
	if err != nil || signalsLine(got) != "requests>audit export «» n=1 since=0s" {
		t.Fatalf("внешнее действие: %s (%v)", signalsLine(got), err)
	}
	if err := e.c.AnswerConfirm(ctx, p.ID, owner, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RequestAddHelper(ctx, core.AsActor(owner), 80, []core.Perm{core.PermStats}, "helper password 1"); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(2 * time.Minute)
	if got, err := e.c.Attention(ctx, core.AsActor(owner)); err != nil || len(got) != 0 {
		t.Errorf("ответ «Нет» и истёкшая заявка: %s (%v)", signalsLine(got), err)
	}
}

// Абонент сигналов не получает, отказ пишется в журнал.
func TestAttentionDenied(t *testing.T) {
	e := newAttentionEnv(t)
	if _, err := e.c.Attention(context.Background(), core.AsActor(e.user.TgID)); !refused(err) {
		t.Errorf("абонент: %v", err)
	}
	if e.denials(e.user.TgID) != 1 {
		t.Errorf("отказ абоненту не записан")
	}
}
