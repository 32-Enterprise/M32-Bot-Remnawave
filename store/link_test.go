package store

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func mkUser(t *testing.T, s *CoreStore, u core.User) int64 {
	t.Helper()
	var id int64
	err := s.Tx(context.Background(), func(tx core.Tx) error {
		u.CreatedAt = tNow
		var err error
		id, err = tx.CreateUser(u)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestFootprint(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	check := func(want core.Footprint) {
		t.Helper()
		err := s.Tx(ctx, func(tx core.Tx) error {
			f, err := tx.UserFootprint(uid)
			if err != nil || f != want {
				t.Fatalf("след аккаунта %+v (%v), ждали %+v", f, err, want)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	check(core.Footprint{})
	if err := add(s, core.LedgerEntry{UserID: uid, Amount: 500, Reason: core.ReasonTopup}); err != nil {
		t.Fatal(err)
	}
	check(core.Footprint{Balance: 500, Ledger: 1})
	err := s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.SaveSub(core.Subscription{UserID: uid, PeriodDays: 3, Trial: true, Status: core.SubActive, ExpiresAt: tNow, CreatedAt: tNow, UpdatedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	check(core.Footprint{Balance: 500, Ledger: 1, Subs: 1})
}

func TestAbsorbUserMovesTiesAndDeletes(t *testing.T) {
	s, into := newCoreStore(t)
	ctx := context.Background()
	from := mkUser(t, s, core.User{Email: "old@example.com", EmailVerifiedAt: tNow, RefCode: "old"})
	kid := mkUser(t, s, core.User{TgID: 77, ReferrerID: from, RefCode: "kid"})
	if err := s.Tx(ctx, func(tx core.Tx) error { return tx.SetTrialUsed(from) }); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.W.Exec(`INSERT INTO user_sessions (token_hash, user_id, kind, created_at, seen_at, expires_at) VALUES (x'01', ?, 'web', 0, 0, 99999999999)`, from); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.W.Exec(`INSERT INTO promo_codes (id, code, kind, value, active, created_at) VALUES (1, 'P', 'money', 1, 1, 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.W.Exec(`INSERT INTO promo_uses (promo_id, user_id, used_at) VALUES (1, ?, 0)`, from); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.W.Exec(`INSERT INTO support_msgs (chat_id, chat_msg_id, user_id, created_at) VALUES (1, 1, ?, 0)`, from); err != nil {
		t.Fatal(err)
	}
	err := s.Tx(ctx, func(tx core.Tx) error {
		if _, err := tx.CreateEmailCode(core.EmailCode{Purpose: core.CodeLink, Email: "x@example.com", UserID: from, Salt: []byte("s"), CreatedAt: tNow, ExpiresAt: tNow.Add(time.Minute)}); err != nil {
			return err
		}
		if _, err := tx.CreateTgLink(core.TgLink{NonceHash: []byte("n"), UserID: from, CreatedAt: tNow, ExpiresAt: tNow.Add(time.Minute)}); err != nil {
			return err
		}
		if err := tx.AddAccountLink(core.AccountLink{UserID: from, Kind: core.LinkKindEmail, At: tNow}); err != nil {
			return err
		}
		return tx.AbsorbUser(into, from)
	})
	if err != nil {
		t.Fatalf("слияние: %v", err)
	}
	err = s.Tx(ctx, func(tx core.Tx) error {
		if _, err := tx.User(from); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("влитый аккаунт остался: %v", err)
		}
		k, err := tx.User(kid)
		if err != nil || k.ReferrerID != into {
			t.Errorf("приглашённый: %+v (%v)", k, err)
		}
		u, _ := tx.User(into)
		if !u.TrialUsed {
			t.Error("пробный период не перенёсся")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int64{
		"SELECT COUNT(*) FROM user_sessions WHERE user_id = " + itoa(from): 0,
		"SELECT COUNT(*) FROM promo_uses WHERE user_id = " + itoa(into):    1,
		"SELECT COUNT(*) FROM support_msgs WHERE user_id = " + itoa(into):  1,
		"SELECT COUNT(*) FROM account_links WHERE user_id = " + itoa(into): 1,
		"SELECT COUNT(*) FROM email_codes":                                 0,
		"SELECT COUNT(*) FROM tg_links":                                    0,
	}
	for q, want := range counts {
		var n int64
		if err := s.db.R.QueryRow(q).Scan(&n); err != nil || n != want {
			t.Errorf("%s = %d (%v), ждали %d", q, n, err, want)
		}
	}
	var bad string
	if err := s.db.R.QueryRow("PRAGMA foreign_key_check").Scan(&bad); err == nil {
		t.Errorf("после слияния нарушены ссылки: %s", bad)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestSetUserEmailAndTgDuplicates(t *testing.T) {
	s, a := newCoreStore(t)
	ctx := context.Background()
	b := mkUser(t, s, core.User{Email: "b@example.com", EmailVerifiedAt: tNow, RefCode: "b"})
	err := s.Tx(ctx, func(tx core.Tx) error {
		if err := tx.SetUserEmail(a, "b@example.com", tNow); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("повтор почты: %v", err)
		}
		if err := tx.SetUserTg(b, 1001, "x"); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("повтор Telegram ID: %v", err)
		}
		if err := tx.SetUserEmail(a, "a@example.com", tNow); err != nil {
			t.Error(err)
		}
		if err := tx.SetUserTg(b, 2002, "bee"); err != nil {
			t.Error(err)
		}
		if err := tx.SetUserEmail(999, "z@example.com", tNow); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("неизвестный аккаунт: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.UserByTg(ctx, 2002)
	if err != nil || u.ID != b || u.Username != "bee" {
		t.Fatalf("Telegram записан не так: %+v (%v)", u, err)
	}
}

func TestTgLinkRoundTrip(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	err := s.Tx(ctx, func(tx core.Tx) error {
		id, err := tx.CreateTgLink(core.TgLink{NonceHash: []byte("nonce"), UserID: uid, CreatedAt: tNow, ExpiresAt: tNow.Add(time.Minute)})
		if err != nil {
			return err
		}
		l, err := tx.TgLinkByNonce([]byte("nonce"))
		if err != nil || l.ID != id || l.TgID != 0 || !l.UsedAt.IsZero() {
			t.Fatalf("ссылка: %+v (%v)", l, err)
		}
		l.TgID, l.UsedAt = 55, tNow
		if err := tx.SaveTgLink(l); err != nil {
			return err
		}
		got, err := tx.TgLink(id)
		if err != nil || got.TgID != 55 || got.UsedAt.IsZero() {
			t.Fatalf("после записи: %+v (%v)", got, err)
		}
		if _, err := tx.TgLinkByNonce([]byte("чужой")); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("чужой nonce: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAbsorbKeepsReferrerAndNeverReusesID(t *testing.T) {
	s, into := newCoreStore(t)
	ctx := context.Background()
	inviter := mkUser(t, s, core.User{TgID: 31, RefCode: "inv"})
	from := mkUser(t, s, core.User{TgID: 32, RefCode: "frm", ReferrerID: inviter})
	err := s.Tx(ctx, func(tx core.Tx) error { return tx.AbsorbUser(into, from) })
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.User(ctx, into)
	if err != nil || u.ReferrerID != inviter {
		t.Fatalf("пригласивший влитого не перешёл к результату: %+v (%v)", u, err)
	}
	// У результата уже есть пригласивший: он остаётся.
	other := mkUser(t, s, core.User{TgID: 33, RefCode: "o", ReferrerID: inviter})
	from2 := mkUser(t, s, core.User{TgID: 34, RefCode: "f2", ReferrerID: other})
	if err := s.Tx(ctx, func(tx core.Tx) error { return tx.AbsorbUser(other, from2) }); err != nil {
		t.Fatal(err)
	}
	if o, _ := s.User(ctx, other); o.ReferrerID != inviter {
		t.Fatalf("пригласивший результата заменён: %+v", o)
	}
	// Номер самого большого влитого аккаунта новому абоненту не достаётся.
	if _, err := s.User(ctx, from2); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("влитый остался")
	}
	fresh := mkUser(t, s, core.User{TgID: 99, RefCode: "fresh"})
	if fresh <= from2 {
		t.Fatalf("новый абонент получил номер %d, не выше удалённого %d", fresh, from2)
	}
	// Влитый в себя же через приглашённого: приглашённые влитого не становятся приглашёнными самого результата.
	kid := mkUser(t, s, core.User{TgID: 77, RefCode: "kid", ReferrerID: into})
	from3 := mkUser(t, s, core.User{TgID: 78, RefCode: "f3"})
	if err := s.Tx(ctx, func(tx core.Tx) error { return tx.AbsorbUser(kid, from3) }); err != nil {
		t.Fatal(err)
	}
	if k, _ := s.User(ctx, kid); k.ReferrerID == kid {
		t.Fatal("абонент стал сам себе пригласившим")
	}
}

// Любая запись автоплатежа, даже отозванное согласие, делает аккаунт непустым: на его номер ссылаются записи.
func TestHasAutopayConsent(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	has := func() bool {
		var ok bool
		err := s.Tx(ctx, func(tx core.Tx) error {
			var err error
			ok, err = tx.HasAutopayConsent(uid)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if has() {
		t.Fatal("у нового аккаунта есть автоплатёж")
	}
	var tariff int64
	err := s.Tx(ctx, func(tx core.Tx) error {
		var err error
		tariff, err = tx.SaveTariff(core.Tariff{Name: "T", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}})
		if err != nil {
			return err
		}
		_, err = tx.CreateConsent(core.Consent{UserID: uid, Gateway: "g", TariffID: tariff, Days: 30, Amount: 100, Terms: "t",
			Status: core.ConsentRevoked, CreatedAt: tNow, RevokedAt: tNow})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !has() {
		t.Fatal("отозванное согласие не считается следом")
	}
	// Сама попытка влить такой аккаунт отказывает, а не падает ошибкой внешнего ключа.
	other := mkUser(t, s, core.User{Email: "x@example.com", RefCode: "x"})
	err = s.Tx(ctx, func(tx core.Tx) error { return tx.AbsorbUser(other, uid) })
	if err == nil {
		t.Fatal("аккаунт с записями автоплатежа удалён")
	}
}
