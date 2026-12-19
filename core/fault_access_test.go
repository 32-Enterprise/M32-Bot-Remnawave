package core_test

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// mailEnv это почтовый абонент с включённой почтой.
func mailEnv(t *testing.T) *emailEnv {
	t.Helper()
	e := newEmailEnv(t)
	mailOn(t, e)
	return e
}

// TestFaultAccess: сбой хранилища при входе, привязке и сессиях доходит до вызывающего ошибкой, не оставляет
// половины привязки, а повтор проходит так же, как без сбоя.
func TestFaultAccess(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "код на почту", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			return e.st, func() error { return e.c.EmailStart(ctxBg, "ivan@example.com", "ru", web) }
		}},
		{name: "вход по коду", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			code := e.codeFor(t, "new@example.com", web)
			return e.st, func() error { _, _, err := e.c.EmailVerify(ctxBg, "new@example.com", code, "ru", web); return err }
		}},
		{name: "неверный код", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			code := e.codeFor(t, "ivan@example.com", web)
			return e.st, func() error {
				_, _, err := e.c.EmailVerify(ctxBg, "ivan@example.com", wrongOf(code), "ru", web)
				return err
			}
		}},
		{name: "привязка почты: код", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			u := e.botUser(t, 4001)
			return e.st, func() error { return e.c.LinkEmailStart(ctxBg, u.ID, "new@example.com", web) }
		}},
		{name: "привязка почты", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			u := e.botUser(t, 4001)
			code := e.linkCode(t, u.ID, "new@example.com")
			return e.st, func() error { _, err := e.c.LinkEmailConfirm(ctxBg, u.ID, "new@example.com", code, web); return err }
		}},
		{name: "привязка почты с вливанием", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			u := e.botUser(t, 4001)
			code := e.linkCode(t, u.ID, "ivan@example.com")
			return e.st, func() error { _, err := e.c.LinkEmailConfirm(ctxBg, u.ID, "ivan@example.com", code, web); return err }
		}},
		{name: "привязка Telegram: ссылка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEmailEnv(t)
			return e.st, func() error { _, err := e.c.LinkTgStart(ctxBg, e.u.ID); return err }
		}},
		{name: "привязка Telegram: открытие", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEmailEnv(t)
			st, err := e.c.LinkTgStart(ctxBg, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.LinkTgOpen(ctxBg, st.Nonce, 5005); return err }
		}},
		{name: "привязка Telegram", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEmailEnv(t)
			e.buy30(t, e.u.ID)
			st, err := e.c.LinkTgStart(ctxBg, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			p, err := e.c.LinkTgOpen(ctxBg, st.Nonce, 5005)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.LinkTgConfirm(ctxBg, p.ID, 5005, "ivan_tg"); return err }
		}},
		{name: "привязка Telegram: отмена", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEmailEnv(t)
			st, err := e.c.LinkTgStart(ctxBg, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			p, err := e.c.LinkTgOpen(ctxBg, st.Nonce, 5005)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.LinkTgCancel(ctxBg, p.ID, 5005) }
		}},
		{name: "отвязка Telegram", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEmailEnv(t)
			e.buy30(t, e.u.ID)
			st, _ := e.c.LinkTgStart(ctxBg, e.u.ID)
			p, _ := e.c.LinkTgOpen(ctxBg, st.Nonce, 5006)
			if _, err := e.c.LinkTgConfirm(ctxBg, p.ID, 5006, "x"); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.UnlinkTelegram(ctxBg, e.u.ID) }
		}},
		{name: "сессия кабинета", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { _, _, err := e.c.OpenSession(ctxBg, e.user.ID, core.SessionWeb, web); return err }
		}},
		{name: "проверка сессии кабинета", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			tok, _, err := e.c.OpenSession(ctxBg, e.user.ID, core.SessionWeb, web)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, _, err := e.c.SessionUser(ctxBg, tok); return err }
		}},
		{name: "выход везде", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			if _, _, err := e.c.OpenSession(ctxBg, e.user.ID, core.SessionWeb, web); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.LogoutAll(ctxBg, e.user.ID) }
		}},
		{name: "вход в кабинет через Telegram: начало", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { _, err := e.c.WebLoginStart(ctxBg, webInfo); return err }
		}},
		{name: "вход в кабинет через Telegram: открытие", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			st, err := e.c.WebLoginStart(ctxBg, webInfo)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.WebLoginOpen(ctxBg, st.Nonce, e.user.TgID); return err }
		}},
		{name: "вход в кабинет через Telegram: ответ", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			st, p := webLogin(t, e, e.user.TgID)
			return e.st, func() error { _, err := e.c.WebLoginAnswer(ctxBg, p.ID, e.user.TgID, st.Code); return err }
		}},
		{name: "вход в кабинет через Telegram: опрос", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			st, p := webLogin(t, e, e.user.TgID)
			if _, err := e.c.WebLoginAnswer(ctxBg, p.ID, e.user.TgID, st.Code); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.WebLoginPoll(ctxBg, st.ID, webInfo); return err }
		}},
		{name: "вход в бота", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { _, _, err := e.c.TgLogin(ctxBg, 7007, "petr", "ru", "", webInfo); return err }
		}},
		{name: "вход в админку: пароль", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			if err := e.c.SetOwnerPassword(ctxBg, ownerPass); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.LoginStart(ctxBg, owner, ownerPass, web); return err }
		}},
		{name: "вход в админку: кнопка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			step := startLogin(t, e)
			return e.st, func() error { return e.c.AnswerLogin(ctxBg, step.ConfirmID, owner, step.Code) }
		}},
		{name: "вход в админку: опрос", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			step := startLogin(t, e)
			if err := e.c.AnswerLogin(ctxBg, step.ConfirmID, owner, step.Code); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, _, _, err := e.c.LoginPoll(ctxBg, step.ConfirmID, step.Nonce, web); return err }
		}},
		{name: "сессия админки", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			step := startLogin(t, e)
			if err := e.c.AnswerLogin(ctxBg, step.ConfirmID, owner, step.Code); err != nil {
				t.Fatal(err)
			}
			_, tok, _, err := e.c.LoginPoll(ctxBg, step.ConfirmID, step.Nonce, web)
			if err != nil || tok == "" {
				t.Fatalf("вход: %v", err)
			}
			e.clock.Add(2 * 60 * 1e9)
			return e.st, func() error { _, _, _, err := e.c.SessionAdmin(ctxBg, tok, web); return err }
		}},
	})
}
