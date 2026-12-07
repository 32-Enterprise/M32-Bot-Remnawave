package api

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Режим Mini App одной кнопкой: без https отказ E1061 и ничего не меняется, выключение возвращает режим text,
// чужой JSON отклоняется на границе.
func TestAdminMiniAppMode(t *testing.T) {
	e := newAdminEnv(t)
	if err := e.cfg.Set("feature.app", "false"); err != nil {
		t.Fatal(err)
	}
	rec := e.post(e.owner, "/api/admin/miniapp/mode", `{"on":true}`)
	if rec.Code == 200 || errCode(t, rec) != core.ErrNeedHTTPS.Code {
		t.Fatalf("без https: %d %s", rec.Code, rec.Body)
	}
	if e.cfg.Bool("feature.app") || e.cfg.Bool("app.miniapp") || e.cfg.String("bot.mode") != "text" {
		t.Fatal("отказ что-то изменил")
	}
	if rec := e.post(e.owner, "/api/admin/miniapp/mode", `{"on":"да"}`); rec.Code != 400 {
		t.Errorf("чужой JSON: %d %s", rec.Code, rec.Body)
	}
	for k, v := range map[string]string{"feature.app": "true", "bot.mode": "app"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if rec := e.post(e.owner, "/api/admin/miniapp/mode", `{"on":false}`); rec.Code != 200 {
		t.Fatalf("выключение: %d %s", rec.Code, rec.Body)
	}
	if e.cfg.String("bot.mode") != "text" {
		t.Fatalf("режим после выключения %q", e.cfg.String("bot.mode"))
	}
}
