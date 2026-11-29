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
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)")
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

// schemaEditMark в файле миграции говорит, что она правит sqlite_master напрямую (снять NOT NULL с колонки).
// SQLite разрешает это при writable_schema, если после правки поднять schema_version, а данные остаются прежними.
const schemaEditMark = "-- worker:edit-schema"

func applyMigration(db *sql.DB, num int, body string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	edit := strings.Contains(body, schemaEditMark)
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
	}
	// PRAGMA не принимает параметры, поэтому число подставляем само. Это наше число, не ввод пользователя.
	if _, err := tx.Exec("PRAGMA user_version = " + strconv.Itoa(num)); err != nil {
		return err
	}
	return tx.Commit()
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
