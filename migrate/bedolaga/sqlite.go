package bedolaga

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/32-Enterprise/worker/migrate/pgdump"
	_ "modernc.org/sqlite"
)

// uriPath экранирует путь, как store: «?» начал бы настройки, «#» обрезал бы путь, «%» начал бы код символа.
var uriPath = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

// readSQLite читает database.sqlite Bedolaga только на чтение. Файл должен быть своей копией (SaveTemp): immutable
// не создаёт рядом -wal и -shm и не ждёт блокировок. Таблицы читаются, только если это таблицы, а не
// представления: чужая база не должна запускать у нас свои запросы. trusted_schema выключает функции из схемы.
func readSQLite(path string, maxRows int, bl *builder) (err error) {
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path)+"?mode=ro&immutable=1&_pragma=trusted_schema(0)")
	if err != nil {
		return fmt.Errorf("database.sqlite: %w", err)
	}
	defer db.Close()
	for _, t := range tables {
		var n int
		err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", t).Scan(&n)
		if err != nil {
			return fmt.Errorf("database.sqlite: не база SQLite или повреждена: %w", err)
		}
		if n == 0 {
			continue
		}
		if err := readTable(db, t, maxRows, bl); err != nil {
			return err
		}
	}
	return nil
}

// readTable читает таблицу из списка tables целиком по строке. Имя таблицы только из кода.
func readTable(db *sql.DB, table string, maxRows int, bl *builder) error {
	rows, err := db.Query(`SELECT * FROM "` + table + `"`)
	if err != nil {
		return fmt.Errorf("database.sqlite: таблица %s: %w", table, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("database.sqlite: таблица %s: %w", table, err)
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for n := 1; rows.Next(); n++ {
		if n > maxRows {
			return fmt.Errorf("%w: таблица %s, предел %d", pgdump.ErrTooManyRows, table, maxRows)
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("database.sqlite: таблица %s, строка %d: %w", table, n, err)
		}
		m := make(map[string]any, len(cols))
		for i, c := range cols {
			m[c] = vals[i]
		}
		bl.add(table, m)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("database.sqlite: таблица %s: %w", table, err)
	}
	return nil
}
