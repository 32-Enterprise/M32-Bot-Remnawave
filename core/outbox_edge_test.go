package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// enqueue кладёт задачу в очередь мимо сценариев.
func enqueue(t *testing.T, st coretest.Inspect, kind, payload string) {
	t.Helper()
	err := st.Tx(context.Background(), func(tx core.Tx) error {
		_, err := tx.Enqueue(kind, []byte(payload), t0)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Очередь: задача незнакомого вида и задача с испорченным телом не выполняются и остаются ждать повтора,
// действие с панелью из старой версии и действие над удалённой подпиской закрываются без повтора.
func TestOutboxOddTasks(t *testing.T) {
	cases := []struct {
		name, kind, payload string
		done                bool
	}{
		{"незнакомый вид", "no.such", "{}", false},
		{"испорченное уведомление", core.KindNotifyUser, "{", false},
		{"испорченное уведомление админам", core.KindNotifyAdmin, "{", false},
		{"испорченное подтверждение", core.KindNotifyConfirm, "{", false},
		{"испорченное действие с панелью", core.KindPanelOp, "{", false},
		{"действие с панелью из старой версии", core.KindPanelOp, `{"sub_id":SUB,"op":"teleport"}`, true},
		{"действие над удалённой подпиской", core.KindPanelOp, `{"sub_id":999,"op":"reset_devices"}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			sub := e.bought(t)
			e.st.DropTasks()
			enqueue(t, e.st, tc.kind, strings.ReplaceAll(tc.payload, "SUB", itoa(int(sub.ID))))
			n, err := e.c.ProcessDue(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if done := n == 1; done != tc.done {
				t.Fatalf("выполнено %d, ждали выполнения %v", n, tc.done)
			}
			if left := e.st.Pending(tc.kind); (left == 0) != tc.done {
				t.Fatalf("ждут %d", left)
			}
		})
	}
}

// Письмо абоненту, которого уже нет, и письмо с кодом, которого уже нет, не нужны: задача закрывается без отправки.
func TestMailForGoneTargets(t *testing.T) {
	for _, payload := range []string{`{"user_id":999,"key":"notify.remind"}`, `{"code_id":999,"key":"mail.code"}`} {
		e := mailEnv(t)
		e.st.DropTasks()
		enqueue(t, e.st, core.KindMail, payload)
		if n, err := e.c.ProcessDue(context.Background()); err != nil || n != 1 {
			t.Fatalf("%s: выполнено %d (%v)", payload, n, err)
		}
		if len(e.mail.Messages()) != 0 {
			t.Fatalf("%s: письмо ушло", payload)
		}
	}
}

// Без подключённого бота уведомления админам, владельцу и подтверждения ждут в очереди, а не теряются.
func TestOutboxWithoutNotifier(t *testing.T) {
	ctx := context.Background()
	st := newStore(t)
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: coretest.NewConfig(t), OwnerID: owner})
	for _, kind := range []string{core.KindNotifyAdmin, core.KindNotifyOwner, core.KindNotifyConfirm} {
		enqueue(t, st, kind, `{"key":"admin.error"}`)
	}
	if n, err := c.ProcessDue(ctx); err != nil || n != 0 {
		t.Fatalf("выполнено %d (%v): без бота уведомлять некому", n, err)
	}
	for _, kind := range []string{core.KindNotifyAdmin, core.KindNotifyOwner, core.KindNotifyConfirm} {
		if st.Pending(kind) != 1 {
			t.Fatalf("%s пропало из очереди", kind)
		}
	}
}

// Условия автоплатежа: выключенный автоплатёж и срок, которого нет у тарифа, отклоняются; сумма с копейками
// пишется рублями с запятой.
func TestConsentTermsEdges(t *testing.T) {
	ctx := context.Background()
	e := newRecEnv(t)
	odd := e.tariff(t, "Нечётный", core.Period{Days: 30, Price: 25050})
	terms, amount, err := e.c.ConsentTerms(ctx, e.user.ID, odd.ID, 30)
	if err != nil || amount != 25050 || !strings.Contains(terms, "250,50") {
		t.Fatalf("условия %q, сумма %d, %v", terms, amount, err)
	}
	if _, _, err := e.c.ConsentTerms(ctx, e.user.ID, odd.ID, 90); !errors.Is(err, core.ErrNoPeriod) {
		t.Fatalf("срок, которого нет: %v", err)
	}
	if _, _, err := e.c.ConsentTerms(ctx, e.user.ID, 9999, 30); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("тариф, которого нет: %v", err)
	}
	if err := e.cfg.Set("recurring.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.ConsentTerms(ctx, e.user.ID, odd.ID, 30); !errors.Is(err, core.ErrRecurringOff) {
		t.Fatalf("автоплатёж выключен: %v", err)
	}
}
