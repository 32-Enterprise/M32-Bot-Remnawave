package main

import (
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/settings"
)

func TestStartWarnsWithoutPanelWebhookSecret(t *testing.T) {
	tgSrv, _ := fakeTelegram(t)
	env := Env{
		BotToken: "123456:secret-bot-token", OwnerID: 1, PublicURL: "https://bot.example.com",
		PanelURL: "http://127.0.0.1:1", PanelToken: "secret-panel-token",
		SecretKey: settings.NewKey(), DBPath: filepath.Join(t.TempDir(), "w.db"), TelegramURL: tgSrv.URL,
	}
	var logs syncBuf
	a, err := build(env, slog.NewJSONHandler(&logs, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer a.db.Close()
	if !strings.Contains(logs.String(), "секрет вебхука панели не задан") {
		t.Fatalf("нет предупреждения при пустом секрете: %s", logs.String())
	}
	if strings.Contains(logs.String(), env.PanelToken) {
		t.Fatal("токен панели попал в журнал")
	}
}
