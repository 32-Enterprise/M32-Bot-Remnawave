package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// refusalEnv это абонент с подпиской «Месяц», устройством в панели, деньгами, докупками и платным пробным.
func refusalEnv(t *testing.T) *recEnv {
	t.Helper()
	e := newTrialEnv(t, "paid")
	for k, v := range map[string]string{"addons.traffic": "10:15000", "addons.device_month": "10000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	e.topup(t, 100000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.panel.AddDevice(e.sub(t).PanelUUID, "a")
	return e
}

// userActions это действия абонента, которые меняют деньги, подписку или устройства.
var userActions = []struct {
	name string
	do   func(ctx context.Context, e *recEnv) error
}{
	{"покупка", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30)
		return err
	}},
	{"покупка или корзина", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.BuyOrRemember(ctx, e.user.ID, e.plan.ID, 30, price, "buy-key-000000000001")
		return err
	}},
	{"корзина", func(ctx context.Context, e *recEnv) error {
		return e.c.RememberBuy(ctx, e.user.ID, e.plan.ID, 30, price)
	}},
	{"устройство", func(ctx context.Context, e *recEnv) error {
		_, _, err := e.c.BuyDeviceOnce(ctx, e.user.ID, 10000, "dev-key-000000000001")
		return err
	}},
	{"трафик", func(ctx context.Context, e *recEnv) error {
		_, _, err := e.c.BuyTrafficOnce(ctx, e.user.ID, 10, 15000, "trf-key-000000000001")
		return err
	}},
	{"подарок", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.BuyGift(ctx, e.user.ID, e.plan.ID, 30, price, giftKey)
		return err
	}},
	{"получение подарка", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.ClaimGift(ctx, e.user.ID, strings.Repeat("A", 26))
		return err
	}},
	{"платный пробный", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, trialPrice, "trial-key-000000001")
		return err
	}},
	{"автопродление", func(ctx context.Context, e *recEnv) error { return e.c.SetAutoRenew(ctx, e.user.ID, true) }},
	{"отвязка устройства", func(ctx context.Context, e *recEnv) error { return e.c.DeleteDevice(ctx, e.user.ID, "a") }},
	{"сброс устройств", func(ctx context.Context, e *recEnv) error { return e.c.ResetDevices(ctx, e.user.ID) }},
	{"новая ссылка", func(ctx context.Context, e *recEnv) error { _, err := e.c.RevokeLink(ctx, e.user.ID); return err }},
	{"имя устройства", func(ctx context.Context, e *recEnv) error {
		return e.c.RenameDevice(ctx, e.user.ID, "a", "Телефон")
	}},
	{"пополнение", func(ctx context.Context, e *recEnv) error {
		_, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
		return err
	}},
	{"согласие на автоплатёж", func(ctx context.Context, e *recEnv) error {
		_, err := e.c.ConfirmConsent(ctx, e.user.ID, e.plan.ID, price)
		return err
	}},
}

// Во время техработ абонент ничего не покупает и не меняет: каждое действие отвечает ErrMaintenance, состояние то же.
func TestMaintenanceRefusesUserActions(t *testing.T) {
	for _, a := range userActions {
		t.Run(a.name, func(t *testing.T) {
			e := refusalEnv(t)
			if err := e.cfg.Set("maintenance.on", "true"); err != nil {
				t.Fatal(err)
			}
			before := e.st.Fingerprint()
			if err := a.do(context.Background(), e); !errors.Is(err, core.ErrMaintenance) {
				t.Fatalf("ждали ErrMaintenance, получили %v", err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("во время техработ что-то изменилось")
			}
		})
	}
}

// Без согласия с офертой абонент не платит за новое: покупки и согласия отвечают ErrLegalRequired, денег не трогают.
func TestLegalRequiredRefusesPaidActions(t *testing.T) {
	cases := []struct {
		name string
		do   func(ctx context.Context, e *recEnv) error
	}{
		{"устройство", userActions[3].do},
		{"трафик", userActions[4].do},
		{"платный пробный", userActions[7].do},
		{"согласие на автоплатёж", userActions[14].do},
		{"промокод", func(ctx context.Context, e *recEnv) error {
			_, err := e.c.ApplyPromo(ctx, e.user.ID, "SPRING26")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := refusalEnv(t)
			if err := e.cfg.Set("legal.offer_url", "https://example.com/offer"); err != nil {
				t.Fatal(err)
			}
			before := e.st.Fingerprint()
			if err := tc.do(context.Background(), e); !errors.Is(err, core.ErrLegalRequired) {
				t.Fatalf("ждали ErrLegalRequired, получили %v", err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("без согласия с офертой что-то изменилось")
			}
		})
	}
}

// Неверный ввод на границе ядра отклоняется своим кодом и ничего не меняет.
func TestCoreInputRefusals(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		do   func(e *recEnv) error
		want error
	}{
		{"язык из одной буквы", func(e *recEnv) error { return e.c.SetLang(ctx, e.user.ID, "e") }, core.ErrInvalid},
		{"язык заглавными", func(e *recEnv) error { return e.c.SetLang(ctx, e.user.ID, "EN") }, core.ErrInvalid},
		{"язык длиннее восьми", func(e *recEnv) error { return e.c.SetLang(ctx, e.user.ID, "abcdefghi") }, core.ErrInvalid},
		{"язык с цифрой в начале", func(e *recEnv) error { return e.c.SetLang(ctx, e.user.ID, "e1") }, core.ErrInvalid},
		{"пустое устройство", func(e *recEnv) error { return e.c.DeleteDevice(ctx, e.user.ID, "") }, core.ErrInvalid},
		{"регистрация без Telegram", func(e *recEnv) error { _, err := e.c.Register(ctx, 0, "x", "ru"); return err }, core.ErrInvalid},
		{"приглашённый без Telegram", func(e *recEnv) error {
			_, err := e.c.RegisterRef(ctx, -1, "x", "ru", e.user.RefCode)
			return err
		}, core.ErrInvalid},
		{"кампания без Telegram", func(e *recEnv) error { _, err := e.c.RegisterCampaign(ctx, 0, "x", "ru", "blog1"); return err }, core.ErrInvalid},
		{"длинный комментарий бана", func(e *recEnv) error {
			return e.c.Ban(ctx, core.AsActor(owner), e.user.ID, strings.Repeat("я", 1001))
		}, core.ErrTooLong},
		{"короткий ключ докупки", func(e *recEnv) error { _, _, err := e.c.BuyDeviceOnce(ctx, e.user.ID, 10000, "k"); return err }, core.ErrInvalid},
		{"короткий ключ отмены смены", func(e *recEnv) error { _, err := e.c.CancelPlanOnce(ctx, e.user.ID, "k"); return err }, core.ErrInvalid},
		{"короткий ключ пробного", func(e *recEnv) error {
			_, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, trialPrice, "k")
			return err
		}, core.ErrInvalid},
		{"пробный за ноль", func(e *recEnv) error {
			_, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, 0, "trial-key-000000001")
			return err
		}, core.ErrInvalid},
		{"пробный при живой подписке", func(e *recEnv) error {
			_, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, trialPrice, "trial-key-000000001")
			return err
		}, core.ErrTrialUsed},
		{"пустой токен кабинета", func(e *recEnv) error { _, _, err := e.c.SessionUser(ctx, ""); return err }, core.ErrSessionGone},
		{"длинный токен кабинета", func(e *recEnv) error {
			_, _, err := e.c.SessionUser(ctx, strings.Repeat("a", 129))
			return err
		}, core.ErrSessionGone},
		{"неизвестный токен кабинета", func(e *recEnv) error { _, _, err := e.c.SessionUser(ctx, "nope"); return err }, core.ErrSessionGone},
		{"ссылка отписки не из частей", func(e *recEnv) error { _, err := e.c.Unsubscribe(ctx, "a.b"); return err }, core.ErrInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := refusalEnv(t)
			before := e.st.Fingerprint()
			if err := tc.do(e); !errors.Is(err, tc.want) {
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("отклонённый ввод что-то изменил")
			}
		})
	}
}
