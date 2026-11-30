package core_test

import (
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Сбой базы при чтении строки админа это не отказ в праве: ошибка уходит наверх, «denied:» в журнал не пишется,
// тревоги владельцу нет, деньги и бан не меняются.
func TestAdminReadFaultIsNotDenial(t *testing.T) {
	cases := []struct {
		name   string
		method string
		skip   int
		action string
		run    func(e *env) error
	}{
		{"начисление помощником", "Tx.Admin", 0, "balance.adjust", func(e *env) error {
			_, err := e.c.AdminAdjust(ctxBg, core.AsActor(50), e.user.ID, 500, "тест")
			return err
		}},
		{"проверка адреса API", "Store.AdminByTg", 0, "api", func(e *env) error {
			_, err := e.c.Require(ctxBg, core.AsActor(50), core.PermGrant, "api")
			return err
		}},
		{"бан помощника помощником", "Tx.Admin", 1, "user.ban", func(e *env) error {
			return e.c.Ban(ctxBg, core.AsActor(50), e.user.ID, "тест")
		}},
		{"бан владельцем", "Tx.Admin", 0, "user.ban", func(e *env) error {
			return e.c.Ban(ctxBg, core.AsActor(owner), e.user.ID, "тест")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, f := faulty(t, newEnv)
			helperWith(t, e, 50, core.PermGrant, core.PermBan)
			// Цель бана тоже помощник: помощник его не банит, а при сбое чтения не должен банить тем более.
			helperWith(t, e, e.user.TgID, core.PermUsers)
			e.process(t)
			before, alarms := e.st.Fingerprint(), alerts(e, "admin.denied")
			f.armName(tc.method, tc.skip)
			err := tc.run(e)
			f.arm(0)
			if !errors.Is(err, errFault) {
				t.Fatalf("сбой чтения админа: ждали ошибку базы, получили %v", err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("сбой базы что-то изменил")
			}
			e.process(t)
			if deniedAudit(e, 50, tc.action) != 0 || deniedAudit(e, owner, tc.action) != 0 || alerts(e, "admin.denied") != alarms {
				t.Fatal("сбой базы записан как отказ в праве и ушёл владельцу тревогой")
			}
		})
	}
}
