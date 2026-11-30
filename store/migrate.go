package store

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// ErrSchemaNewer значит, что база создана более новой версией Worker: эта сборка её не откроет, чтобы не работать
// на схеме, которой не знает. Обновите бинарник или восстановите базу из бэкапа до обновления.
var ErrSchemaNewer = errors.New("база создана более новой версией worker")

// UserVersion отдаёт версию схемы базы из файла, ничего не меняя (миграции не запускаются).
func UserVersion(path string) (int, error) {
	if _, err := os.Stat(path); err != nil {
		return 0, err
	}
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path)+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var v int
	if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return 0, err
	}
	return v, nil
}

// migrate применяет миграции из папки migrations по порядку номеров.
// Номер последней применённой хранится в PRAGMA user_version, поэтому каждая применяется один раз.
// Каждая миграция идёт в своей транзакции вместе со сменой номера.
func migrate(db *sql.DB, fsys fs.FS) error {
	files, err := migrationFiles(fsys)
	if err != nil {
		return err
	}

	var current int
	if err := db.QueryRow("PRAGMA user_version").Scan(&current); err != nil {
		return err
	}

	if n := len(files); n > 0 && current > files[n-1].num {
		return fmt.Errorf("%w: версия схемы базы %d, эта сборка знает до %d", ErrSchemaNewer, current, files[n-1].num)
	}

	applied, err := appliedMigrations(db, current)
	if err != nil {
		return err
	}
	// Файл с номером меньше версии базы, который не применялся, значит, что база пошла дальше мимо него (например,
	// миграцию с этим номером добавили в код позже). Молча пропускать его нельзя: схема окажется неполной.
	for _, f := range files {
		if f.num <= current && !applied[f.num] {
			return fmt.Errorf("%w: миграция %s не применена, а база уже на версии %d; восстановите базу из бэкапа до обновления или обратитесь к разработчикам", ErrMigrationGap, f.path, current)
		}
	}
	for _, f := range files {
		if f.num <= current {
			continue
		}
		body, err := fs.ReadFile(fsys, f.path)
		if err != nil {
			return err
		}
		if err := applyMigration(db, f.num, string(body)); err != nil {
			return fmt.Errorf("%s: %w", f.path, err)
		}
	}
	return nil
}

// ErrMigrationGap значит, что в базе пропущена миграция: версия схемы выше её номера, а применена она не была.
var ErrMigrationGap = errors.New("в базе пропущена миграция")

// appliedMigrations читает, какие миграции применены. Таблицу ведёт сам migrate. У базы, созданной до неё, применёнными
// считаются все номера до текущей версии: прошлое проверить нельзя, дальше пропуск не пройдёт молча.
func appliedMigrations(db *sql.DB, current int) (map[int]bool, error) {
	var exists int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'").Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		if _, err := db.Exec("CREATE TABLE schema_migrations (num INTEGER PRIMARY KEY) STRICT"); err != nil {
			return nil, err
		}
		for n := 1; n <= current; n++ {
			if _, err := db.Exec("INSERT INTO schema_migrations (num) VALUES (?)", n); err != nil {
				return nil, err
			}
		}
	}
	rows, err := db.Query("SELECT num FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

// schemaEditMark в файле миграции говорит, что она правит sqlite_master напрямую (снять NOT NULL с колонки).
// SQLite разрешает это при writable_schema, если после правки поднять schema_version, а данные остаются прежними.
// Метка ищется только в первой строке файла: упоминание в комментарии ниже или в тексте запроса её не включает.
const schemaEditMark = "-- worker:edit-schema"

func applyMigration(db *sql.DB, num int, body string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	first, _, _ := strings.Cut(body, "\n")
	edit := strings.TrimSpace(first) == schemaEditMark
	if edit {
		if _, err := tx.Exec("PRAGMA writable_schema = ON"); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(body); err != nil {
		return err
	}
	if edit {
		if err := bumpSchemaVersion(tx); err != nil {
			return err
		}
		if err := verifySchemaEdit(tx); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("INSERT INTO schema_migrations (num) VALUES (?)", num); err != nil {
		return err
	}
	// PRAGMA не принимает параметры, поэтому число подставляем само. Это наше число, не ввод пользователя.
	if _, err := tx.Exec("PRAGMA user_version = " + strconv.Itoa(num)); err != nil {
		return err
	}
	return tx.Commit()
}

// verifySchemaEdit проверяет итог правки схемы в той же транзакции: tg_id в users допускает NULL (замена текста
// определения нашла то, что искала, а не промолчала) и база целая. Иначе ошибка и откат миграции.
func verifySchemaEdit(tx *sql.Tx) error {
	rows, err := tx.Query("PRAGMA table_info(users)")
	if err != nil {
		return err
	}
	found, notNull := false, true
	for rows.Next() {
		var cid, nn, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &nn, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "tg_id" {
			found, notNull = true, nn != 0
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if !found || notNull {
		return errors.New("правка схемы не сняла NOT NULL с users.tg_id: определение таблицы users отличается от ожидаемого, миграция отменена")
	}
	var res string
	if err := tx.QueryRow("PRAGMA integrity_check").Scan(&res); err != nil {
		return err
	}
	if res != "ok" {
		return fmt.Errorf("после правки схемы проверка целостности: %s", res)
	}
	return nil
}

// bumpSchemaVersion поднимает счётчик схемы, чтобы все соединения перечитали правку, и выключает writable_schema.
func bumpSchemaVersion(tx *sql.Tx) error {
	var v int
	if err := tx.QueryRow("PRAGMA schema_version").Scan(&v); err != nil {
		return err
	}
	if _, err := tx.Exec("PRAGMA schema_version = " + strconv.Itoa(v+1)); err != nil {
		return err
	}
	_, err := tx.Exec("PRAGMA writable_schema = OFF")
	return err
}

type migrationFile struct {
	num  int
	path string
}

// migrationFiles находит файлы вида 001_name.sql и сортирует их по номеру. Повтор номера это ошибка.
func migrationFiles(fsys fs.FS) ([]migrationFile, error) {
	paths, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		return nil, err
	}
	var files []migrationFile
	seen := map[int]string{}
	for _, p := range paths {
		prefix, _, _ := strings.Cut(path.Base(p), "_")
		num, err := strconv.Atoi(prefix)
		if err != nil || num <= 0 {
			return nil, fmt.Errorf("%s: имя должно начинаться с номера, например 001_init.sql", p)
		}
		if other, ok := seen[num]; ok {
			return nil, fmt.Errorf("номер %d повторяется: %s и %s", num, other, p)
		}
		seen[num] = p
		files = append(files, migrationFile{num: num, path: p})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].num < files[j].num })
	return files, nil
}
