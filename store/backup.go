package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
)

// VacuumInto пишет согласованную копию базы в новый файл, не останавливая работу: файл path не должен существовать.
func (db *DB) VacuumInto(ctx context.Context, path string) error {
	_, err := db.W.ExecContext(ctx, "VACUUM INTO ?", path)
	return err
}

// CheckFile проверяет файл базы: он открывается, проходит PRAGMA integrity_check и это база Worker
// (миграции применены). Файл открывается только на чтение и не меняется.
func CheckFile(path string) error {
	q := url.Values{}
	q.Set("mode", "ro")
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path)+"?"+q.Encode())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	rows, err := db.Query("PRAGMA integrity_check")
	if err != nil {
		return fmt.Errorf("файл не открывается как база: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return err
		}
		if line != "ok" {
			return errors.New("база повреждена: " + line)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 0 {
		return errors.New("это не база Worker: миграции не применены")
	}
	return nil
}

// paymentFloorTable создаёт таблицу границы номеров платежей, как миграция 023: её зовёт RaisePaymentIDs для базы,
// в которой этой миграции ещё не было. Совпадение запросов проверяет тест.
const paymentFloorTable = `CREATE TABLE IF NOT EXISTS payment_id_floor (
    id    INTEGER PRIMARY KEY CHECK (id = 1),
    floor INTEGER NOT NULL
) STRICT;`

// TopPaymentID отдаёт наибольший номер платежа, который выдала база в файле path: наибольший из платежей или граница
// номеров, если она выше. Файл открывается только на чтение и не меняется.
func TopPaymentID(path string) (int64, error) {
	q := url.Values{}
	q.Set("mode", "ro")
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path)+"?"+q.Encode())
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var top, floors int64
	if err := db.QueryRow("SELECT COALESCE(MAX(id), 0) FROM payments").Scan(&top); err != nil {
		return 0, err
	}
	// В базе прежней версии, до миграции с границей, таблицы границы нет.
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'payment_id_floor'").Scan(&floors); err != nil {
		return 0, err
	}
	if floors == 0 {
		return top, nil
	}
	var floor int64
	if err := db.QueryRow("SELECT COALESCE(MAX(floor), 0) FROM payment_id_floor").Scan(&floor); err != nil {
		return 0, err
	}
	return max(top, floor), nil
}

// RaisePaymentIDs поднимает границу номеров платежей в базе path до floor: следующий платёж получит номер выше неё.
// Граница не опускается. Миграции не запускаются: в базе до миграции с границей создаётся только её таблица.
// Журнал в режиме DELETE, чтобы после закрытия всё было в самом файле: его потом переносят одного, без -wal.
func RaisePaymentIDs(path string, floor int64) error {
	q := url.Values{}
	q.Add("_pragma", "journal_mode(DELETE)")
	q.Add("_pragma", "busy_timeout(5000)")
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path)+"?"+q.Encode())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(paymentFloorTable); err != nil {
		return err
	}
	if _, err := db.Exec("INSERT INTO payment_id_floor (id, floor) VALUES (1, ?1) ON CONFLICT (id) DO UPDATE SET floor = MAX(floor, ?1)", floor); err != nil {
		return err
	}
	return db.Close()
}
