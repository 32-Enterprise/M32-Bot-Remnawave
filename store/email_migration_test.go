package store

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// subsetFS отдаёт миграции только до номера upTo включительно.
func subsetFS(t *testing.T, upTo int) fs.FS {
	t.Helper()
	files, err := migrationFiles(migrationsFS)
	if err != nil {
		t.Fatal(err)
	}
	out := fstest.MapFS{}
	for _, f := range files {
		if f.num <= upTo {
			body, err := fs.ReadFile(migrationsFS, f.path)
			if err != nil {
				t.Fatal(err)
			}
			out[f.path] = &fstest.MapFile{Data: body}
		}
	}
	return out
}

// Миграция 011 на базе с данными: абоненты, подписки и деньги целы, tg_id допускает NULL, непустой остаётся уникальным.
func TestEmailMigrationKeepsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw := rawDBAt(t, path)
	if err := migrate(raw, subsetFS(t, 9)); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (id, tg_id, username, ref_code, balance, created_at) VALUES (1, 111, 'ivan', 'r1', 500, 10)`,
		`INSERT INTO users (id, tg_id, ref_code, created_at, referrer_id) VALUES (2, 222, 'r2', 11, 1)`,
		`INSERT INTO ledger (user_id, amount, reason, created_at) VALUES (1, 500, 'topup', 10)`,
		`INSERT INTO subscriptions (user_id, period_days, price, expires_at, created_at, updated_at) VALUES (1, 30, 0, 99, 10, 10)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var tg, bal, subs int64
	if err := db.R.QueryRow("SELECT tg_id, balance FROM users WHERE id = 1").Scan(&tg, &bal); err != nil || tg != 111 || bal != 500 {
		t.Fatalf("абонент испортился: tg=%d balance=%d (%v)", tg, bal, err)
	}
	if err := db.R.QueryRow("SELECT COUNT(*) FROM subscriptions WHERE user_id = 1").Scan(&subs); err != nil || subs != 1 {
		t.Fatalf("подписка пропала (%v)", err)
	}
	var ref int64
	if err := db.R.QueryRow("SELECT referrer_id FROM users WHERE id = 2").Scan(&ref); err != nil || ref != 1 {
		t.Fatalf("ссылка на пригласившего испортилась (%v)", err)
	}
	var check string
	if err := db.R.QueryRow("PRAGMA integrity_check").Scan(&check); err != nil || check != "ok" {
		t.Fatalf("integrity_check: %q (%v)", check, err)
	}
	if rows, err := db.R.Query("PRAGMA foreign_key_check"); err != nil || rows.Next() {
		t.Fatalf("нарушены ссылки (%v)", err)
	}

	ins := func(tgID any, ref string) error {
		_, err := db.W.Exec("INSERT INTO users (tg_id, ref_code, created_at) VALUES (?, ?, 0)", tgID, ref)
		return err
	}
	if err := ins(nil, "n1"); err != nil {
		t.Fatalf("абонент без Telegram: %v", err)
	}
	if err := ins(nil, "n2"); err != nil {
		t.Fatalf("второй абонент без Telegram: %v", err)
	}
	if err := ins(111, "n3"); err == nil {
		t.Fatal("повтор Telegram ID прошёл")
	}
	// Вторая база с той же правкой после повторного открытия: схема не откатилась.
	db.Close()
	db2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	if _, err := db2.W.Exec("INSERT INTO users (ref_code, created_at) VALUES ('n4', 0)"); err != nil {
		t.Fatalf("после переоткрытия: %v", err)
	}
}

func TestEmailUniqueAmongNonEmpty(t *testing.T) {
	db := openTest(t)
	ins := func(ref string, email any) error {
		_, err := db.W.Exec("INSERT INTO users (ref_code, email, created_at) VALUES (?, ?, 0)", ref, email)
		return err
	}
	if err := ins("a", nil); err != nil {
		t.Fatal(err)
	}
	if err := ins("b", nil); err != nil {
		t.Fatalf("два абонента без почты: %v", err)
	}
	if err := ins("c", "x@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := ins("d", "x@example.com"); err == nil {
		t.Fatal("повтор почты прошёл")
	}
}

// Другие пробелы в определении users: правка не находит текст, миграция падает понятной ошибкой и откатывается.
func TestEmailMigrationFailsLoudlyOnDifferentDefinition(t *testing.T) {
	path := filepath.Join(t.TempDir(), "odd.db")
	raw := rawDBAt(t, path)
	defer raw.Close()
	fsys := subsetFS(t, 11).(fstest.MapFS)
	init := fsys["migrations/001_init.sql"]
	init.Data = []byte(strings.Replace(string(init.Data), "tg_id       INTEGER NOT NULL UNIQUE", "tg_id INTEGER NOT NULL UNIQUE", 1))
	err := migrate(raw, fsys)
	if err == nil || !strings.Contains(err.Error(), "NOT NULL") || !strings.Contains(err.Error(), "011_email.sql") {
		t.Fatalf("ждали понятную ошибку про 011, получили %v", err)
	}
	var v int
	if err := raw.QueryRow("PRAGMA user_version").Scan(&v); err != nil || v != 10 {
		t.Fatalf("версия после отката %d (%v), ждали 10", v, err)
	}
	var n int
	if err := raw.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name = 'email_codes'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("таблицы миграции остались после отката (%v)", err)
	}
}

// Метка правки схемы действует только в первой строке: в комментарии ниже она ничего не включает.
func TestSchemaEditMarkOnlyOnFirstLine(t *testing.T) {
	raw := rawDBAt(t, filepath.Join(t.TempDir(), "mark.db"))
	defer raw.Close()
	fsys := fstest.MapFS{"migrations/001_a.sql": {Data: []byte("-- обычная миграция\n-- worker:edit-schema\nCREATE TABLE t (id INTEGER) STRICT;\n")}}
	if err := migrate(raw, fsys); err != nil {
		t.Fatal(err)
	}
	var w int
	if err := raw.QueryRow("PRAGMA writable_schema").Scan(&w); err != nil || w != 0 {
		t.Fatalf("writable_schema включён меткой не в первой строке: %d (%v)", w, err)
	}
}

// Пропуск: база ушла на версию 11 мимо миграции 10, потом файл 10 появился в коде. Старт останавливается понятной ошибкой.
func TestMigrationGapIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gap.db")
	raw := rawDBAt(t, path)
	defer raw.Close()
	withGap := fstest.MapFS{}
	all := subsetFS(t, 11).(fstest.MapFS)
	for p, f := range all {
		if !strings.Contains(p, "010_") {
			withGap[p] = f
		}
	}
	if err := migrate(raw, withGap); err != nil {
		t.Fatal(err)
	}
	full := subsetFS(t, 11).(fstest.MapFS)
	full["migrations/010_recurring.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE recurring_probe (id INTEGER) STRICT;\n")}
	err := migrate(raw, full)
	if !errors.Is(err, ErrMigrationGap) || !strings.Contains(err.Error(), "010_recurring.sql") {
		t.Fatalf("ждали ErrMigrationGap про 010, получили %v", err)
	}
	// Без пропуска повторный запуск ничего не меняет.
	if err := migrate(raw, withGap); err != nil {
		t.Fatalf("повторный запуск: %v", err)
	}
}
