package core_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// more.links это свои ссылки владельца в «Ещё» Mini App, connect.other одна ссылка на экране подключения.
// Строка «Текст | ссылка», строки через «;» или перенос, ссылка https:// или t.me/. Плохая запись отклоняется.
func TestAppLinks(t *testing.T) {
	cabinet := core.AppLink{Text: "Личный кабинет", URL: "https://cabinet.example/"}
	cases := []struct {
		name string
		raw  string
		want []core.AppLink
		bad  string // часть подсказки, если запись отклонена
	}{
		{name: "пусто", raw: ""},
		{name: "одна", raw: "Личный кабинет | https://cabinet.example/", want: []core.AppLink{cabinet}},
		{name: "через точку с запятой и t.me", raw: " Личный кабинет|https://cabinet.example/ ; Канал | t.me/sever_news ",
			want: []core.AppLink{cabinet, {Text: "Канал", URL: "https://t.me/sever_news"}}},
		{name: "переносом", raw: "Личный кабинет | https://cabinet.example/\nКанал | https://t.me/sever_news",
			want: []core.AppLink{cabinet, {Text: "Канал", URL: "https://t.me/sever_news"}}},
		{name: "http", raw: "Кабинет | http://cabinet.example", bad: "https://"},
		{name: "без ссылки", raw: "Кабинет", bad: "Текст | ссылка"},
		{name: "без текста", raw: " | https://cabinet.example", bad: "Текст | ссылка"},
		{name: "длинный текст", raw: strings.Repeat("я", 41) + " | https://cabinet.example", bad: "40"},
		{name: "больше пяти", raw: strings.Repeat("Кабинет | https://cabinet.example;", 6), bad: "5"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			err := e.cfg.Set("more.links", c.raw)
			if c.bad != "" {
				if err == nil || !strings.Contains(err.Error(), c.bad) {
					t.Fatalf("ждали отказ с %q, получили %v", c.bad, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := e.c.AppLinks(); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ссылки %+v, ждали %+v", got, c.want)
			}
		})
	}
}

func TestConnectOther(t *testing.T) {
	e := newEnv(t)
	if _, ok := e.c.ConnectOther(); ok {
		t.Fatal("пустая настройка дала ссылку")
	}
	if err := e.cfg.Set("connect.other", "Кабинет | https://a.example; Канал | https://t.me/x"); err == nil {
		t.Fatal("две ссылки в connect.other приняты")
	}
	if err := e.cfg.Set("connect.other", "Другие протоколы | https://cabinet.example"); err != nil {
		t.Fatal(err)
	}
	if l, ok := e.c.ConnectOther(); !ok || l != (core.AppLink{Text: "Другие протоколы", URL: "https://cabinet.example"}) {
		t.Fatalf("ссылка %+v %v", l, ok)
	}
}
