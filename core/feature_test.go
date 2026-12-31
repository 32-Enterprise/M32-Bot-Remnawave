package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// По умолчанию включено всё, выключенный раздел пропадает из списка и даёт E1007, неизвестный раздел выключен.
func TestFeatures(t *testing.T) {
	e := newEnv(t)
	all := []string{"app", "balance", "devices", "gifts", "lang", "promo", "referrals", "support", "trial"}
	if got := e.c.Features(); !slices.Equal(got, all) {
		t.Fatalf("умолчание: %v", got)
	}
	for _, key := range []string{"feature.promo", "trial.enabled", "gifts.enabled"} {
		if err := e.cfg.Set(key, "false"); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"app", "balance", "devices", "lang", "referrals", "support"}
	if got := e.c.Features(); !slices.Equal(got, want) {
		t.Fatalf("после выключения: %v", got)
	}
	if err := e.c.Need(core.FeaturePromo); !errors.Is(err, core.ErrFeatureOff) {
		t.Fatalf("промокоды выключены: %v", err)
	}
	if err := e.c.Need(core.FeatureApp); err != nil {
		t.Fatalf("Mini App включён: %v", err)
	}
	if e.c.Feature("опечатка") || !errors.Is(e.c.Need("опечатка"), core.ErrFeatureOff) {
		t.Fatal("неизвестный раздел должен быть выключен")
	}
}

// Выключенный раздел отвечает E1007 в каждом своём сценарии, ничего не меняя.
func TestFeatureOffScenarios(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	for _, k := range []string{"feature.referrals", "feature.promo", "feature.balance", "feature.lang", "feature.support", "feature.devices"} {
		if err := e.cfg.Set(k, "false"); err != nil {
			t.Fatal(err)
		}
	}
	id := e.user.ID
	cases := []struct {
		name string
		call func() error
	}{
		{"приглашения", func() error { _, err := e.c.RefStats(ctx, id); return err }},
		{"промокод", func() error { _, err := e.c.ApplyPromo(ctx, id, "BONUS7"); return err }},
		{"история баланса", func() error { _, err := e.c.History(ctx, id, 10); return err }},
		{"пополнение на свою сумму", func() error { _, _, err := e.c.CreatePayment(ctx, id, "fake", 10000); return err }},
		{"язык", func() error { return e.c.SetLang(ctx, id, "en") }},
		{"карточка поддержки", func() error { _, err := e.c.SupportCard(ctx, id); return err }},
		{"связь с поддержкой", func() error { return e.c.LinkSupport(ctx, -100, 5, id) }},
		{"устройства", func() error { _, err := e.c.Devices(ctx, id); return err }},
		{"отвязать устройство", func() error { return e.c.DeleteDevice(ctx, id, "hw") }},
		{"отвязать все", func() error { return e.c.ResetDevices(ctx, id) }},
		{"имя устройства", func() error { return e.c.RenameDevice(ctx, id, "hw", "Телефон") }},
	}
	for _, tc := range cases {
		if err := tc.call(); !errors.Is(err, core.ErrFeatureOff) {
			t.Errorf("%s: ждали E1007, получили %v", tc.name, err)
		}
	}
	if u, _ := e.c.User(ctx, id); u.Lang != "ru" {
		t.Errorf("язык поменялся при выключенном разделе: %s", u.Lang)
	}
}

// Mini App и кабинет выключены: вход по почте не предлагается и отвечает E1007 до любых изменений. Письмо с кодом
// не уходит, код, выданный до выключения, аккаунт не заводит и сессию не открывает.
func TestEmailLoginFeatureOff(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	code := e.codeFor(t, "new@example.com", web)
	if err := e.cfg.Set("feature.app", "false"); err != nil {
		t.Fatal(err)
	}
	if e.c.EmailOn() {
		t.Fatal("вход по почте предлагается при выключенном Mini App")
	}
	before := len(e.mail.Messages())
	if err := e.c.EmailStart(ctx, "x@example.com", "ru", web); !errors.Is(err, core.ErrFeatureOff) {
		t.Fatalf("код на почту при выключенном Mini App: %v", err)
	}
	e.process(t)
	if sent := len(e.mail.Messages()) - before; sent != 0 {
		t.Fatalf("писем с кодом при выключенном Mini App: %d", sent)
	}
	if _, _, err := e.c.EmailVerify(ctx, "new@example.com", code, "ru", web); !errors.Is(err, core.ErrFeatureOff) {
		t.Fatalf("вход по коду при выключенном Mini App: %v", err)
	}
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.UserByEmail("new@example.com")
		return err
	})
	if !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("аккаунт заведён при выключенном Mini App: %v", err)
	}
}

// Без раздела баланса пополнение идёт только на недостачу к покупке, а деньги на балансе тратятся как обычно.
func TestBalanceOffStillSpends(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 27900})
	e.topup(t, 30000)
	if err := e.cfg.Set("feature.balance", "false"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, 27900, "manual-buy-0000000001"); err != nil {
		t.Fatalf("покупка с баланса при выключенном разделе: %v", err)
	}
	if e.balance(t) != 2100 {
		t.Fatalf("списано не 279 ₽: остаток %d", e.balance(t))
	}
	if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 27900); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 25800); err != nil {
		t.Fatalf("пополнение на недостачу к покупке: %v", err)
	}
}

// Без приглашений пришедший по ссылке не записывается приглашённым, бонусов нет.
func TestReferralsOffNoInvite(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("feature.referrals", "false"); err != nil {
		t.Fatal(err)
	}
	u, err := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	if u.ReferrerID != 0 {
		t.Fatalf("пригласивший записан при выключенных приглашениях: %d", u.ReferrerID)
	}
}

// Ключ настройки раздела тот же, что читает Feature: выключили по ключу, раздел выключен.
func TestFeatureSetting(t *testing.T) {
	e := newEnv(t)
	for _, name := range e.c.Features() {
		key := core.FeatureSetting(name)
		if err := e.cfg.Set(key, "false"); err != nil {
			t.Fatalf("%s: ключ %q: %v", name, key, err)
		}
		if e.c.Feature(name) {
			t.Fatalf("%s выключен по %q, а Feature говорит включён", name, key)
		}
	}
	if core.FeatureSetting("nope") != "" {
		t.Fatal("неизвестный раздел получил ключ")
	}
}
