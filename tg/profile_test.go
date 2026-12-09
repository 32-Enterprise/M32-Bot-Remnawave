package tg

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Профиль бота: имя, описание и короткое описание читаются и ставятся по языку (пустой: для всех), пустая строка
// снимает своё значение языка.
func TestProfileMethods(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		method   string
		response string
		wantBody string
		call     func(c *Client) (any, error)
		want     any
	}{
		{"getMyName", "getMyName", `{"ok":true,"result":{"name":"Север"}}`, `{"language_code":"ru"}`,
			func(c *Client) (any, error) { return c.GetMyName(ctx, "ru") }, "Север"},
		{"getMyName для всех", "getMyName", `{"ok":true,"result":{"name":"Sever"}}`, `{}`,
			func(c *Client) (any, error) { return c.GetMyName(ctx, "") }, "Sever"},
		{"setMyName", "setMyName", `{"ok":true,"result":true}`, `{"name":"Север","language_code":"ru"}`,
			func(c *Client) (any, error) { return nil, c.SetMyName(ctx, "Север", "ru") }, nil},
		{"setMyName снять", "setMyName", `{"ok":true,"result":true}`, `{"name":"","language_code":"en"}`,
			func(c *Client) (any, error) { return nil, c.SetMyName(ctx, "", "en") }, nil},
		{"getMyDescription", "getMyDescription", `{"ok":true,"result":{"description":"Быстрый доступ"}}`, `{}`,
			func(c *Client) (any, error) { return c.GetMyDescription(ctx, "") }, "Быстрый доступ"},
		{"setMyDescription", "setMyDescription", `{"ok":true,"result":true}`, `{"description":"Быстрый доступ"}`,
			func(c *Client) (any, error) { return nil, c.SetMyDescription(ctx, "Быстрый доступ", "") }, nil},
		{"getMyShortDescription", "getMyShortDescription", `{"ok":true,"result":{"short_description":"VPN"}}`,
			`{"language_code":"en"}`,
			func(c *Client) (any, error) { return c.GetMyShortDescription(ctx, "en") }, "VPN"},
		{"setMyShortDescription", "setMyShortDescription", `{"ok":true,"result":true}`,
			`{"short_description":"VPN","language_code":"en"}`,
			func(c *Client) (any, error) { return nil, c.SetMyShortDescription(ctx, "VPN", "en") }, nil},
		{"removeMyProfilePhoto", "removeMyProfilePhoto", `{"ok":true,"result":true}`, ``,
			func(c *Client) (any, error) { return nil, c.RemoveMyProfilePhoto(ctx) }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				gotPath, gotBody = r.URL.Path, string(b)
				_, _ = w.Write([]byte(tc.response))
			}))
			defer srv.Close()
			got, err := tc.call(newTestClient(srv))
			if err != nil {
				t.Fatal(err)
			}
			if gotPath != "/bot"+testToken+"/"+tc.method {
				t.Fatalf("путь %s", gotPath)
			}
			if tc.wantBody != "" && !sameJSON(t, gotBody, tc.wantBody) {
				t.Fatalf("тело\n got %s\nwant %s", gotBody, tc.wantBody)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("результат %#v, ждали %#v", got, tc.want)
			}
		})
	}
}

// Аватар уходит новым файлом в multipart: поле photo это InputProfilePhotoStatic со ссылкой attach:// на часть
// с JPEG.
func TestSetMyProfilePhoto(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bot"+testToken+"/setMyProfilePhoto" {
			t.Errorf("путь %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if got := r.FormValue("photo"); !sameJSON(t, got, `{"type":"static","photo":"attach://avatar"}`) {
			t.Errorf("photo %s", got)
		}
		f, h, err := r.FormFile("avatar")
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(f)
		if string(data) != "JPEGDATA" || h.Header.Get("Content-Type") != "image/jpeg" || !strings.HasSuffix(h.Filename, ".jpg") {
			t.Errorf("файл %q тип %q имя %q", data, h.Header.Get("Content-Type"), h.Filename)
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer srv.Close()
	if err := newTestClient(srv).SetMyProfilePhoto(context.Background(), []byte("JPEGDATA")); err != nil {
		t.Fatal(err)
	}
}

// Профиль не ждёт retry_after: у setMyName частота считается часами, и запрос владельца получает отказ сразу,
// с кодом и временем ожидания.
func TestProfileNoRetryOn429(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 3600","parameters":{"retry_after":3600}}`))
	}))
	defer srv.Close()
	c := newTestClient(srv)
	c.Sleep = func(context.Context, time.Duration) error {
		t.Fatal("клиент ждёт retry_after")
		return nil
	}
	ctx := context.Background()
	for name, call := range map[string]func() error{
		"setMyName":             func() error { return c.SetMyName(ctx, "Север", "") },
		"setMyDescription":      func() error { return c.SetMyDescription(ctx, "x", "") },
		"setMyShortDescription": func() error { return c.SetMyShortDescription(ctx, "x", "") },
		"setMyProfilePhoto":     func() error { return c.SetMyProfilePhoto(ctx, []byte("JPEGDATA")) },
		"removeMyProfilePhoto":  func() error { return c.RemoveMyProfilePhoto(ctx) },
		"getMyName": func() error {
			_, err := c.GetMyName(ctx, "")
			return err
		},
	} {
		calls = 0
		var te *Error
		if err := call(); !errors.As(err, &te) || te.Code != 429 || te.RetryAfter != 3600 || calls != 1 {
			t.Errorf("%s: err=%v вызовов %d", name, err, calls)
		}
	}
}
