package store

import (
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
)

func TestRecurringMigrationObjects(t *testing.T) {
	db := openTest(t)
	for typ, names := range map[string][]string{
		"table": {"recurring", "recurring_offers", "recurring_attempts"},
		"index": {"recurring_live", "recurring_attempts_payment"},
	} {
		for _, name := range names {
			var n int
			if err := db.R.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = ? AND name = ?", typ, name).Scan(&n); err != nil || n != 1 {
				t.Errorf("нет %s %s (%v)", typ, name, err)
			}
		}
	}
}

func seedConsent(t *testing.T, s *CoreStore, uid int64) (core.Consent, int64) {
	t.Helper()
	var tid int64
	c := core.Consent{UserID: uid, Gateway: "yookassa", MethodEnc: "enc1:x", Days: 30, Amount: 25000,
		Terms: "условия", Status: core.ConsentActive, CreatedAt: tNow}
	tx(t, s, func(tx core.Tx) error {
		var err error
		if tid, err = tx.SaveTariff(core.Tariff{Name: "Месяц", Active: true, Periods: []core.Period{{Days: 30, Price: 25000}}, CreatedAt: tNow}); err != nil {
			return err
		}
		c.TariffID = tid
		c.ID, err = tx.CreateConsent(c)
		return err
	})
	return c, tid
}

func TestConsentLifecycle(t *testing.T) {
	s, uid := newCoreStore(t)
	c, tid := seedConsent(t, s, uid)
	tx(t, s, func(tx core.Tx) error {
		got, err := tx.LiveConsent(uid)
		if err != nil || got.ID != c.ID || got.Amount != 25000 || got.Terms != "условия" || got.Status != core.ConsentActive || got.MethodEnc != "enc1:x" {
			t.Fatalf("согласие прочитано не так: %+v (%v)", got, err)
		}
		if _, err := tx.CreateConsent(core.Consent{UserID: uid, Gateway: "tbank", TariffID: tid, Days: 30, Amount: 1, Terms: "t",
			Status: core.ConsentActive, CreatedAt: tNow}); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("второе живое согласие: %v", err)
		}
		return nil
	})
	tx(t, s, func(tx core.Tx) error {
		got, _ := tx.Consent(c.ID)
		got.Status, got.Why, got.PausedAt = core.ConsentPaused, core.PausePrice, tNow
		if err := tx.SaveConsent(got); err != nil {
			return err
		}
		live, err := tx.LiveConsents()
		if err != nil || len(live) != 1 || live[0].Status != core.ConsentPaused || live[0].Why != core.PausePrice {
			t.Errorf("приостановленное согласие живое: %+v (%v)", live, err)
		}
		got.Status, got.MethodEnc, got.RevokedAt = core.ConsentRevoked, "", tNow
		return tx.SaveConsent(got)
	})
	tx(t, s, func(tx core.Tx) error {
		if _, err := tx.LiveConsent(uid); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("отозванное согласие живое: %v", err)
		}
		// После отзыва можно дать новое.
		_, err := tx.CreateConsent(core.Consent{UserID: uid, Gateway: "tbank", TariffID: tid, Days: 30, Amount: 1, Terms: "t",
			Status: core.ConsentActive, CreatedAt: tNow})
		return err
	})
	list, err := s.UserConsents(t.Context(), uid)
	if err != nil || len(list) != 2 || list[0].Gateway != "tbank" || list[1].Status != core.ConsentRevoked {
		t.Fatalf("история согласий: %+v (%v)", list, err)
	}
}

func TestOfferAndAttempts(t *testing.T) {
	s, uid := newCoreStore(t)
	c, tid := seedConsent(t, s, uid)
	var pid int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		pid, err = tx.CreatePayment(core.Payment{UserID: uid, Gateway: "yookassa", Amount: 25000, Status: core.PayPending, CreatedAt: tNow})
		if err != nil {
			return err
		}
		return tx.SaveOffer(core.ConsentOffer{PaymentID: pid, UserID: uid, TariffID: tid, Days: 30, Amount: 25000, Terms: "т", CreatedAt: tNow})
	})
	tx(t, s, func(tx core.Tx) error {
		o, err := tx.OfferByPayment(pid)
		if err != nil || o.Amount != 25000 || o.Terms != "т" || o.Trial {
			t.Fatalf("предложение: %+v (%v)", o, err)
		}
		if err := tx.DeleteOffer(pid); err != nil {
			return err
		}
		if _, err := tx.OfferByPayment(pid); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("удалённое предложение: %v", err)
		}
		return nil
	})

	period := tNow.Add(24 * time.Hour)
	tx(t, s, func(tx core.Tx) error {
		a := core.ChargeAttempt{ConsentID: c.ID, Period: period, N: 1, Status: core.AttemptPending, CreatedAt: tNow}
		id, err := tx.AddAttempt(a)
		if err != nil {
			return err
		}
		if _, err := tx.AddAttempt(a); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("повтор попытки: %v", err)
		}
		a.ID, a.PaymentID = id, pid
		return tx.SaveAttempt(a)
	})
	tx(t, s, func(tx core.Tx) error {
		a, err := tx.AttemptByPayment(pid)
		if err != nil || a.N != 1 || a.Status != core.AttemptPending || !a.Period.Equal(period) {
			t.Fatalf("попытка по платежу: %+v (%v)", a, err)
		}
		if _, err := tx.AttemptByPayment(0); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("попытка без платежа: %v", err)
		}
		pend, err := tx.PendingAttempts()
		if err != nil || len(pend) != 1 {
			t.Errorf("ждущие попытки: %+v (%v)", pend, err)
		}
		a.Status = core.AttemptFailed
		if err := tx.SaveAttempt(a); err != nil {
			return err
		}
		if _, err := tx.AddAttempt(core.ChargeAttempt{ConsentID: c.ID, Period: period, N: 2, Status: core.AttemptPending, CreatedAt: tNow}); err != nil {
			return err
		}
		last, err := tx.LastAttempt(c.ID, period)
		if err != nil || last.N != 2 {
			t.Errorf("последняя попытка: %+v (%v)", last, err)
		}
		return nil
	})
}

func TestRotateEncryptsMethods(t *testing.T) {
	db := openTest(t)
	cs := NewCoreStore(db)
	st := NewSettingsStore(db)
	oldKey := settings.NewKey()
	s := secretSettings(t, st, oldKey)
	enc, err := s.SealMethod("method-ref-1")
	if err != nil {
		t.Fatal(err)
	}
	uid := mustUser(t, cs)
	c, _ := seedConsent(t, cs, uid)
	tx(t, cs, func(tx core.Tx) error {
		c.MethodEnc = enc
		return tx.SaveConsent(c)
	})
	newKey := settings.NewKey()
	if err := st.RotateAll(func(rows map[string]string) (map[string]string, error) {
		return settings.Reencrypt(rows, oldKey, newKey)
	}, func(rows map[int64]string) (map[int64]string, error) {
		return settings.ReencryptMethods(rows, oldKey, newKey)
	}); err != nil {
		t.Fatal(err)
	}
	fresh := secretSettings(t, st, newKey)
	list, _ := cs.UserConsents(t.Context(), uid)
	if got, err := fresh.OpenMethod(list[0].MethodEnc); err != nil || got != "method-ref-1" {
		t.Fatalf("способ оплаты не читается новым ключом: %v", err)
	}
	if _, err := s.OpenMethod(list[0].MethodEnc); err == nil {
		t.Fatal("старый ключ читает способ оплаты")
	}
}

func mustUser(t *testing.T, s *CoreStore) int64 {
	t.Helper()
	var uid int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		uid, err = tx.CreateUser(core.User{TgID: 777, RefCode: "R777", CreatedAt: tNow})
		return err
	})
	return uid
}

func TestPaidTrialColumns(t *testing.T) {
	s, uid := newCoreStore(t)
	_, tid := seedConsent(t, s, uid)
	tx(t, s, func(tx core.Tx) error {
		id, err := tx.SaveSub(core.Subscription{UserID: uid, PeriodDays: 3, Trial: true, Status: core.SubActive, ExpiresAt: tNow.Add(72 * time.Hour),
			CreatedAt: tNow, UpdatedAt: tNow, AfterTariffID: tid, AfterDays: 30})
		if err != nil {
			return err
		}
		got, err := tx.Sub(id)
		if err != nil || got.AfterTariffID != tid || got.AfterDays != 30 || !got.Trial {
			t.Fatalf("подписка: %+v (%v)", got, err)
		}
		got.AfterTariffID, got.AfterDays = 0, 0
		if _, err := tx.SaveSub(got); err != nil {
			return err
		}
		again, _ := tx.Sub(id)
		if again.AfterTariffID != 0 || again.AfterDays != 0 {
			t.Errorf("тариф после пробного не стёрт: %+v", again)
		}
		return nil
	})
	tx(t, s, func(tx core.Tx) error {
		if err := tx.SetPendingBuy(core.PendingBuy{UserID: uid, TariffID: tid, Days: 30, Trial: true, CreatedAt: tNow}); err != nil {
			return err
		}
		pb, err := tx.PendingBuy(uid)
		if err != nil || !pb.Trial || pb.TariffID != tid {
			t.Errorf("корзина пробного: %+v (%v)", pb, err)
		}
		return nil
	})
}

func TestConsentByRef(t *testing.T) {
	s, uid := newCoreStore(t)
	c, tid := seedConsent(t, s, uid)
	tx(t, s, func(tx core.Tx) error {
		c.Status, c.RevokedAt = core.ConsentRevoked, tNow
		if err := tx.SaveConsent(c); err != nil {
			return err
		}
		id, err := tx.CreateConsent(core.Consent{UserID: uid, Gateway: "lava", TariffID: tid, Days: 30, Amount: 25000, Terms: "t",
			Status: core.ConsentActive, CreatedAt: tNow, Scheduled: true, RefHash: "h1"})
		if err != nil {
			return err
		}
		got, err := tx.ConsentByRef("lava", "h1")
		if err != nil || got.ID != id || !got.Scheduled || got.RefHash != "h1" {
			t.Fatalf("согласие по номеру подписки: %+v (%v)", got, err)
		}
		if _, err := tx.ConsentByRef("other", "h1"); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("чужая касса: %v", err)
		}
		if _, err := tx.ConsentByRef("lava", ""); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("пустой номер: %v", err)
		}
		return nil
	})
}
