package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/migrate/migratetest"
	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
)

func botEnv(t *testing.T) (Env, *paneltest.Panel) {
	t.Helper()
	p := paneltest.New(t, paneltest.V2)
	env := Env{DBPath: filepath.Join(t.TempDir(), "w.db"), SecretKey: settings.NewKey(), OwnerID: 1,
		PanelURL: p.URL(), PanelToken: paneltest.Token}
	subsIn(t, env) // база уже есть, как у работавшего бота
	return env, p
}

// Пробный прогон печатает отчёт и ничего не пишет, --apply переносит, повтор ничего не удваивает.
func TestImportBotCommand(t *testing.T) {
	env, p := botEnv(t)
	uuid := p.Add(paneltest.User{Username: "ivan", Status: "ACTIVE", ExpireAt: time.Now().AddDate(1, 0, 0), TrafficMax: 100 << 30, Strategy: "NO_RESET"})
	path := migratetest.File(t, "backup_20261201.tar.gz", migratetest.Bedolaga(t, uuid))

	var out bytes.Buffer
	if err := command(env, []string{"import", "bot", "bedolaga", path}, nil, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Пробный прогон переезда из bedolaga", "новых 2", "Балансов: 1 на 150,50 ₽", "Подписок: 1",
		"Связей «кто привёл»: 1", "Промокодов: 1", "Банов: 1", "удалён в боте: 1", "абонент 2: удалён в боте",
		"Предупреждения разбора: 1", "promocodes 21:", "--apply"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("в отчёте нет %q:\n%s", want, out.String())
		}
	}
	if subs := subsIn(t, env); subs != 0 {
		t.Fatalf("пробный прогон записал %d подписок", subs)
	}

	out.Reset()
	if err := command(env, []string{"import", "bot", "bedolaga", path, "--apply"}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); !strings.Contains(s, "Переезд из bedolaga записан") || !strings.Contains(s, "новых 2") {
		t.Fatalf("отчёт записи: %s", s)
	}
	db, err := store.Open(env.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	u, err := store.NewCoreStore(db).UserByTg(context.Background(), 7001)
	db.Close()
	if err != nil || u.Balance != 15050 {
		t.Fatalf("абонент после переезда: %+v %v", u, err)
	}
	if subsIn(t, env) != 1 {
		t.Fatal("подписка не перенесена")
	}

	out.Reset()
	if err := command(env, []string{"import", "bot", "bedolaga", "--apply", path}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); !strings.Contains(s, "новых 0") || !strings.Contains(s, "уже перенесён: ") {
		t.Fatalf("повтор: %s", s)
	}
}

func TestImportBotCommandRemnashop(t *testing.T) {
	env, p := botEnv(t)
	uuid := p.Add(paneltest.User{Username: "anna", Status: "ACTIVE", ExpireAt: time.Now().AddDate(1, 0, 0), Strategy: "NO_RESET"})
	path := migratetest.File(t, "db_backup_1.sql", migratetest.Remnashop(uuid))
	var out bytes.Buffer
	if err := command(env, []string{"import", "bot", "remnashop", path}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); !strings.Contains(s, "Пробный прогон переезда из remnashop") || !strings.Contains(s, "Подписок: 1") ||
		!strings.Contains(s, "баллы") {
		t.Fatalf("отчёт: %s", s)
	}
}

func TestImportBotCommandErrors(t *testing.T) {
	env, _ := botEnv(t)
	good := migratetest.File(t, "db_backup_1.sql", migratetest.Remnashop("6ba7b810-9dad-11d1-80b4-00c04fd430c8"))
	broken := migratetest.File(t, "backup.tar.gz", []byte("\x1f\x8bне архив"))
	big := migratetest.File(t, "big.sql", bytes.Repeat([]byte("-- комментарий\n"), 100_000))
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"без файла", []string{"import", "bot", "bedolaga"}, "запуск: worker import bot"},
		{"лишний аргумент", []string{"import", "bot", "bedolaga", good, "ещё"}, "запуск: worker import bot"},
		{"неизвестный флаг", []string{"import", "bot", "bedolaga", good, "--force"}, "запуск: worker import bot"},
		{"предел без числа", []string{"import", "bot", "bedolaga", good, "--max-mb"}, "запуск: worker import bot"},
		{"предел не число", []string{"import", "bot", "bedolaga", good, "--max-mb", "x"}, "запуск: worker import bot"},
		{"предел ноль", []string{"import", "bot", "bedolaga", good, "--max-mb", "0"}, "запуск: worker import bot"},
		{"неизвестный бот", []string{"import", "bot", "jolymmiles", good}, "неизвестный бот"},
		{"битый архив", []string{"import", "bot", "bedolaga", broken}, "бэкап не прочитан"},
		{"файл больше предела", []string{"import", "bot", "remnashop", big, "--max-mb", "1"}, "больше предела"},
		{"нет файла", []string{"import", "bot", "remnashop", filepath.Join(t.TempDir(), "нет.sql")}, "бэкап не прочитан"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := command(env, c.args, nil, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("ждали %q, получили %v", c.want, err)
			}
		})
	}
}

func TestImportBotNeedsExistingDBAndStoppedBot(t *testing.T) {
	path := migratetest.File(t, "db_backup_1.sql", migratetest.Remnashop("6ba7b810-9dad-11d1-80b4-00c04fd430c8"))
	env := Env{DBPath: filepath.Join(t.TempDir(), "typo.db"), SecretKey: settings.NewKey(), OwnerID: 1}
	if err := command(env, []string{"import", "bot", "remnashop", path}, nil, &bytes.Buffer{}); err == nil {
		t.Fatal("переезд в несуществующую базу прошёл")
	}
	unlock, err := lockDB(env.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if err := command(env, []string{"import", "bot", "remnashop", path, "--apply"}, nil, &bytes.Buffer{}); err != errLocked {
		t.Fatalf("переезд при работающем боте: %v", err)
	}
}
