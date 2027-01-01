package panel_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/panel"
)

// Перевыпуск ссылки в панели: вебхук со ссылкой, которой нет в базе, ставит синхронизацию подписки, а она запишет
// ссылку, которую панель выдаёт сейчас.
func TestWebhookLinkRevokedSyncsSub(t *testing.T) {
	st := coretest.NewStore()
	now := time.Now().UTC()
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(now), Config: coretest.NewConfig(t)})
	h := panel.WebhookHandler(c, func() string { return hookSecret }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	err := st.Tx(t.Context(), func(tx core.Tx) error {
		id, err := tx.CreateUser(core.User{TgID: 777, Lang: "ru", RefCode: "tg777", CreatedAt: now})
		if err != nil {
			return err
		}
		_, err = tx.SaveSub(core.Subscription{UserID: id, PeriodDays: 30, PanelUUID: "42", SubURL: "https://sub.example.com/Old0000000",
			Status: core.SubActive, ExpiresAt: now.Add(20 * 24 * time.Hour), CreatedAt: now, UpdatedAt: now})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	stamp := now.Format("2006-01-02T15:04:05.000Z")
	body := `{"scope":"user","event":"user.revoked","timestamp":"` + stamp + `","data":{"id":42,"shortUuid":"Ab3dEf6hIj",` +
		`"username":"u777","status":"ACTIVE","trafficLimitBytes":0,"trafficLimitStrategy":"NO_RESET",` +
		`"expireAt":"2027-01-01T00:00:00.000Z","telegramId":777,"subRevokedAt":"` + stamp + `",` +
		`"subscriptionUrl":"https://sub.example.com/Ab3dEf6hIj","activeInternalSquads":[],` +
		`"userTraffic":{"usedTrafficBytes":0,"firstConnectedAt":null}},"meta":null}`

	w := httptest.NewRecorder()
	h.ServeHTTP(w, signedRequest(body, hookSecret))
	if w.Code != http.StatusOK || st.Pending(core.KindPanelSync) != 1 {
		t.Fatalf("перевыпуск в панели: код %d, синхронизаций %d", w.Code, st.Pending(core.KindPanelSync))
	}
}
