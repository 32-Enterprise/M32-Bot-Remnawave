package backup

import (
	"os"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/store"
)

// newPayment создаёт платёж абонента uid и отдаёт его номер.
func newPayment(t *testing.T, db *store.DB, uid int64) int64 {
	t.Helper()
	var id int64
	err := store.NewCoreStore(db).Tx(t.Context(), func(tx core.Tx) error {
		var err error
		id, err = tx.CreatePayment(core.Payment{UserID: uid, Gateway: "fake", Amount: 30000, ExtAmount: 30000,
			Status: core.PayPending, CreatedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func newUser(t *testing.T, db *store.DB) int64 {
	t.Helper()
	var id int64
	err := store.NewCoreStore(db).Tx(t.Context(), func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{TgID: 1001, Username: "ivan", Lang: "ru", CreatedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Платежи, созданные после бэкапа, кассы уже знают по номерам: после восстановления новый платёж получает номер
// выше наибольшего в заменяемой базе.
func TestRestorePaymentIDsAboveReplaced(t *testing.T) {
	now := t0
	s, db := newService(t, &now)
	uid := newUser(t, db)
	newPayment(t, db, uid)
	path, err := s.Create(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	newPayment(t, db, uid)
	top := newPayment(t, db, uid)
	dbPath := dbFile(t, db)
	db.Close()

	if _, err := Restore(dbPath, path, s.Secret, now); err != nil {
		t.Fatal(err)
	}
	restored, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if id := newPayment(t, restored, uid); id != top+paymentIDGap+1 {
		t.Fatalf("после восстановления платёж %d, а в заменённой базе уже был %d", id, top)
	}
}

// Заменяемой базы нет: номера идут выше номеров бэкапа с запасом на платежи, сделанные после него.
func TestRestorePaymentIDsWithoutReplaced(t *testing.T) {
	now := t0
	s, db := newService(t, &now)
	uid := newUser(t, db)
	top := newPayment(t, db, uid)
	path, err := s.Create(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	dbPath := dbFile(t, db)
	db.Close()
	for _, suf := range suffixes {
		_ = os.Remove(dbPath + suf)
	}

	if _, err := Restore(dbPath, path, s.Secret, now); err != nil {
		t.Fatal(err)
	}
	restored, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if id := newPayment(t, restored, uid); id != top+paymentIDGap+1 {
		t.Fatalf("после восстановления платёж %d, в бэкапе последний %d: запаса нет", id, top)
	}
}
