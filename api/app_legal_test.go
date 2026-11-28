package api

import (
	"strings"
	"testing"
)

func TestLegalConsentFlow(t *testing.T) {
	e := newAppEnv(t)
	if err := e.cfg.Set("trial.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	tok := e.login(11)

	// Ссылки не заданы: согласие не спрашивается, поля legal нет.
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Legal != nil {
		t.Fatalf("legal без ссылок: %+v", me.Legal)
	}

	for k, v := range map[string]string{"legal.offer_url": "https://example.com/offer", "legal.privacy_url": "https://example.com/privacy", "legal.version": "2026-12"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	rec := e.as(tok, "GET", "/api/app/me", "")
	golden(t, "me_legal_needed", rec.Body.Bytes())

	// Пока не согласился, пробный закрыт с кодом, по которому страница показывает согласие.
	rec = e.as(tok, "POST", "/api/app/trial", "{}")
	if rec.Code != 428 || !strings.Contains(rec.Body.String(), "E3015") {
		t.Fatalf("пробный без согласия: %d %s", rec.Code, rec.Body)
	}
	golden(t, "error_legal_required", rec.Body.Bytes())

	// Согласие на другую версию не принимается.
	if rec := e.as(tok, "POST", "/api/app/legal/accept", `{"version":"2026-11"}`); rec.Code != 400 {
		t.Fatalf("старая версия: %d %s", rec.Code, rec.Body)
	}
	if rec := e.as(tok, "POST", "/api/app/legal/accept", `{"version":"2026-12"}`); rec.Code != 200 {
		t.Fatalf("согласие: %d %s", rec.Code, rec.Body)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Legal == nil || !me.Legal.Accepted {
		t.Fatalf("после согласия: %+v", me.Legal)
	}
	if rec := e.as(tok, "POST", "/api/app/trial", "{}"); rec.Code != 200 {
		t.Fatalf("пробный после согласия: %d %s", rec.Code, rec.Body)
	}

	// Смена версии просит согласиться снова.
	if err := e.cfg.Set("legal.version", "2027-01"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Legal == nil || me.Legal.Accepted || me.Legal.Version != "2027-01" {
		t.Fatalf("после смены версии: %+v", me.Legal)
	}
}
