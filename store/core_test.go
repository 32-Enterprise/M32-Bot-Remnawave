package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

var tNow = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func newCoreStore(t *testing.T) (*CoreStore, int64) {
	t.Helper()
	s := NewCoreStore(openTest(t))
	var id int64
	err := s.Tx(context.Background(), func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{TgID: 1001, Username: "ivan", Lang: "ru", CreatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, id
}

func add(s *CoreStore, e core.LedgerEntry) error {
	return s.Tx(context.Background(), func(tx core.Tx) error {
		e.CreatedAt = tNow
		_, err := tx.AddLedger(e)
		return err
	})
}

func TestUserRoundTrip(t *testing.T) {
	s, id := newCoreStore(t)
	u, err := s.UserByTg(context.Background(), 1001)
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != id || u.Username != "ivan" || u.Lang != "ru" || !u.CreatedAt.Equal(tNow) || !u.BannedAt.IsZero() {
		t.Fatalf("абонент прочитан не так: %+v", u)
	}
	if _, err := s.User(context.Background(), 999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("ждали ErrNotFound, получили %v", err)
	}
}

func TestDuplicateTgID(t *testing.T) {
	s, _ := newCoreStore(t)
	err := s.Tx(context.Background(), func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{TgID: 1001, CreatedAt: tNow})
		return err
	})
	if !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("ждали ErrDuplicate, получили %v", err)
	}
}

func TestLedgerSumEqualsBalance(t *testing.T) {
	s, id := newCoreStore(t)
	for _, amount := range []int64{50000, -15000, 3333, 3333, 3333} {
		if err := add(s, core.LedgerEntry{UserID: id, Amount: amount, Reason: core.ReasonTopup}); err != nil {
			t.Fatal(err)
		}
	}
	var sum int64
	if err := s.db.R.QueryRow("SELECT SUM(amount) FROM ledger WHERE user_id = ?", id).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	u, err := s.User(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if sum != 44999 || u.Balance != sum {
		t.Fatalf("сумма истории %d, баланс %d, ждали 44999", sum, u.Balance)
	}
}

func TestLedgerDuplicateRef(t *testing.T) {
	s, id := newCoreStore(t)
	e := core.LedgerEntry{UserID: id, Amount: 30000, Reason: core.ReasonTopup, RefType: "payment", RefID: 7}
	if err := add(s, e); err != nil {
		t.Fatal(err)
	}
	if err := add(s, e); !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("ждали ErrDuplicate, получили %v", err)
	}
	if u, _ := s.User(context.Background(), id); u.Balance != 30000 {
		t.Fatalf("баланс %d, ждали 30000", u.Balance)
	}
}

func TestLedgerNegativeRollsBack(t *testing.T) {
	s, id := newCoreStore(t)
	if err := add(s, core.LedgerEntry{UserID: id, Amount: 1000, Reason: core.ReasonTopup}); err != nil {
		t.Fatal(err)
	}
	if err := add(s, core.LedgerEntry{UserID: id, Amount: -1500, Reason: core.ReasonBuy}); !errors.Is(err, core.ErrNotEnoughMoney) {
		t.Fatalf("ждали ErrNotEnoughMoney, получили %v", err)
	}
	var n int
	if err := s.db.R.QueryRow("SELECT COUNT(*) FROM ledger").Scan(&n); err != nil || n != 1 {
		t.Fatalf("строка списания осталась в истории: %d (%v)", n, err)
	}
}

func TestLedgerParallelSameRef(t *testing.T) {
	s, id := newCoreStore(t)
	e := core.LedgerEntry{UserID: id, Amount: 30000, Reason: core.ReasonTopup, RefType: "payment", RefID: 9}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { _ = add(s, e) })
	}
	wg.Wait()
	if u, _ := s.User(context.Background(), id); u.Balance != 30000 {
		t.Fatalf("20 одновременных зачислений одного платежа дали баланс %d, ждали 30000", u.Balance)
	}
}

func TestLedgerOrderAndFields(t *testing.T) {
	s, id := newCoreStore(t)
	if err := add(s, core.LedgerEntry{UserID: id, Amount: 10000, Reason: core.ReasonAdmin, AdminID: 42, Comment: "компенсация"}); err != nil {
		t.Fatal(err)
	}
	if err := add(s, core.LedgerEntry{UserID: id, Amount: -500, Reason: core.ReasonBuy}); err != nil {
		t.Fatal(err)
	}
	hist, err := s.Ledger(context.Background(), id, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 || hist[0].Amount != -500 || hist[1].AdminID != 42 || hist[1].Comment != "компенсация" {
		t.Fatalf("история прочитана не так: %+v", hist)
	}
}

func TestUserWithoutTelegramAndEmail(t *testing.T) {
	s, _ := newCoreStore(t)
	ctx := context.Background()
	var id int64
	err := s.Tx(ctx, func(tx core.Tx) error {
		var err error
		id, err = tx.CreateUser(core.User{Email: "a@example.com", EmailVerifiedAt: tNow, Lang: "ru", RefCode: "e1", CreatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.User(ctx, id)
	if err != nil || u.TgID != 0 || u.Email != "a@example.com" || !u.EmailVerifiedAt.Equal(tNow) {
		t.Fatalf("почтовый абонент прочитан не так: %+v (%v)", u, err)
	}
	if _, err := s.UserByTg(ctx, 0); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("Telegram ID 0 нашёл абонента: %v", err)
	}
	// Второй абонент без Telegram и без почты не мешает первому.
	err = s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{Lang: "ru", RefCode: "e2", CreatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatalf("второй абонент без Telegram: %v", err)
	}
	err = s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{Email: "a@example.com", RefCode: "e3", CreatedAt: tNow})
		return err
	})
	if !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("повтор почты: ждали ErrDuplicate, получили %v", err)
	}
	err = s.Tx(ctx, func(tx core.Tx) error {
		got, err := tx.UserByEmail("a@example.com")
		if err != nil || got.ID != id {
			t.Errorf("по почте: %+v (%v)", got, err)
		}
		if _, err := tx.UserByEmail(""); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("пустая почта нашла абонента: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestBroadcastSkipsUsersWithoutTelegram(t *testing.T) {
	s, _ := newCoreStore(t)
	ctx := context.Background()
	err := s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{Email: "b@example.com", Lang: "ru", RefCode: "e1", CreatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.SegmentCount(ctx, core.SegAll, tNow)
	if err != nil || n != 1 {
		t.Fatalf("в рассылке %d получателей, ждали 1 (%v)", n, err)
	}
}

func TestEmailCodesRoundTrip(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	var id1, id2 int64
	err := s.Tx(ctx, func(tx core.Tx) error {
		var err error
		if id1, err = tx.CreateEmailCode(core.EmailCode{Purpose: core.CodeLogin, Email: "a@example.com", Salt: []byte("salt1"), CreatedAt: tNow, ExpiresAt: tNow.Add(10 * time.Minute)}); err != nil {
			return err
		}
		id2, err = tx.CreateEmailCode(core.EmailCode{Purpose: core.CodeLink, Email: "a@example.com", UserID: uid, Salt: []byte("salt2"), CreatedAt: tNow, ExpiresAt: tNow.Add(10 * time.Minute)})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = s.Tx(ctx, func(tx core.Tx) error {
		live, err := tx.LiveEmailCodes("a@example.com", core.CodeLogin, 0, tNow)
		if err != nil || len(live) != 1 || live[0].ID != id1 || string(live[0].Salt) != "salt1" || live[0].UserID != 0 {
			t.Fatalf("код входа: %+v (%v)", live, err)
		}
		l, err := tx.LiveEmailCodes("a@example.com", core.CodeLink, uid, tNow)
		if err != nil || len(l) != 1 || l[0].ID != id2 || l[0].UserID != uid {
			t.Fatalf("код привязки: %+v (%v)", l, err)
		}
		if other, _ := tx.LiveEmailCodes("a@example.com", core.CodeLink, 0, tNow); len(other) != 0 {
			t.Fatalf("код привязки чужого аккаунта нашёлся: %+v", other)
		}
		if late, _ := tx.LiveEmailCodes("a@example.com", core.CodeLogin, 0, tNow.Add(11*time.Minute)); len(late) != 0 {
			t.Fatalf("просроченный код живой: %+v", late)
		}
		live[0].Attempts, live[0].UsedAt = 2, tNow
		return tx.SaveEmailCode(live[0])
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.EmailCode(ctx, id1)
	if err != nil || c.Attempts != 2 || c.Live(tNow) {
		t.Fatalf("после закрытия: %+v (%v)", c, err)
	}
	if l, err := s.EmailCode(ctx, id2); err != nil || !l.Live(tNow) {
		t.Fatalf("закрытие одного назначения задело другое: %+v (%v)", l, err)
	}
	if _, err := s.EmailCode(ctx, 9999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("неизвестный код: %v", err)
	}
	err = s.Tx(ctx, func(tx core.Tx) error { return tx.PruneCabinet(tNow.Add(time.Hour)) })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.EmailCode(ctx, id2); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("старый код не стёрт: %v", err)
	}
}

func TestFindUsersByEmail(t *testing.T) {
	s, _ := newCoreStore(t)
	ctx := context.Background()
	err := s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{Email: "find@example.com", EmailVerifiedAt: tNow, RefCode: "f1", CreatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.FindUsers(ctx, core.UserQuery{Email: "find@example.com"}, tNow, 10)
	if err != nil || len(rows) != 1 || rows[0].User.Email != "find@example.com" || rows[0].User.TgID != 0 {
		t.Fatalf("поиск по почте: %+v (%v)", rows, err)
	}
	if rows, _ = s.FindUsers(ctx, core.UserQuery{Email: "other@example.com"}, tNow, 10); len(rows) != 0 {
		t.Fatalf("чужая почта нашла абонента: %+v", rows)
	}
}

func TestSeenIP(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	if _, err := s.db.W.Exec(`INSERT INTO user_sessions (token_hash, user_id, kind, ip, created_at, seen_at, expires_at) VALUES (x'02', ?, 'web', '198.51.100.1', 0, 0, 99999999999)`, uid); err != nil {
		t.Fatal(err)
	}
	err := s.Tx(ctx, func(tx core.Tx) error {
		if ok, err := tx.SeenIP(uid, "198.51.100.1"); err != nil || !ok {
			t.Errorf("знакомый IP: %v %v", ok, err)
		}
		if ok, _ := tx.SeenIP(uid, "198.51.100.2"); ok {
			t.Error("чужой IP знаком")
		}
		if ok, _ := tx.SeenIP(uid+1, "198.51.100.1"); ok {
			t.Error("IP другого аккаунта знаком")
		}
		if ok, _ := tx.SeenIP(uid, ""); ok {
			t.Error("пустой IP знаком")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
