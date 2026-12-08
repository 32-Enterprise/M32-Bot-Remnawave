package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
)

// Токен бота не меняется общим путём настроек: ни записью, ни сбросом, ни заявкой на секрет. Ответ E4051
// «токен бота меняется в «Настройках»», заявки нет, токен прежний. Меняет его только RequestBotToken с проверкой.
func TestBotTokenNotViaSettings(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	for _, c := range []struct {
		name string
		call func() error
	}{
		{"запись", func() error { _, err := e.c.SetSetting(ctx, core.AsActor(owner), "bot.token", "123:good"); return err }},
		{"сброс", func() error { _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "bot.token"); return err }},
		{"секрет", func() error {
			_, err := e.c.RequestSecret(ctx, core.AsActor(owner), "bot.token", "123:good")
			return err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			before := e.st.Fingerprint()
			err := c.call()
			if !errors.Is(err, core.ErrTokenOnBotScreen) || !strings.Contains(err.Error(), "опасных действиях") {
				t.Fatalf("ждали E4051 с подсказкой про опасные действия «Настроек», получили %v", err)
			}
			if e.st.Fingerprint() != before || e.cfg.Secret("bot.token") != "" {
				t.Fatal("отказ что-то изменил")
			}
		})
	}
}

// Отпечаток BOT_TOKEN окружения пишется ядром той же транзакцией и той же записью журнала, что новый токен:
// между записью токена и отпечатка нет окна, в котором процесс выбрал бы не тот токен.
func TestBotTokenSavedWithEnvMark(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	const mark = "отпечаток-окружения"
	deps := core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Telegram: e.tg,
		OwnerID: owner, BotTokenEnvMark: mark}
	c := core.New(deps)
	p, err := c.RequestBotToken(ctx, core.AsActor(owner), "123:good")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AnswerConfirm(ctx, p.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	if e.cfg.Secret("bot.token") != "123:good" || e.cfg.Secret(settings.KeyBotTokenEnv) != mark {
		t.Fatal("токен или отпечаток окружения не записаны")
	}
	if v, ok := e.st.StoredSetting(settings.KeyBotTokenEnv); !ok || v == mark {
		t.Fatalf("отпечаток в базе должен лежать шифротекстом: %v", ok)
	}
	n := 0
	for _, a := range e.st.Audit() {
		if a.Action == "secret.set" && a.Target == "bot.token" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("смена токена в журнале %d раз, ждали одну запись", n)
	}

}
