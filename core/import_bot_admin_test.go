package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func bundleFile(t *testing.T, b core.MigBundle) io.Reader {
	t.Helper()
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReader(string(raw))
}

func migBundle() core.MigBundle {
	return core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 5001, Balance: 700}, {Ref: 2, TgID: 5002, Deleted: true}}}
}

func TestPreviewBotImport(t *testing.T) {
	ctx := context.Background()
	e, fb := migEnv(t)
	rep, err := e.c.PreviewBotImport(ctx, core.AsActor(owner), core.MigRemnashop, bundleFile(t, migBundle()))
	if err != nil || rep.Applied || rep.Source != core.MigRemnashop || rep.Created != 1 || rep.Balances != 1 ||
		rep.Reasons["удалён в боте"] != 1 {
		t.Fatalf("пробный отчёт: %+v %v", rep, err)
	}
	if _, err := e.c.UserByTg(ctx, 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("пробный прогон завёл абонента")
	}
	if fb.count() != 0 {
		t.Fatal("файл пробного прогона остался")
	}
	cases := []struct {
		name   string
		actor  int64
		source core.MigSource
		body   string
		want   error
	}{
		{"помощник", 777, core.MigBedolaga, "{}", core.ErrOwnerOnly},
		{"неизвестный бот", owner, "jolymmiles", "{}", core.ErrInvalid},
		{"битый файл", owner, core.MigBedolaga, "не бэкап", core.ErrBadBackup},
		{"больше предела", owner, core.MigBedolaga, strings.Repeat("x", 1<<20+1), core.ErrBackupTooBig},
	}
	for _, c := range cases {
		if _, err := e.c.PreviewBotImport(ctx, core.AsActor(c.actor), c.source, strings.NewReader(c.body)); !errors.Is(err, c.want) {
			t.Errorf("%s: ждали %v, получили %v", c.name, c.want, err)
		}
		if fb.count() != 0 {
			t.Errorf("%s: файл остался", c.name)
		}
	}
	plain := newEnv(t) // хранилище бэкапов не подключено
	if _, err := plain.c.PreviewBotImport(ctx, core.AsActor(owner), core.MigBedolaga, strings.NewReader("{}")); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("без хранилища: %v", err)
	}
	if _, err := plain.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, strings.NewReader("{}")); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("заявка без хранилища: %v", err)
	}
	if n, err := plain.c.CleanBotImports(ctx); n != 0 || err != nil {
		t.Fatalf("уборка без хранилища: %d %v", n, err)
	}
}

// Заявка: владелец видит в Telegram бота и сколько записей в файле, до «Да» ничего не записано, после «Да» переезд
// идёт по сохранённому файлу и файл убирается.
func TestRequestBotImportApplyAfterYes(t *testing.T) {
	ctx := context.Background()
	e, fb := migEnv(t)
	id, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle()))
	if err != nil {
		t.Fatal(err)
	}
	if fb.count() != 1 {
		t.Fatal("файл заявки не сохранён")
	}
	var details string
	for _, task := range e.st.Tasks() {
		var ct core.ConfirmTask
		if task.Kind == core.KindNotifyConfirm && json.Unmarshal(task.Payload, &ct) == nil && ct.ConfirmID == id.ID {
			details = ct.Vars["details"]
		}
	}
	if !strings.Contains(details, `"source":"bedolaga"`) || !strings.Contains(details, `"users":2`) {
		t.Fatalf("владелец видит: %q", details)
	}
	if _, err := e.c.UserByTg(ctx, 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("абонент заведён до «Да»")
	}
	if n, _ := e.c.CleanBotImports(ctx); n != 0 || fb.count() != 1 {
		t.Fatal("уборка убрала файл, который ждёт «Да»")
	}
	if err := e.c.AnswerConfirm(ctx, id.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	e.c.Settle()
	if u := e.tgUser(t, 5001); u.Balance != 700 {
		t.Fatalf("баланс после «Да»: %d", u.Balance)
	}
	if fb.count() != 0 {
		t.Fatal("файл остался после переезда")
	}
	if a := e.st.Audit(); !slices.ContainsFunc(a, func(r core.AuditEntry) bool { return r.Action == "import.bot" }) {
		t.Fatalf("журнал: %+v", a)
	}
	_, err = e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, strings.NewReader("не бэкап"))
	var d interface{ Detail() string }
	if !errors.Is(err, core.ErrBadBackup) || !errors.As(err, &d) || d.Detail() != "не бэкап" {
		t.Fatalf("битый файл: %v", err)
	}
	if _, err := e.c.RequestBotImport(ctx, core.AsActor(777), core.MigBedolaga, bundleFile(t, migBundle())); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("помощник: %v", err)
	}
	if fb.count() != 0 {
		t.Fatal("отказ оставил файл")
	}
}

// Файл живёт до истечения заявки: после «Нет» или без ответа уборка его убирает, а брошенный прошлым запуском
// убирает сразу. «Да» после перезапуска (ожидание в памяти пропало) отказывает и ничего не переносит.
func TestBotImportFileLifetime(t *testing.T) {
	ctx := context.Background()
	e, fb := migEnv(t)
	fb.files["backup-old"] = []byte("{}") // остался от прошлого запуска
	if n, err := e.c.CleanBotImports(ctx); n != 1 || err != nil || fb.count() != 0 {
		t.Fatalf("брошенный файл: %d %v", n, err)
	}
	no, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle()))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, no.ID, owner, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle())); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(2 * time.Minute)
	if n, _ := e.c.CleanBotImports(ctx); n != 0 || fb.count() != 2 {
		t.Fatalf("файлы убраны раньше срока: %d", n)
	}
	e.clock.Add(2 * time.Minute)
	if n, _ := e.c.CleanBotImports(ctx); n != 2 || fb.count() != 0 {
		t.Fatalf("после срока заявки: убрано %d, осталось %d", n, fb.count())
	}

	id, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle()))
	if err != nil {
		t.Fatal(err)
	}
	restarted := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, BotBackups: fb})
	if err := restarted.AnswerConfirm(ctx, id.ID, owner, true); !errors.Is(err, core.ErrConfirmGone) {
		t.Fatalf("«Да» после перезапуска: %v", err)
	}
	if _, err := e.c.UserByTg(ctx, 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("переезд прошёл без ожидания")
	}
	if n, _ := restarted.CleanBotImports(ctx); n != 1 || fb.count() != 0 {
		t.Fatal("файл после перезапуска не убран")
	}

	// Файл пропал с диска до «Да»: переезд в фоне не идёт, владелец получает код «битого файла», а не внутренней
	// ошибки, админка видит сбой.
	id, err = restarted.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle()))
	if err != nil {
		t.Fatal(err)
	}
	fb.files = map[string][]byte{}
	if err := restarted.AnswerConfirm(ctx, id.ID, owner, true); err != nil {
		t.Fatalf("«Да» без файла: %v", err)
	}
	restarted.Settle()
	if st := confirmStatus(t, restarted, id.ID); st != core.ConfirmFailed {
		t.Errorf("заявка в админке: %s", st)
	}
	e.process(t)
	if n := e.notes.ToOwner; len(n) == 0 || n[len(n)-1].Key != "admin.import_failed" || n[len(n)-1].Vars["code"] != core.ErrBadBackup.Code {
		t.Fatalf("владельцу: %+v", n)
	}
}

// Пока идёт перенос, второй прогон, заявка и уборка его не трогают: прогон и заявка отказывают, уборка ждёт.
func TestBotImportBusy(t *testing.T) {
	ctx := context.Background()
	e, fb := migEnv(t)
	id, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle()))
	if err != nil {
		t.Fatal(err)
	}
	fb.reading, fb.hold = make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- e.c.AnswerConfirm(ctx, id.ID, owner, true) }()
	<-fb.reading
	if _, err := e.c.PreviewBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle())); !errors.Is(err, core.ErrImportBusy) {
		t.Errorf("прогон во время переноса: %v", err)
	}
	if _, err := e.c.RequestBotImport(ctx, core.AsActor(owner), core.MigBedolaga, bundleFile(t, migBundle())); !errors.Is(err, core.ErrImportBusy) {
		t.Errorf("заявка во время переноса: %v", err)
	}
	if n, err := e.c.CleanBotImports(ctx); n != 0 || err != nil || fb.count() != 1 {
		t.Errorf("уборка во время переноса: %d %v", n, err)
	}
	close(fb.hold)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	e.c.Settle()
	if u := e.tgUser(t, 5001); u.Balance != 700 || fb.count() != 0 {
		t.Fatalf("после переноса: баланс %d, файлов %d", u.Balance, fb.count())
	}
}

// Заявка, собранная в обход RequestBotImport (чужое имя файла, не тот вид данных, ядро без хранилища),
// после «Да» ничего не читает и не переносит.
func TestBotImportForgedRequest(t *testing.T) {
	ctx := context.Background()
	e, fb := migEnv(t)
	fb.files["backup-other"] = []byte("{}")
	plain := newEnv(t)
	cases := []struct {
		name    string
		c       *core.Core
		payload any
		want    error
	}{
		{"файл не из заявки", e.c, map[string]string{"source": "bedolaga", "file": "backup-other"}, core.ErrConfirmGone},
		{"путь вместо имени", e.c, map[string]string{"source": "bedolaga", "file": "../w.db"}, core.ErrConfirmGone},
		{"не объект", e.c, "строка", nil},
		{"без хранилища", plain.c, map[string]string{"source": "bedolaga", "file": "backup-1"}, core.ErrInvalid},
	}
	for _, c := range cases {
		id, err := c.c.RequestAction(ctx, core.AsActor(owner), "import_bot", c.payload)
		if err != nil {
			t.Fatal(err)
		}
		err = c.c.AnswerConfirm(ctx, id.ID, owner, true)
		if err == nil || (c.want != nil && !errors.Is(err, c.want)) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if _, ok := fb.files["backup-other"]; !ok {
		t.Fatal("чужая заявка убрала файл")
	}
}
