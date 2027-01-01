package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// txAt открывает базу в файле file, выполняет fn в транзакции и закрывает базу.
func txAt(t *testing.T, file string, fn func(core.Tx) error) {
	t.Helper()
	db, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := NewCoreStore(db).Tx(context.Background(), fn); err != nil {
		t.Fatal(err)
	}
}

// paymentAt создаёт платёж абонента uid в базе в файле file и отдаёт его номер.
func paymentAt(t *testing.T, file string, uid int64) int64 {
	t.Helper()
	var id int64
	txAt(t, file, func(tx core.Tx) error {
		var err error
		id, err = tx.CreatePayment(core.Payment{UserID: uid, Gateway: "fake", Amount: 30000, ExtAmount: 30000,
			Status: core.PayPending, CreatedAt: tNow})
		return err
	})
	return id
}

func userAt(t *testing.T, file string) int64 {
	t.Helper()
	var id int64
	txAt(t, file, func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{TgID: 1001, Username: "ivan", Lang: "ru", CreatedAt: tNow})
		return err
	})
	return id
}

// Граница номеров платежей: новый платёж получает номер выше неё, граница не опускается, наибольший выданный номер
// читается из файла.
func TestPaymentIDFloor(t *testing.T) {
	file := filepath.Join(t.TempDir(), "w.db")
	uid := userAt(t, file)
	if id := paymentAt(t, file, uid); id != 1 {
		t.Fatalf("первый платёж %d", id)
	}
	if err := RaisePaymentIDs(file, 5000); err != nil {
		t.Fatal(err)
	}
	if err := RaisePaymentIDs(file, 10); err != nil {
		t.Fatal(err)
	}
	if top, err := TopPaymentID(file); err != nil || top != 5000 {
		t.Fatalf("наибольший номер %d (%v), ждали границу 5000", top, err)
	}
	if id := paymentAt(t, file, uid); id != 5001 {
		t.Fatalf("платёж после границы 5000: %d", id)
	}
	if top, err := TopPaymentID(file); err != nil || top != 5001 {
		t.Fatalf("наибольший номер %d (%v), ждали 5001", top, err)
	}
}

// База до миграции границы (бэкап прежней версии): наибольший номер читается без таблицы границы, граница создаётся,
// миграции потом проходят поверх неё.
func TestPaymentIDFloorBeforeMigration(t *testing.T) {
	const num = 23
	body, err := migrationsFS.ReadFile("migrations/023_payment_id_floor.sql")
	if err != nil || !strings.Contains(string(body), paymentFloorTable) {
		t.Fatalf("таблица границы в миграции и в коде разная (%v)", err)
	}
	file := filepath.Join(t.TempDir(), "w.db")
	raw := rawDBAt(t, file)
	if err := migrate(raw, subsetFS(t, num-1)); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (id, tg_id, username, ref_code, created_at) VALUES (1, 111, 'ivan', 'r1', 10)`,
		`INSERT INTO payments (id, user_id, gateway, amount, status, created_at) VALUES (40, 1, 'fake', 30000, 'paid', 10)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()
	if top, err := TopPaymentID(file); err != nil || top != 40 {
		t.Fatalf("наибольший номер %d (%v), ждали 40", top, err)
	}
	if err := RaisePaymentIDs(file, 700); err != nil {
		t.Fatal(err)
	}
	if id := paymentAt(t, file, 1); id != 701 {
		t.Fatalf("платёж после границы 700: %d", id)
	}
	if v, err := UserVersion(file); err != nil || v < num {
		t.Fatalf("версия схемы %d (%v), ждали не ниже %d", v, err, num)
	}
}

// Миграция 023 ставит на проверку ждущий платёж, о сумме которого админам уже писали. Остальные платежи не меняются.
func TestPaymentReviewMigration(t *testing.T) {
	file := filepath.Join(t.TempDir(), "w.db")
	raw := rawDBAt(t, file)
	if err := migrate(raw, subsetFS(t, 22)); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO users (id, tg_id, username, ref_code, created_at) VALUES (1, 111, 'ivan', 'r1', 10)`,
		`INSERT INTO payments (id, user_id, gateway, amount, status, created_at) VALUES
			(40, 1, 'fake', 30000, 'pending', 10), (41, 1, 'fake', 30000, 'pending', 10), (42, 1, 'fake', 30000, 'paid', 10)`,
		`INSERT INTO notices (user_id, kind, ref, sent_at) VALUES (1, 'amount_mismatch', '40', 11), (1, 'amount_mismatch', '42', 11)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()
	txAt(t, file, func(tx core.Tx) error {
		for id, want := range map[int64]core.PayStatus{40: core.PayReview, 41: core.PayPending, 42: core.PayPaid} {
			if p, err := tx.Payment(id); err != nil || p.Status != want {
				t.Errorf("платёж %d: %s (%v), ждали %s", id, p.Status, err, want)
			}
		}
		return nil
	})
}
