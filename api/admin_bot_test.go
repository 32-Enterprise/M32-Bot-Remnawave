package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Токен бота меняется только экраном «Бот»: общий путь настроек отвечает E4050 с подсказкой, новый токен
// проверяется в Telegram, ждёт «Да» владельца, после «Да» на него ставится вебхук.
func TestAdminBotToken(t *testing.T) {
	e := newAdminEnv(t)
	for path, body := range map[string]string{"/api/admin/settings/set": `{"key":"bot.token","value":"123:good"}`,
		"/api/admin/settings/reset": `{"key":"bot.token"}`} {
		rec := e.post(e.owner, path, body)
		if errCode(t, rec) != core.ErrNoKeys.Code || !strings.Contains(rec.Body.String(), "«Бот»") {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	if rec := e.post(e.owner, "/api/admin/bot/token", `{"token":"123:bad"}`); rec.Code != 400 || errCode(t, rec) != core.ErrBadToken.Code {
		t.Errorf("неверный токен: %d %s", rec.Code, rec.Body)
	}
	rec := e.post(e.owner, "/api/admin/bot/token", `{"token":"123:good"}`)
	var res AdminSettingResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != 200 || !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if e.cfg.Secret("bot.token") != "" {
		t.Fatal("токен сменился до «Да»")
	}
	if err := e.c.AnswerConfirm(context.Background(), res.ConfirmID, adminOwner, true); err != nil {
		t.Fatal(err)
	}
	if e.cfg.Secret("bot.token") != "123:good" || e.tg.webhook != "123:good" || e.tg.changed != "123:good" {
		t.Fatalf("после «Да»: токен сменён %v, вебхук %q, смена доведена %q", e.cfg.Secret("bot.token") == "123:good", e.tg.webhook, e.tg.changed)
	}
}
