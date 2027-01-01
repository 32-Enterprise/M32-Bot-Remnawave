package panel

import (
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// WebhookHandler принимает вебхуки панели: проверяет подпись секретом из настроек и передаёт событие ядру.
// Неверная подпись получает 401 и ничего не меняет.
func WebhookHandler(c *core.Core, secret func() string, log *slog.Logger) http.Handler {
	seen := &replays{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := VerifyWebhook(r, secret(), time.Now())
		if err != nil {
			log.Warn("вебхук панели отклонён", "err", err, "ip", r.RemoteAddr)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ev, err := ParseEvent(body)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// Тот же подписанный вебхук второй раз (повтор панели или чужая копия) не обрабатывается, ответ 200.
		sig := replayKey(r.Header.Get(HeaderSignature))
		if !seen.first(sig, time.Now()) {
			w.WriteHeader(http.StatusOK)
			return
		}
		ce := core.PanelEvent{Scope: ev.Scope, Name: ev.Name}
		if ev.User != nil {
			ce.TgID, ce.Username, ce.PanelUUID = ev.User.TelegramID, ev.User.Username, ev.User.Ref()
			ce.SubURL = ev.User.SubscriptionURL
		}
		if err := c.HandlePanelEvent(r.Context(), ce); err != nil {
			seen.forget(sig)
			log.Error("событие панели не обработано", "event", ev.Name, "err", err)
			http.Error(w, "retry later", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

// replayKeep это сколько помнится подпись вебхука: дольше WebhookMaxAge, после него метка времени всё равно не пройдёт.
const replayKeep = 2 * WebhookMaxAge

// maxReplays это предел памяти: при переполнении сначала уходят просроченные подписи.
const maxReplays = 10000

// replays помнит подписи принятых вебхуков. Подпись это HMAC тела с меткой времени, поэтому у разных событий
// она разная, а повтор того же события даёт ту же подпись.
type replays struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

// first говорит, что подпись видим впервые, и запоминает её.
func (r *replays) first(sig string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = map[string]time.Time{}
	}
	if at, ok := r.seen[sig]; ok && now.Sub(at) < replayKeep {
		return false
	}
	if len(r.seen) >= maxReplays {
		for k, at := range r.seen {
			if now.Sub(at) >= replayKeep {
				delete(r.seen, k)
			}
		}
		if len(r.seen) >= maxReplays { // всё свежее: самые старые не нужнее новых
			clear(r.seen)
		}
	}
	r.seen[sig] = now
	return true
}

// forget забывает подпись: событие не обработалось, панель повторит его, и повтор должен пройти.
func (r *replays) forget(sig string) {
	r.mu.Lock()
	delete(r.seen, sig)
	r.mu.Unlock()
}

// replayKey это ключ повтора: раскодированные байты подписи. Та же подпись другим регистром или с пробелами
// по краям это тот же ключ.
func replayKey(header string) string {
	h := strings.TrimSpace(header)
	if b, err := hex.DecodeString(h); err == nil {
		return string(b)
	}
	return strings.ToLower(h)
}
