package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Любая правка текста применяется только после «Да» владельца.
func TestTextsNeedOwnerYes(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)

	res, err := e.c.ChangeText(ctx, core.AsActor(owner), "help.text", "ru", "Новая помощь")
	if err != nil || !res.Pending || e.tx.Raw("help.text", "ru") == "Новая помощь" {
		t.Fatalf("обычный текст без «Да»: %+v %v", res, err)
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil || e.tx.Raw("help.text", "ru") != "Новая помощь" {
		t.Fatalf("после «Да»: %v", err)
	}

	before := e.tx.Raw("topup.manual", "ru")
	const manual = "Переведите {amount}: {details}"
	res, err = e.c.ChangeText(ctx, core.AsActor(owner), "topup.manual", "ru", manual)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("текст оплаты применился без «Да»: %+v", res)
	}
	if e.tx.Raw("topup.manual", "ru") != before {
		t.Fatal("абонент видит новый текст оплаты до «Да»")
	}
	if err := e.c.SetText(ctx, core.AsActor(owner), "topup.manual", "ru", manual); !errors.Is(err, core.ErrConfirmPending) {
		t.Fatalf("SetText: %v", err)
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil {
		t.Fatal(err)
	}
	if e.tx.Raw("topup.manual", "ru") != manual {
		t.Fatalf("после «Да» текст не применился: %q", e.tx.Raw("topup.manual", "ru"))
	}
}

// setText меняет текст и подтверждает «Да» владельца: так тесты видят применённую правку.
func setText(ctx context.Context, c *core.Core, actor int64, key, lang, value string) error {
	res, err := c.ChangeText(ctx, core.AsActor(actor), key, lang, value)
	if err != nil || !res.Pending {
		return err
	}
	return c.AnswerConfirm(ctx, res.ConfirmID, owner, true)
}

// Тексты подтверждений и тревог безопасности из админки не меняются.
func TestProtectedTexts(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	for _, key := range []string{"confirm.done", "confirm.login", "admin.login", "admin.owner_money_web", "admin.denied", "admin.helper_money"} {
		if !core.ProtectedText(key) {
			t.Errorf("%s должен быть защищён", key)
		}
		if _, err := e.c.ChangeText(ctx, core.AsActor(owner), key, "ru", "x"); !errors.Is(err, core.ErrBadText) {
			t.Errorf("%s: %v", key, err)
		}
	}
	if core.ProtectedText("buy.success") || core.ProtectedText("help.text") {
		t.Error("обычные тексты не защищены")
	}
}

// Длинный текст с разметкой: заявка хранит его целиком, владелец видит начало и длину, разметка не экранирована.
func TestLongTextRequest(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	long := strings.Repeat("<b>строка</b> ", 285) // около 4000 знаков
	res, err := e.c.ChangeText(ctx, core.AsActor(owner), "help.text", "ru", long)
	if err != nil || !res.Pending {
		t.Fatalf("%+v %v", res, err)
	}
	e.process(t)
	var details string
	for _, cf := range e.notes.ToConfirm {
		if cf.ConfirmID == res.ConfirmID {
			details = cf.Vars["details"]
		}
	}
	if !strings.Contains(details, "всего 3990 знаков") || !strings.Contains(details, "<b>строка</b>") || strings.Contains(details, `\u003c`) {
		t.Fatalf("сообщение владельцу: %.200q", details)
	}
	if n := len([]rune(details)); n > 2000 {
		t.Fatalf("сообщение слишком длинное: %d", n)
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil {
		t.Fatal(err)
	}
	if e.tx.Raw("help.text", "ru") != long {
		t.Fatal("после «Да» применился не весь текст")
	}
}
