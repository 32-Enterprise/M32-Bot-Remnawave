package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestGrowthMigrationObjects(t *testing.T) {
	db := openTest(t)
	for typ, names := range map[string][]string{
		"table": {"gifts", "campaigns", "campaign_hits"},
		"index": {"gifts_buyer", "gifts_open", "users_campaign"},
	} {
		for _, name := range names {
			var n int
			if err := db.R.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = ? AND name = ?", typ, name).Scan(&n); err != nil || n != 1 {
				t.Errorf("нет %s %s (%v)", typ, name, err)
			}
		}
	}
	if _, err := db.R.Exec("SELECT campaign_id FROM users LIMIT 1"); err != nil {
		t.Errorf("нет users.campaign_id: %v", err)
	}
}

// seedGift заводит тариф и подарок от абонента uid.
func seedGift(t *testing.T, s *CoreStore, uid int64, hash string, expires time.Time) (int64, int64) {
	t.Helper()
	var tid, gid int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		if tid, err = tx.SaveTariff(core.Tariff{Name: "Месяц", Active: true, Periods: []core.Period{{Days: 30, Price: 25000}}, CreatedAt: tNow}); err != nil {
			return err
		}
		gid, err = tx.CreateGift(core.Gift{BuyerID: uid, TariffID: tid, Days: 30, Price: 25000, CodeHash: []byte(hash), CreatedAt: tNow, ExpiresAt: expires})
		return err
	})
	return tid, gid
}

func TestGiftLifecycle(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	_, gid := seedGift(t, s, uid, "hash-1", tNow.Add(30*24*time.Hour))
	var friend int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		friend, err = tx.CreateUser(core.User{TgID: 2002, RefCode: "REF2", CreatedAt: tNow})
		return err
	})

	tx(t, s, func(tx core.Tx) error {
		g, err := tx.GiftByHash([]byte("hash-1"))
		if err != nil || g.ID != gid || g.BuyerID != uid || g.Price != 25000 || g.Days != 30 || g.ClaimedBy != 0 || !g.RefundedAt.IsZero() {
			t.Fatalf("подарок прочитан не так: %+v (%v)", g, err)
		}
		if _, err := tx.GiftByHash([]byte("нет такого")); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("чужой хэш: %v", err)
		}
		if _, err := tx.CreateGift(core.Gift{BuyerID: uid, TariffID: g.TariffID, Days: 30, CodeHash: []byte("hash-1"), CreatedAt: tNow, ExpiresAt: tNow}); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("повтор хэша: %v", err)
		}
		return nil
	})
	tx(t, s, func(tx core.Tx) error {
		ok, err := tx.ClaimGiftRow(gid, friend, tNow.Add(time.Hour))
		if !ok || err != nil {
			t.Fatalf("первое получение: %v %v", ok, err)
		}
		if ok, _ := tx.ClaimGiftRow(gid, friend, tNow); ok {
			t.Error("второе получение прошло")
		}
		if ok, _ := tx.RefundGiftRow(gid, tNow); ok {
			t.Error("полученный подарок вернулся деньгами")
		}
		g, _ := tx.GiftByHash([]byte("hash-1"))
		if g.ClaimedBy != friend || !g.ClaimedAt.Equal(tNow.Add(time.Hour)) {
			t.Errorf("запись получения: %+v", g)
		}
		return nil
	})
	list, err := s.GiftsByBuyer(ctx, uid, 10)
	if err != nil || len(list) != 1 || list[0].ID != gid || list[0].Status(tNow) != "claimed" {
		t.Errorf("список покупателя: %+v %v", list, err)
	}
}

func TestGiftRefundDue(t *testing.T) {
	s, uid := newCoreStore(t)
	_, gid := seedGift(t, s, uid, "hash-r", tNow.Add(time.Hour))
	tx(t, s, func(tx core.Tx) error {
		if due, _ := tx.DueGifts(tNow, 10); len(due) != 0 {
			t.Errorf("до срока: %+v", due)
		}
		due, err := tx.DueGifts(tNow.Add(time.Hour), 10)
		if err != nil || len(due) != 1 || due[0].ID != gid {
			t.Fatalf("в срок: %+v %v", due, err)
		}
		if ok, err := tx.RefundGiftRow(gid, tNow.Add(time.Hour)); !ok || err != nil {
			t.Fatal(ok, err)
		}
		if ok, _ := tx.RefundGiftRow(gid, tNow); ok {
			t.Error("второй возврат прошёл")
		}
		if ok, _ := tx.ClaimGiftRow(gid, uid, tNow); ok {
			t.Error("возвращённый подарок получен")
		}
		if due, _ := tx.DueGifts(tNow.Add(time.Hour), 10); len(due) != 0 {
			t.Errorf("возвращённый снова в очереди: %+v", due)
		}
		return nil
	})
}

// База не даёт подарку быть и полученным, и возвращённым, даже прямой записью в таблицу.
func TestGiftNotBothClaimedAndRefunded(t *testing.T) {
	s, uid := newCoreStore(t)
	_, gid := seedGift(t, s, uid, "hash-x", tNow)
	if _, err := s.db.W.Exec("UPDATE gifts SET claimed_by = ?, refunded_at = 1 WHERE id = ?", uid, gid); err == nil {
		t.Error("подарок стал и полученным, и возвращённым")
	}
}

func TestCampaignSaveAndPin(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	var id, other int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		if id, err = tx.SaveCampaign(core.Campaign{Code: "blog1", Name: "Блог", PartnerPercent: 20, Active: true, CreatedAt: tNow}); err != nil {
			return err
		}
		if _, err := tx.SaveCampaign(core.Campaign{Code: "BLOG1", Name: "Дубль", CreatedAt: tNow}); !errors.Is(err, core.ErrDuplicate) {
			t.Errorf("код без учёта регистра: %v", err)
		}
		other, err = tx.SaveCampaign(core.Campaign{Code: "tgads", Name: "Реклама", Active: true, CreatedAt: tNow})
		return err
	})
	tx(t, s, func(tx core.Tx) error {
		c, err := tx.CampaignByCode("BLOG1")
		if err != nil || c.ID != id || c.PartnerPercent != 20 || !c.Active {
			t.Fatalf("поиск по коду: %+v %v", c, err)
		}
		if _, err := tx.CampaignByCode("нет"); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("нет кампании: %v", err)
		}
		c.Name, c.PartnerPercent, c.Active, c.Code = "Блог 2", 25, false, "other"
		if _, err := tx.SaveCampaign(c); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.SaveCampaign(core.Campaign{ID: 999, Name: "x"}); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("правка чужого номера: %v", err)
		}
		return nil
	})
	got, err := s.CampaignByID(ctx, id)
	if err != nil || got.Code != "blog1" || got.Name != "Блог 2" || got.PartnerPercent != 25 || got.Active {
		t.Errorf("после правки код не меняется, остальное да: %+v %v", got, err)
	}
	if list, _ := s.Campaigns(ctx); len(list) != 2 || list[0].ID != other {
		t.Errorf("список, новые первыми: %+v", list)
	}
	// Закрепление один раз: вторая кампания первую не заменяет.
	tx(t, s, func(tx core.Tx) error {
		if err := tx.PinCampaign(uid, id); err != nil {
			return err
		}
		return tx.PinCampaign(uid, other)
	})
	var pinned int64
	if err := s.db.R.QueryRow("SELECT campaign_id FROM users WHERE id = ?", uid).Scan(&pinned); err != nil || pinned != id {
		t.Errorf("закреплён за %d (%v), ждали %d", pinned, err, id)
	}
}

func TestCampaignCounts(t *testing.T) {
	s, uid := newCoreStore(t) // создан в tNow
	ctx := context.Background()
	h := time.Hour
	var cid int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		if cid, err = tx.SaveCampaign(core.Campaign{Code: "blog1", Name: "Блог", PartnerPercent: 20, Active: true, CreatedAt: tNow}); err != nil {
			return err
		}
		if err := tx.PinCampaign(uid, cid); err != nil {
			return err
		}
		if err := tx.SetTrialUsed(uid); err != nil {
			return err
		}
		if _, err := tx.SaveSub(core.Subscription{UserID: uid, Trial: true, Status: core.SubActive, PeriodDays: 3, ExpiresAt: tNow.Add(72 * h), CreatedAt: tNow, UpdatedAt: tNow}); err != nil {
			return err
		}
		for range 3 {
			if err := tx.AddCampaignHit(cid, tNow.Unix()/86400); err != nil {
				return err
			}
		}
		// Запуск днём раньше в период не попадает.
		if err := tx.AddCampaignHit(cid, tNow.Unix()/86400-1); err != nil {
			return err
		}
		pay := func(amount int64, at time.Time) int64 {
			id, err := tx.CreatePayment(core.Payment{UserID: uid, Gateway: "manual", Amount: amount, Status: core.PayPending, CreatedAt: at})
			if err != nil {
				t.Fatal(err)
			}
			if ok, err := tx.MarkPaid(id, "", at); err != nil || !ok {
				t.Fatal(ok, err)
			}
			return id
		}
		pay(600000, tNow)
		back := pay(100000, tNow.Add(h))
		pay(50000, tNow.Add(-48*h)) // до периода
		if ok, err := tx.MarkRefunded(back, tNow.Add(2*h)); err != nil || !ok {
			t.Fatal(ok, err)
		}
		return nil
	})
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	day := from.Unix() / 86400
	d, err := s.CampaignCounts(ctx, core.CampaignQuery{CampaignID: cid, From: from, To: from.AddDate(0, 0, 1), FromDay: day, ToDay: day + 1})
	if err != nil {
		t.Fatal(err)
	}
	want := core.CampaignCounts{Hits: 3, New: 1, Trials: 1, Payments: 2, Gross: 700000, Refunded: 100000}
	if d != want {
		t.Errorf("цифры кампании %+v, ждали %+v", d, want)
	}
	// Чужая кампания пуста.
	if d, _ := s.CampaignCounts(ctx, core.CampaignQuery{CampaignID: cid + 1, From: from, To: from.AddDate(0, 0, 1), FromDay: day, ToDay: day + 1}); d != (core.CampaignCounts{}) {
		t.Errorf("чужая кампания: %+v", d)
	}
}

func TestPayFunnel(t *testing.T) {
	s, uid := newCoreStore(t)
	h := time.Hour
	tx(t, s, func(tx core.Tx) error {
		mk := func(paid bool, at time.Time) int64 {
			id, err := tx.CreatePayment(core.Payment{UserID: uid, Gateway: "manual", Amount: 10000, Status: core.PayPending, CreatedAt: at})
			if err != nil {
				t.Fatal(err)
			}
			if paid {
				if ok, err := tx.MarkPaid(id, "", at.Add(time.Minute)); err != nil || !ok {
					t.Fatal(ok, err)
				}
			}
			return id
		}
		mk(true, tNow)
		back := mk(true, tNow.Add(h))
		mk(false, tNow.Add(2*h))
		mk(false, tNow.Add(-48*h)) // до периода
		if ok, err := tx.MarkRefunded(back, tNow.Add(3*h)); err != nil || !ok {
			t.Fatal(ok, err)
		}
		// Недостача в 6 утра, за которой в течение суток пришла оплата, и недостача в 23:00 без оплаты после неё.
		if _, err := tx.AddNotice(uid, "buy_short", "1:30:20260101", tNow.Add(-6*h)); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.AddNotice(uid, "buy_short", "2:30:20260101", tNow.Add(11*h)); err != nil {
			t.Fatal(err)
		}
		return nil
	})
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d, err := s.PayFunnel(context.Background(), from, from.AddDate(0, 0, 1), tNow.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := core.PayFunnel{Created: 3, Paid: 2, Failed: 1, Refunds: 1, RefundSum: 10000}
	if d != want {
		t.Errorf("показатели %+v, ждали %+v", d, want)
	}
	// Через 12 часов после полудня недостача в 23:00 ещё моложе суток: она ждёт оплаты, а не сорвалась.
	d, err = s.PayFunnel(context.Background(), from, from.AddDate(0, 0, 1), tNow.Add(12*time.Hour))
	if err != nil || d.Failed != 0 || d.Pending != 1 {
		t.Errorf("свежая недостача: %+v %v", d, err)
	}
}

func TestSubGiftFieldsAndDevicesEnded(t *testing.T) {
	s, uid := newCoreStore(t)
	until := tNow.Add(24 * time.Hour)
	var id int64
	tx(t, s, func(tx core.Tx) error {
		tr, err := tx.SaveTariff(core.Tariff{Name: "Месяц", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}, CreatedAt: tNow})
		if err != nil {
			return err
		}
		id, err = tx.SaveSub(core.Subscription{UserID: uid, TariffID: tr, PeriodDays: 30, Price: 100, Status: core.SubActive,
			ExpiresAt: tNow.Add(60 * 24 * time.Hour), CreatedAt: tNow, UpdatedAt: tNow, NextTariffID: tr, NextDays: 30, NextPrice: 300,
			NextGift: true, ExtraDevices: 2, ExtraDevicesUntil: until})
		return err
	})
	tx(t, s, func(tx core.Tx) error {
		sub, err := tx.Sub(id)
		if err != nil || !sub.NextGift || sub.NextPrice != 300 || !sub.ExtraDevicesUntil.Equal(until) {
			t.Fatalf("поля подписки: %+v %v", sub, err)
		}
		if list, _ := tx.ExtraDevicesEnded(tNow); len(list) != 0 {
			t.Errorf("до срока: %+v", list)
		}
		list, err := tx.ExtraDevicesEnded(until)
		if err != nil || len(list) != 1 || list[0].ID != id {
			t.Errorf("в срок: %+v %v", list, err)
		}
		sub.ExtraDevices, sub.ExtraDevicesUntil, sub.NextGift = 0, time.Time{}, false
		if _, err := tx.SaveSub(sub); err != nil {
			t.Fatal(err)
		}
		if list, _ := tx.ExtraDevicesEnded(until.Add(time.Hour)); len(list) != 0 {
			t.Errorf("после сброса: %+v", list)
		}
		return nil
	})
}

func TestPruneLimits(t *testing.T) {
	s, _ := newCoreStore(t)
	old, fresh := tNow.Add(-time.Hour), tNow.Add(time.Hour)
	tx(t, s, func(tx core.Tx) error {
		for k, until := range map[string]time.Time{"gift:5": old, "gift:ip:1.2.3.4": old, "gift:6": fresh, "promo:5": old, "giftX5": old} {
			if err := tx.SetLimit(k, 3, until); err != nil {
				return err
			}
		}
		return tx.PruneLimits("gift:", tNow)
	})
	tx(t, s, func(tx core.Tx) error {
		for k, want := range map[string]bool{"gift:5": false, "gift:ip:1.2.3.4": false, "gift:6": true, "promo:5": true, "giftX5": true} {
			if n, _, _ := tx.Limit(k); (n > 0) != want {
				t.Errorf("%s: есть=%v, ждали %v", k, n > 0, want)
			}
		}
		return nil
	})
}

func TestShortMarksPruned(t *testing.T) {
	s, uid := newCoreStore(t)
	day := 24 * time.Hour
	tx(t, s, func(tx core.Tx) error {
		for ref, at := range map[string]time.Time{"old": tNow.Add(-31 * day), "recent": tNow.Add(-20 * day)} {
			if _, err := tx.AddNotice(uid, "buy_short", ref, at); err != nil {
				return err
			}
		}
		// Чужие отметки той же давности остаются.
		if _, err := tx.AddNotice(uid, "remind", "x", tNow.Add(-40*day)); err != nil {
			return err
		}
		return tx.PruneCabinet(tNow.Add(-day))
	})
	tx(t, s, func(tx core.Tx) error {
		for _, c := range []struct {
			kind, ref string
			want      bool
		}{{"buy_short", "old", false}, {"buy_short", "recent", true}, {"remind", "x", true}} {
			if got, _ := tx.HasNotice(uid, c.kind, c.ref); got != c.want {
				t.Errorf("%s %s: есть=%v, ждали %v", c.kind, c.ref, got, c.want)
			}
		}
		return nil
	})
}
