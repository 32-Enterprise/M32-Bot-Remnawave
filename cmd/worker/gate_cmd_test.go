package main

import (
	"bytes"
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
)

// gateLinkIn достаёт ссылку ворот из вывода команды.
func gateLinkIn(t *testing.T, out string) string {
	t.Helper()
	for _, f := range strings.Fields(out) {
		if strings.HasPrefix(f, "https://bot.example.com/admin/g/") {
			return f
		}
	}
	t.Fatalf("в выводе нет ссылки ворот: %d строк", strings.Count(out, "\n"))
	return ""
}

// hideGate прячет секрет ссылок ворот в выводе: тест не печатает пропуск в админку даже при падении.
func hideGate(out string) string {
	return gateSecretRe.ReplaceAllString(out, "/admin/g/***")
}

var gateSecretRe = regexp.MustCompile(`/admin/g/\S+`)

// gateState открывает базу так, как её откроет служба, и говорит, пускает ли админка без куки и пускает ли кука
// из ссылки link.
func gateState(t *testing.T, env Env, link string) (open, linkWorks bool) {
	t.Helper()
	db, err := store.Open(env.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg, err := settings.New(store.NewSettingsStore(db), env.SecretKey, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: env.OwnerID})
	_, secret, _ := strings.Cut(link, "/admin/g/")
	cookie, ok := c.AdminGateEnter(secret)
	return c.AdminGatePass(""), ok && c.AdminGatePass(cookie)
}

// Потерял ссылку: на сервере без сети и без бота (адреса Telegram и панели не отвечают) команды печатают ссылку,
// меняют секрет и выключают ворота. Всё пишется в журнал.
func TestAdminGateCommands(t *testing.T) {
	env := Env{DBPath: filepath.Join(t.TempDir(), "w.db"), SecretKey: settings.NewKey(), OwnerID: 1,
		PublicURL: "https://bot.example.com", TelegramURL: "http://127.0.0.1:1", PanelURL: "http://127.0.0.1:1"}
	run := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := command(env, args, nil, &out); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out.String()
	}

	first := gateLinkIn(t, run("admin", "link"))
	if again := gateLinkIn(t, run("admin", "link")); again != first {
		t.Fatal("повторная ссылка другая")
	}
	if open, works := gateState(t, env, first); open || !works {
		t.Fatalf("после link: открыто без куки %v, ссылка пускает %v", open, works)
	}

	fresh := gateLinkIn(t, run("admin", "gate", "rotate"))
	if fresh == first {
		t.Fatal("rotate не сменил ссылку")
	}
	if _, works := gateState(t, env, first); works {
		t.Fatal("старая ссылка пускает после rotate")
	}
	if _, works := gateState(t, env, fresh); !works {
		t.Fatal("новая ссылка не пускает")
	}

	out := run("admin", "gate", "off")
	if !strings.Contains(out, "https://bot.example.com/admin/") || strings.Contains(out, "/admin/g/") {
		t.Fatalf("вывод off: %q", hideGate(out))
	}
	if open, _ := gateState(t, env, ""); !open {
		t.Fatal("после off админка закрыта")
	}
	if out := run("admin", "link"); !strings.Contains(out, "https://bot.example.com/admin/") || strings.Contains(out, "/admin/g/") {
		t.Fatalf("link при выключенных воротах: %q", hideGate(out))
	}

	db, err := store.Open(env.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg, _ := settings.New(store.NewSettingsStore(db), env.SecretKey, time.Now)
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: env.OwnerID})
	page, err := c.Audit(context.Background(), c.ConsoleActor(), core.AuditFilter{}, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range page.Items {
		got = append(got, a.Action)
	}
	for _, want := range []string{"admin.gate.create", "admin.gate.rotate", "admin.gate.off"} {
		if !strings.Contains(strings.Join(got, ","), want) {
			t.Errorf("в журнале нет %s: %v", want, got)
		}
	}
}
