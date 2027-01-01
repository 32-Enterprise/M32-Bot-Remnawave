package core_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/redact"
)

// smtpPass это пароль SMTP в тексте ошибки: в журнал и тревогу он не попадает.
const smtpPass = "smtp-pass-0042"

// newMailFailEnv это почтовый абонент с включённой почтой, журналом в буфер и фильтром секретов. Почта отказывает
// с ошибкой входа: в её тексте пароль и адрес получателя.
func newMailFailEnv(t *testing.T) (*emailEnv, *bytes.Buffer) {
	t.Helper()
	e := newEmailEnv(t)
	mailOn(t, e)
	set := &redact.Set{}
	set.Add(smtpPass)
	var log bytes.Buffer
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Mailer: e.mail,
		OwnerID: owner, Secrets: set, Log: slog.New(slog.NewTextHandler(&log, nil))})
	e.mail.Fail = errors.New("SMTP вход: 535 5.7.8 auth failed for robot:" + smtpPass + " <ivan@example.com>")
	return e, &log
}

// mailSignal отдаёт пункт «Нужно внимание» об отказах почты строкой или пусто.
func mailSignal(t *testing.T, e *emailEnv) string {
	t.Helper()
	got, err := e.c.Attention(context.Background(), core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	var out []core.Signal
	for _, s := range got {
		if s.Kind == "mail_failing" {
			out = append(out, s)
		}
	}
	return signalsLine(out)
}

// mailAlerts отдаёт тревоги об отказах почты.
func mailAlerts(t *testing.T, e *emailEnv) []core.AdminTask {
	t.Helper()
	var out []core.AdminTask
	for _, a := range adminTasks(t, e.env) {
		if a.Key == "admin.mail_failed" {
			out = append(out, a)
		}
	}
	return out
}

// Почта отказывает: каждый отказ в журнале с маской адреса и без пароля. На третьем отказе подряд владелец получает
// одну тревогу в тему «Ошибки» с текстом ошибки SMTP, а в «Нужно внимание» появляется пункт. Письмо ушло: пункт
// пропал, следующая серия отказов даёт новую тревогу.
func TestMailFailuresAlertOnce(t *testing.T) {
	ctx := context.Background()
	e, log := newMailFailEnv(t)
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.clock.Add(5 * time.Second)
	e.process(t)
	if n := len(mailAlerts(t, e)); n != 0 || mailSignal(t, e) != "" {
		t.Fatalf("после двух отказов тревог %d, пункт %q", n, mailSignal(t, e))
	}
	if n := strings.Count(log.String(), "535 5.7.8"); n != 2 {
		t.Fatalf("отказов в журнале %d, ждали 2:\n%s", n, log)
	}
	for _, leak := range []string{smtpPass, "ivan@example.com"} {
		if strings.Contains(log.String(), leak) {
			t.Fatalf("в журнале %q:\n%s", leak, log)
		}
	}
	if !strings.Contains(log.String(), "i***@example.com") {
		t.Fatalf("в журнале нет маски адреса:\n%s", log)
	}

	e.clock.Add(30 * time.Second)
	e.process(t)
	e.clock.Add(2 * time.Minute)
	e.process(t)
	alerts := mailAlerts(t, e)
	if len(alerts) != 1 {
		t.Fatalf("тревог %d, ждали одну: %+v", len(alerts), alerts)
	}
	a := alerts[0]
	if a.Topic != core.TopicErrors || a.Vars["count"] != "3" || !strings.Contains(a.Vars["error"], "535 5.7.8") ||
		strings.Contains(a.Vars["error"], smtpPass) || strings.Contains(a.Vars["error"], "ivan@example.com") {
		t.Fatalf("тревога: %+v", a)
	}
	if got := mailSignal(t, e); got != "mail_failing>settings mail.host «» n=4 since=0s" {
		t.Fatalf("пункт «Нужно внимание»: %q", got)
	}

	e.mail.Fail = nil
	e.clock.Add(time.Hour)
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if len(e.mail.Messages()) != 1 || mailSignal(t, e) != "" {
		t.Fatalf("письмо ушло, а пункт остался: писем %d, пункт %q", len(e.mail.Messages()), mailSignal(t, e))
	}

	e.mail.Fail = errors.New("соединение с SMTP: connection refused")
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); err != nil {
		t.Fatal(err)
	}
	for _, d := range []time.Duration{0, 5 * time.Second, 30 * time.Second} {
		e.clock.Add(d)
		e.process(t)
	}
	if alerts := mailAlerts(t, e); len(alerts) != 2 || !strings.Contains(alerts[1].Vars["error"], "connection refused") {
		t.Fatalf("новая серия отказов: %+v", alerts)
	}
}

// Письмо с кодом, которое не ушло, пока код действовал, закрывается записью в журнале: сколько было отказов
// и маска адреса.
func TestExpiredCodeMailRecorded(t *testing.T) {
	ctx := context.Background()
	e, log := newMailFailEnv(t)
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); err != nil {
		t.Fatal(err)
	}
	for _, d := range []time.Duration{0, 5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute} {
		e.clock.Add(d)
		e.process(t)
	}
	if n := e.st.Pending(core.KindMail); n != 0 {
		t.Fatalf("задача письма с истёкшим кодом не закрыта: %d", n)
	}
	var record string
	for _, line := range strings.Split(log.String(), "\n") {
		if strings.Contains(line, "код") && strings.Contains(line, "attempts=4") {
			record = line
		}
	}
	if record == "" || !strings.Contains(record, "i***@example.com") || strings.Contains(record, "ivan@example.com") {
		t.Fatalf("нет записи о письме с истёкшим кодом:\n%s", log)
	}
}
