package api

import (
	"testing"

	"github.com/32-Enterprise/worker/core/coretest"
)

// Подписка в главной несёт следующее продление тем же сроком: цену купленного срока и когда спишут. Без
// автопродления и автоплатежа продление не запланировано, автопродление с баланса списывает в конце срока.
func TestMeRenewNext(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(11, 100000)
	u, err := e.c.UserByTg(t.Context(), 11)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(t.Context(), e.c, u.ID, tr.ID, 90); err != nil {
		t.Fatal(err)
	}
	sub := func() SubView {
		t.Helper()
		var me MeResponse
		decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
		if me.Sub == nil {
			t.Fatal("нет подписки")
		}
		return *me.Sub
	}
	if s := sub(); s.RenewAmount != 75000 || s.RenewAt != nil || s.RenewAutopay {
		t.Fatalf("без автопродления: %+v", s)
	}
	if rec := e.as(tok, "POST", "/api/app/autorenew", `{"on":true}`); rec.Code != 200 {
		t.Fatalf("автопродление: %d %s", rec.Code, rec.Body)
	}
	if s := sub(); s.RenewAmount != 75000 || s.RenewAt == nil || !s.RenewAt.Equal(s.ExpiresAt) || s.RenewAutopay {
		t.Fatalf("автопродление с баланса: %+v", s)
	}
}
