package api

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Поиск по всей админке: ник даёт абонентов точным первым, номер платежа даёт платёж; помощник без права stats
// группы «Платежи» не получает; пустой и длинный запрос отклоняются с кодом ошибки.
func TestAdminSearchGolden(t *testing.T) {
	e := newAdminEnv(t)
	e.subscriber(2001, "ivan_petrov")
	e.subscriber(2002, "ivan")
	p := e.payment(3001, "manual", 25000)
	if _, err := e.c.SavePromo(contextBG, e.c.ConsoleActor(), core.Promo{Code: "IVAN2026", Kind: core.PromoDays, Value: 7, MaxUses: 10}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SaveCampaign(contextBG, e.c.ConsoleActor(), core.Campaign{Code: "ivblog", Name: "Блог Ивана", Active: true}); err != nil {
		t.Fatal(err)
	}
	search := func(cookie, q string) string {
		t.Helper()
		rec := e.get(cookie, "/api/admin/search?q="+url.QueryEscape(q))
		if rec.Code != 200 {
			t.Fatalf("%q: %d %s", q, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	golden(t, "admin_search_nick", []byte(search(e.owner, "@ivan")))
	golden(t, "admin_search_text", []byte(search(e.owner, "iv")))
	golden(t, "admin_search_payment", []byte(search(e.owner, fmt.Sprintf("#%d", p.ID))))

	helper := e.helper(70, core.PermUsers)
	if got := strings.TrimSpace(search(helper, fmt.Sprintf("#%d", p.ID))); got != "{}" {
		t.Errorf("помощник без stats ищет платёж: %s", got)
	}
	for _, tc := range []struct {
		q      string
		status int
		code   string
	}{{"", 400, core.ErrInvalid.Code}, {" ", 400, core.ErrInvalid.Code}, {strings.Repeat("я", 65), 413, core.ErrTooLong.Code}} {
		rec := e.get(e.owner, "/api/admin/search?q="+url.QueryEscape(tc.q))
		if rec.Code != tc.status || errCode(t, rec) != tc.code {
			t.Errorf("%q: %d %s", tc.q, rec.Code, rec.Body)
		}
	}
}
