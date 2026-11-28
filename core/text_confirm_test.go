package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/bini69-oi/worker/core"
	"github.com/bini69-oi/worker/texts"
)

// Тексты шагов оплаты меняются только через «Да» владельца, остальные сразу.
func TestPaymentTextsNeedOwnerYes(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)

	res, err := e.c.ChangeText(ctx, owner, "help.text", "ru", "Новая помощь")
	if err != nil || res.Pending || e.tx.Raw("help.text", "ru") != "Новая помощь" {
		t.Fatalf("обычный текст: %+v %v", res, err)
	}

	before := e.tx.Raw("topup.manual", "ru")
	const manual = "Переведите {amount}: {details}"
	res, err = e.c.ChangeText(ctx, owner, "topup.manual", "ru", manual)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("текст оплаты применился без «Да»: %+v", res)
	}
	if e.tx.Raw("topup.manual", "ru") != before {
		t.Fatal("абонент видит новый текст оплаты до «Да»")
	}
	if err := e.c.SetText(ctx, owner, "topup.manual", "ru", manual); !errors.Is(err, core.ErrConfirmPending) {
		t.Fatalf("SetText: %v", err)
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil {
		t.Fatal(err)
	}
	if e.tx.Raw("topup.manual", "ru") != manual {
		t.Fatalf("после «Да» текст не применился: %q", e.tx.Raw("topup.manual", "ru"))
	}
}

// Список текстов шагов оплаты: каждый ключ из таблицы существует, а ключи оплаты из набора текстов в неё попадают.
func TestPaymentTextKeysTable(t *testing.T) {
	have := map[string]bool{}
	for _, d := range texts.Defs() {
		have[d.Key] = true
	}
	for _, p := range core.PaymentTextPrefixes {
		found := false
		for k := range have {
			if strings.HasPrefix(k, p) {
				found = true
			}
		}
		if !found {
			t.Errorf("в таблице префикс %q, а текстов с ним нет", p)
		}
	}
	for _, key := range []string{"buy.success", "buy.confirm", "topup.manual", "topup.link", "pay.status.paid", "stars.desc", "btn.pay", "btn.topup", "btn.pay_balance",
		"app.pay_waiting", "app.topup_title", "app.buy_pay", "app.stars_title", "paysupport.text"} {
		if !have[key] {
			t.Fatalf("ключа %s нет среди текстов", key)
		}
		if !core.PaymentText(key) {
			t.Errorf("%s должен идти через «Да»", key)
		}
	}
	for _, key := range []string{"help.text", "menu.title", "bot.too_fast", "btn.back", "app.home_buy", "err.banned"} {
		if core.PaymentText(key) {
			t.Errorf("%s не должен идти через «Да»", key)
		}
	}
}
