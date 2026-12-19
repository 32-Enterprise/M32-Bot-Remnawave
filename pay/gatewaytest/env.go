package gatewaytest

import (
	"context"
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
