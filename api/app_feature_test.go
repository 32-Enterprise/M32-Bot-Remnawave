package api

import (
	"slices"
	"testing"
)

// Mini App выключен: любой запрос кабинета и новый вход отвечают E1007, а включённые разделы видны в /me.
func TestAppFeatureOff(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(71)
	var me struct {
		Features []string `json:"features"`
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if !slices.Contains(me.Features, "gifts") || !slices.Contains(me.Features, "app") {
		t.Fatalf("разделы в /me: %v", me.Features)
	}
	if err := e.cfg.Set("gifts.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if slices.Contains(me.Features, "gifts") {
		t.Fatalf("выключенные подарки остались в /me: %v", me.Features)
	}
	if err := e.cfg.Set("feature.app", "false"); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"GET", "/api/app/me"}, {"GET", "/api/app/tariffs"}, {"GET", "/api/app/devices"}} {
		var out ErrorBody
		rec := e.as(tok, c[0], c[1], "")
		decode(t, rec, &out)
		if rec.Code != 403 || out.Code != "E1007" {
			t.Errorf("%s %s при выключенном Mini App: %d %+v", c[0], c[1], rec.Code, out)
		}
	}
	var out ErrorBody
	rec := e.req("POST", "/api/app/session/tg", tgBody(initData(72, "ru", e.clock.Now())))
	decode(t, rec, &out)
	if rec.Code != 403 || out.Code != "E1007" {
		t.Fatalf("вход в выключенный Mini App: %d %+v", rec.Code, out)
	}
	emailOn(t, e)
	var methods LoginMethodsResponse
	decode(t, e.req("GET", "/api/app/login/methods", ""), &methods)
	if methods.Email {
		t.Fatal("вход по почте предлагается в выключенный кабинет")
	}
	var mail ErrorBody
	rec = e.req("POST", "/api/app/email/start", `{"email":"x@example.com","lang":"ru"}`)
	decode(t, rec, &mail)
	if rec.Code != 403 || mail.Code != "E1007" {
		t.Fatalf("вход по почте в выключенный кабинет: %d %+v", rec.Code, mail)
	}
}
