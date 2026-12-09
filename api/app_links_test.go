package api

import "testing"

// Свои ссылки владельца: more.links приходят в me для «Ещё», connect.other в ответе подключения.
func TestAppLinksInMeAndConnect(t *testing.T) {
	e := newAppEnv(t)
	for k, v := range map[string]string{"more.links": "Личный кабинет | https://cabinet.example; Канал | t.me/example_news",
		"connect.other": "Другие протоколы | https://cabinet.example"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	tok := e.login(51)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if len(me.Links) != 2 || me.Links[0] != (LinkView{Text: "Личный кабинет", URL: "https://cabinet.example"}) ||
		me.Links[1].URL != "https://t.me/example_news" {
		t.Fatalf("ссылки в me: %+v", me.Links)
	}
	e.bought(51, e.tariff("Месяц", 25000, 3, 100))
	var con ConnectResponse
	decode(t, e.as(tok, "GET", "/api/app/connect", ""), &con)
	if con.Other == nil || *con.Other != (LinkView{Text: "Другие протоколы", URL: "https://cabinet.example"}) {
		t.Fatalf("ссылка на экране подключения: %+v", con.Other)
	}
}
