package core_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/store"
)

// newStore отдаёт хранилище ядра по WORKER_CORE_STORE: пусто или mem это фейк в памяти, sqlite это настоящая
// база во временной папке теста. make check гоняет тесты ядра на обоих. Внутри sweep хранилище умеет падать.
func newStore(t testing.TB) coretest.Inspect {
	t.Helper()
	st := baseStore(t)
	if f, ok := faults.Load(t); ok {
		return faultStore{Inspect: st, f: f.(*fault)}
	}
	return st
}

func baseStore(t testing.TB) coretest.Inspect {
	t.Helper()
	switch v := os.Getenv("WORKER_CORE_STORE"); v {
	case "", "mem":
		return coretest.NewStore()
	case "sqlite":
		db, err := store.Open(filepath.Join(t.TempDir(), "core.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		cs := store.NewCoreStore(db)
		return &sqliteStore{CoreStore: cs, in: store.NewInspector(cs), t: t}
	default:
		t.Fatalf("WORKER_CORE_STORE=%q: ждали mem или sqlite", v)
		return nil
	}
}

// sqliteStore это хранилище SQLite с проверками тестов: ошибка базы в проверке роняет тест.
type sqliteStore struct {
	*store.CoreStore
	in *store.Inspector
	t  testing.TB
}

// check роняет тест на ошибке базы в проверке.
func (s *sqliteStore) check(err error) {
	s.t.Helper()
	if err != nil {
		s.t.Fatal(err)
	}
}

var bg = context.Background()

func (s *sqliteStore) Audit() []core.AuditEntry {
	v, err := s.in.Audit(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) Tasks() []core.Task {
	v, err := s.in.Tasks(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) Pending(kind string) int {
	v, err := s.in.Pending(bg, kind)
	s.check(err)
	return v
}

func (s *sqliteStore) Payment(id int64) core.Payment {
	v, err := s.in.Payment(bg, id)
	s.check(err)
	return v
}

func (s *sqliteStore) AllPayments() []core.Payment {
	v, err := s.in.AllPayments(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) AllLedger() []core.LedgerEntry {
	v, err := s.in.AllLedger(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) CampaignOf(userID int64) int64 {
	v, err := s.in.CampaignOf(bg, userID)
	s.check(err)
	return v
}

func (s *sqliteStore) Connected(userID int64) time.Time {
	v, err := s.in.Connected(bg, userID)
	s.check(err)
	return v
}

func (s *sqliteStore) AccountLinks() []core.AccountLink {
	v, err := s.in.AccountLinks(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) Fingerprint() string {
	v, err := s.in.Fingerprint(bg)
	s.check(err)
	return v
}

func (s *sqliteStore) StoredSetting(key string) (string, bool) {
	v, ok, err := s.in.StoredSetting(bg, key)
	s.check(err)
	return v, ok
}

func (s *sqliteStore) StoredText(key, lang string) (string, bool) {
	v, ok, err := s.in.StoredText(bg, key, lang)
	s.check(err)
	return v, ok
}

func (s *sqliteStore) DropTasks()                   { s.check(s.in.DropTasks(bg)) }
func (s *sqliteStore) SetUser(u core.User)          { s.check(s.in.SetUser(bg, u)) }
func (s *sqliteStore) SetSub(sub core.Subscription) { s.check(s.in.SetSub(bg, sub)) }
func (s *sqliteStore) DeleteTariff(id int64)        { s.check(s.in.DeleteTariff(bg, id)) }
