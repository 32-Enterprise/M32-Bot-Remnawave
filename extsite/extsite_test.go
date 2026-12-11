package extsite

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

type cfg map[string]string

func (c cfg) String(k string) string { return c[k] }
func (c cfg) Secret(k string) string { return c[k] }

// site поднимает сайт по https и отдаёт связь с ним. h видит каждый запрос.
func site(t *testing.T, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewTLSServer(h)
	t.Cleanup(ts.Close)
	return New(cfg{keyURL: ts.URL + "/api/v1/botlink/", keySecret: "kl_key"}, ts.Client()), ts
}

func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, body)
	}
}

func TestOn(t *testing.T) {
	for _, c := range []struct {
		cfg cfg
		on  bool
	}{
		{cfg{}, false},
		{cfg{keyURL: "https://site.example"}, false},
		{cfg{keySecret: "k"}, false},
		{cfg{keyURL: "https://site.example", keySecret: " "}, false},
		{cfg{keyURL: "https://site.example", keySecret: "k"}, true},
	} {
		if got := New(c.cfg, nil).On(); got != c.on {
			t.Fatalf("%v: %v", c.cfg, got)
		}
	}
}

func TestVlessRequest(t *testing.T) {
	var got *http.Request
	c, _ := site(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		reply(`{"items":[{"sub_id":7,"tg_id":2001,"ref":"6f1c2a4e-0b7d-4a51-9e3f-2d8c1b0a9e77","username":"kv_7","expires_at":"2026-03-15T12:00:00+03:00"}]}`)(w, r)
	})
	list, err := c.Vless(context.Background(), 2001)
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodGet || got.URL.Path != "/api/v1/botlink/vless" || got.URL.Query().Get("tg_id") != "2001" ||
		got.Header.Get("Authorization") != "Bearer kl_key" {
		t.Fatalf("запрос: %s %s %v", got.Method, got.URL, got.Header)
	}
	want := core.ExtVless{SiteID: 7, TgID: 2001, Ref: "6f1c2a4e-0b7d-4a51-9e3f-2d8c1b0a9e77", Username: "kv_7",
		ExpiresAt: time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC)}
	if len(list) != 1 || list[0] != want {
		t.Fatalf("список: %+v", list)
	}
	if _, err := c.Vless(context.Background(), 0); err != nil || got.URL.RawQuery != "" {
		t.Fatalf("весь список: %v %q", err, got.URL.RawQuery)
	}
}

// Одна плохая запись отклоняет весь ответ: подписку по наполовину понятым данным не заводим.
func TestVlessRejectsBad(t *testing.T) {
	item := func(patch string) string {
		base := map[string]any{"sub_id": 7, "tg_id": 2001, "ref": "abc-1", "username": "kv_7", "expires_at": "2026-03-15T12:00:00Z"}
		var p map[string]any
		if err := json.Unmarshal([]byte(patch), &p); err != nil {
			t.Fatal(err)
		}
		for k, v := range p {
			base[k] = v
		}
		b, _ := json.Marshal(base)
		return string(b)
	}
	good := item(`{}`)
	cases := map[string]string{
		"нет списка":       `{}`,
		"список null":      `{"items":null}`,
		"не JSON":          `<html>`,
		"срок без зоны":    `{"items":[` + good + `,` + item(`{"expires_at":"2026-03-15 12:00:00"}`) + `]}`,
		"пустой срок":      `{"items":[` + item(`{"expires_at":""}`) + `]}`,
		"нет номера":       `{"items":[` + item(`{"sub_id":0}`) + `]}`,
		"нет Telegram":     `{"items":[` + item(`{"tg_id":0}`) + `]}`,
		"чужой Telegram":   `{"items":[` + item(`{"tg_id":2002}`) + `]}`,
		"путь в ref":       `{"items":[` + item(`{"ref":"../users"}`) + `]}`,
		"пустой ref":       `{"items":[` + item(`{"ref":""}`) + `]}`,
		"длинный ref":      `{"items":[` + item(`{"ref":"`+strings.Repeat("a", 65)+`"}`) + `]}`,
		"перевод в имени":  `{"items":[` + item(`{"username":"a\nb"}`) + `]}`,
		"разделитель имен": `{"items":[` + item(`{"username":"a\u2028b"}`) + `]}`,
		"номер строкой":    `{"items":[` + item(`{"sub_id":"7"}`) + `]}`,
	}
	for name, body := range cases {
		c, _ := site(t, reply(body))
		if list, err := c.Vless(context.Background(), 2001); err == nil {
			t.Fatalf("%s: ответ принят: %+v", name, list)
		}
	}
}

func TestVlessTooMany(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"items":[`)
	for i := range maxItems + 1 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"sub_id":1,"tg_id":1,"ref":"a","username":"","expires_at":"2026-03-15T12:00:00Z"}`)
	}
	b.WriteString(`]}`)
	c, _ := site(t, reply(b.String()))
	if _, err := c.Vless(context.Background(), 0); err == nil {
		t.Fatal("принят список длиннее предела")
	}
}

func TestMoved(t *testing.T) {
	var body map[string]any
	var got *http.Request
	c, _ := site(t, func(w http.ResponseWriter, r *http.Request) {
		got = r
		json.NewDecoder(r.Body).Decode(&body)
		io.WriteString(w, `{"ok":true}`)
	})
	err := c.Moved(context.Background(), core.ExtVless{SiteID: 7, TgID: 2001, Ref: "abc-1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost || got.URL.Path != "/api/v1/botlink/vless/moved" || got.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("запрос: %s %s", got.Method, got.URL)
	}
	if body["sub_id"] != float64(7) || body["tg_id"] != float64(2001) || body["ref"] != "abc-1" || len(body) != 3 {
		t.Fatalf("тело: %v", body)
	}
	for _, bad := range []string{`{"ok":false}`, `{}`, `nope`} {
		c, _ := site(t, reply(bad))
		if err := c.Moved(context.Background(), core.ExtVless{SiteID: 7, TgID: 2001, Ref: "abc-1"}); err == nil {
			t.Fatalf("%s принят как подтверждение", bad)
		}
	}
}

func TestOthers(t *testing.T) {
	c, _ := site(t, reply(`{"items":[{"title":" AWG Германия ","expires_at":"2026-02-01T00:00:00Z"}],"url":"https://cabinet.example/"}`))
	items, link, err := c.Others(context.Background(), 2001)
	if err != nil || len(items) != 1 || items[0].Title != "AWG Германия" || link != "https://cabinet.example/" {
		t.Fatalf("услуги: %+v %q %v", items, link, err)
	}
	// Плохой адрес кнопки не роняет показ: кнопки просто нет.
	for _, u := range []string{"javascript:alert(1)", "http://cabinet.example", "https://", "https://a.example/\n"} {
		b, _ := json.Marshal(map[string]any{"items": []any{}, "url": u})
		c, _ := site(t, reply(string(b)))
		if _, link, err := c.Others(context.Background(), 2001); err != nil || link != "" {
			t.Fatalf("адрес %q: %q %v", u, link, err)
		}
	}
	c2, _ := site(t, reply(`{"url":"https://a.example"}`))
	if _, _, err := c2.Others(context.Background(), 2001); err == nil {
		t.Fatal("ответ без списка принят")
	}
	// Строки с мусором пропускаются, длинное название обрезается, остальные строки остаются.
	c3, _ := site(t, reply(`{"items":[{"title":"","expires_at":"2026-02-01T00:00:00Z"},{"title":"AWG","expires_at":"завтра"},`+
		`{"title":"a\nb","expires_at":"2026-02-01T00:00:00Z"},{"title":"`+strings.Repeat("я", maxTitle+5)+`","expires_at":"2026-02-01T00:00:00Z"},`+
		`{"title":"Дача","expires_at":"2026-02-01T00:00:00Z"}]}`))
	items, _, err = c3.Others(context.Background(), 2001)
	if err != nil || len(items) != 2 || items[1].Title != "Дача" || []rune(items[0].Title)[maxTitle-1] != '…' || len([]rune(items[0].Title)) != maxTitle {
		t.Fatalf("строки: %+v %v", items, err)
	}
	if _, _, err := c.Others(context.Background(), 0); err == nil {
		t.Fatal("услуги без Telegram ID")
	}
}

// Не 200, перенаправление, не https, лежащий сайт: ошибка без адреса и ключа в тексте.
func TestTransportErrors(t *testing.T) {
	codes := map[int]bool{http.StatusUnauthorized: true, http.StatusForbidden: true, http.StatusInternalServerError: true, http.StatusFound: true}
	for code := range codes {
		c, ts := site(t, func(w http.ResponseWriter, r *http.Request) {
			if code == http.StatusFound {
				http.Redirect(w, r, "/elsewhere", code)
				return
			}
			w.WriteHeader(code)
		})
		_, err := c.Vless(context.Background(), 0)
		if err == nil {
			t.Fatalf("код %d принят", code)
		}
		if strings.Contains(err.Error(), ts.URL) || strings.Contains(err.Error(), "kl_key") {
			t.Fatalf("в ошибке адрес или ключ: %v", err)
		}
	}

	ts := httptest.NewServer(reply(`{"items":[]}`))
	defer ts.Close()
	c := New(cfg{keyURL: ts.URL, keySecret: "kl_key"}, ts.Client())
	if _, err := c.Vless(context.Background(), 0); err == nil {
		t.Fatal("ключ ушёл по http")
	}

	dead, _ := site(t, reply(`{}`))
	dead.cfg = cfg{keyURL: "https://127.0.0.1:1/x", keySecret: "kl_key"}
	_, err := dead.Vless(context.Background(), 0)
	if err == nil || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("лежащий сайт: %v", err)
	}
}

func TestBodyLimit(t *testing.T) {
	c, _ := site(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"items":[],"pad":"`)
		io.WriteString(w, strings.Repeat("a", maxBody))
		io.WriteString(w, `"}`)
	})
	if _, err := c.Vless(context.Background(), 0); err == nil {
		t.Fatal("принят ответ больше предела")
	}
}

func TestPlain(t *testing.T) {
	for s, ok := range map[string]bool{"kv_7": true, "Иван": true, "": true, "a\tb": false, "a\u0085b": false, "a\u2028b": false, "a\u2029b": false, "\xff": false} {
		if plain(s, 64) != ok {
			t.Fatalf("%q", s)
		}
	}
	if plain(strings.Repeat("a", 65), 64) {
		t.Fatal("длинная строка")
	}
}
