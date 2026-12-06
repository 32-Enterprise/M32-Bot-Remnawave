package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Токен бота не меняется общим путём настроек: ни записью, ни сбросом, ни заявкой на секрет. Ответ E4050
// с подсказкой про экран «Бот», заявки нет, токен прежний. Меняет его только RequestBotToken с проверкой.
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
			var d interface{ Detail() string }
			if !errors.Is(err, core.ErrNoKeys) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "«Бот»") {
				t.Fatalf("ждали E4050 с подсказкой про «Бот», получили %v", err)
			}
			if e.st.Fingerprint() != before || e.cfg.Secret("bot.token") != "" {
				t.Fatal("отказ что-то изменил")
			}
		})
	}
}
