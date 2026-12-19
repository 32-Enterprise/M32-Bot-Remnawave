package gatewaytest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay"
)

// Env это стенд кассы с настоящим ядром на фейковом хранилище: абонент с Telegram ID 1001, часы, которые двигает
// тест, и обработчик вебхуков. Нужен проверкам кассы сверх общего набора: сверка, возврат, ответ кассе.
type Env struct {
	Core  *core.Core
	Store *coretest.Store
	Clock *coretest.Clock
	User  core.User
	hooks http.Handler
}

// NewEnv собирает стенд, в котором касса g включена.
func NewEnv(t *testing.T, g pay.Gateway) *Env {
	t.Helper()
	e := newEnv(t, g)
	return &Env{Core: e.c, Store: e.st, Clock: e.clock, User: e.user, hooks: e.h}
}

// Post отдаёт вебхук обработчику касс, как его отдал бы сервер, и возвращает ответ кассе.
func (e *Env) Post(r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	e.hooks.ServeHTTP(w, r)
	return w
}

// Balance отдаёт баланс абонента.
func (e *Env) Balance(t *testing.T) int64 {
	t.Helper()
	u, err := e.Store.User(context.Background(), e.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	return u.Balance
}

// AdminKeys отдаёт ключи событий админам из очереди по порядку.
func (e *Env) AdminKeys(t *testing.T) []string {
	t.Helper()
	return e.taskKeys(t, core.KindNotifyAdmin)
}

// NotifyKeys отдаёт ключи уведомлений абоненту из очереди по порядку.
func (e *Env) NotifyKeys(t *testing.T) []string {
	t.Helper()
	return e.taskKeys(t, core.KindNotifyUser)
}

func (e *Env) taskKeys(t *testing.T, kind string) []string {
	t.Helper()
	var out []string
	for _, task := range e.Store.Tasks() {
		if task.Kind != kind {
			continue
		}
		var n struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(task.Payload, &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n.Key)
	}
	return out
}
