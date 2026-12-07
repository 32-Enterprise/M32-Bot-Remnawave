//go:build demo

package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/tg"
)

// demoTelegram это фейковый Bot API витрины: всё как у recordingTelegram, а загрузка фото отвечает сообщением
// с фото, как настоящий Telegram, чтобы «Оформление» могло сохранить фото экрана.
type demoTelegram struct {
	recordingTelegram
}

func (d *demoTelegram) handler(w http.ResponseWriter, req *http.Request) {
	if strings.HasSuffix(req.URL.Path, "/sendPhoto") {
		_, _ = io.Copy(io.Discard, req.Body)
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":9,"chat":{"id":1},` +
			`"photo":[{"file_id":"demo-photo","file_unique_id":"demo-photo-u","width":1280,"height":640}]}}`))
		return
	}
	d.recordingTelegram.handler(w, req)
}

func newDemoServer(d *demoTelegram) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(d.handler))
}

// demoSquads это сквады для экрана тарифов. paneltest их не знает и отвечает 404, а с 404 экраны «Тарифы»
// и «Промокоды» не открываются (это отдельная находка): витрина отдаёт их сама, остальное идёт в фейковую панель.
const demoSquads = `{"response":{"total":3,"internalSquads":[` +
	`{"uuid":"9b1f0c2e-0000-4000-8000-000000000001","name":"Европа","info":{"membersCount":14}},` +
	`{"uuid":"9b1f0c2e-0000-4000-8000-000000000002","name":"Азия","info":{"membersCount":3}},` +
	`{"uuid":"9b1f0c2e-0000-4000-8000-000000000003","name":"Обход белых списков","info":{"membersCount":8}}]}}`

func newDemoPanel(target string) *httptest.Server {
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/internal-squads" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(demoSquads))
			return
		}
		proxy.ServeHTTP(w, r)
	}))
}

// loginButton ищет в сообщениях владельцу кнопку входа с кодом code и отдаёт её данные.
func (d *demoTelegram) loginButton(code string) string {
	for _, m := range d.messagesTo(demoOwner) {
		raw, _ := json.Marshal(m["reply_markup"])
		var markup struct {
			Rows [][]struct {
				Text string `json:"text"`
				Data string `json:"callback_data"`
			} `json:"inline_keyboard"`
		}
		if s, ok := m["reply_markup"].(string); ok {
			raw = []byte(s)
		}
		if json.Unmarshal(raw, &markup) != nil {
			continue
		}
		for _, row := range markup.Rows {
			for _, b := range row {
				if b.Text == code && b.Data != "" {
					return b.Data
				}
			}
		}
	}
	return ""
}

// demoLogin проходит ворота и вход владельца так же, как человек: пароль, код на экране, нажатие кнопки с этим
// кодом в Telegram (обновление уходит боту, как от настоящего Telegram), опрос. Отдаёт куки ворот и сессии.
func demoLogin(ctx context.Context, a *app, d *demoTelegram, base, gateURL string) ([]demoCookie, error) {
	if err := a.core.SetOwnerPassword(ctx, demoPassword); err != nil {
		return nil, err
	}
	_, _, hdr := httpDo(ctx, "GET", gateURL, "", "")
	gate := cookieFrom(hdr, api.GateCookie)
	if gate == "" {
		return nil, errors.New("ссылка ворот не поставила куку")
	}
	code, raw, _ := httpDo(ctx, "POST", base+"/api/admin/login", fmt.Sprintf(`{"tg_id":%d,"password":%q}`, demoOwner, demoPassword), gate)
	var started struct{ ID, Code string }
	if code != 200 || json.Unmarshal([]byte(raw), &started) != nil {
		return nil, fmt.Errorf("вход паролем: %d %s", code, raw)
	}
	var data string
	for i := 0; i < 100 && data == ""; i++ {
		data = d.loginButton(started.Code)
		if data == "" {
			time.Sleep(100 * time.Millisecond)
		}
	}
	if data == "" {
		return nil, errors.New("сообщение с кнопками входа не пришло в Telegram")
	}
	chat := tg.Chat{ID: demoOwner, Type: "private"}
	select {
	case a.tg.updates <- tg.Update{UpdateID: 1, CallbackQuery: &tg.CallbackQuery{ID: "demo-login", From: tg.User{ID: demoOwner, FirstName: "Владелец"},
		Message: &tg.Message{MessageID: 7, Chat: chat}, Data: data}}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	for range 100 {
		code, raw, hdr := httpDo(ctx, "POST", base+"/api/admin/login/poll", fmt.Sprintf(`{"id":%q}`, started.ID), gate)
		if session := cookieFrom(hdr, api.AdminCookie); code == 200 && session != "" {
			return []demoCookie{{Name: api.GateCookie, Value: strings.TrimPrefix(gate, api.GateCookie+"="), Path: "/"},
				{Name: api.AdminCookie, Value: strings.TrimPrefix(session, api.AdminCookie+"="), Path: "/api/admin"}}, nil
		} else if code != 200 {
			return nil, fmt.Errorf("опрос входа: %d %s", code, raw)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, errors.New("вход не подтвердился за 10 секунд")
}

// httpDo делает запрос к витрине с куками cookie, как страница: запись с заголовком X-Worker.
func httpDo(ctx context.Context, method, target, body, cookie string) (int, string, http.Header) {
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		return 0, err.Error(), nil
	}
	if method != http.MethodGet {
		req.Header.Set("X-Worker", "1")
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err.Error(), nil
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw), resp.Header
}

func cookieFrom(h http.Header, name string) string {
	for _, c := range (&http.Response{Header: h}).Cookies() {
		if c.Name == name && c.Value != "" {
			return c.Name + "=" + c.Value
		}
	}
	return ""
}

// demoInitData подписывает данные запуска Mini App токеном бота, как это делает Telegram: абонент с живой подпиской
// (active) и абонент без подписки (none).
func demoInitData(sd *seeder) map[string]string {
	out := map[string]string{}
	for name, u := range map[string]demoPerson{"active": sd.people[0], "none": sd.people[len(sd.people)-1]} {
		user, _ := json.Marshal(map[string]any{"id": u.tg, "first_name": u.first, "username": u.name, "language_code": u.lang})
		v := url.Values{"auth_date": {strconv.FormatInt(time.Now().Unix(), 10)}, "query_id": {"demo"}, "user": {string(user)}}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		lines := make([]string, len(keys))
		for i, k := range keys {
			lines[i] = k + "=" + v.Get(k)
		}
		key := hmac.New(sha256.New, []byte("WebAppData"))
		key.Write([]byte(demoBotToken))
		sum := hmac.New(sha256.New, key.Sum(nil))
		sum.Write([]byte(strings.Join(lines, "\n")))
		v.Set("hash", hex.EncodeToString(sum.Sum(nil)))
		out[name] = v.Encode()
	}
	return out
}

// demoDevices ждёт, пока очередь донесёт подписки до фейковой панели, и привязывает устройства абоненту с подпиской.
func demoDevices(ctx context.Context, pn *paneltest.Panel, sd *seeder) {
	want := sd.people[0].tg
	for range 100 {
		for _, u := range pn.Users() {
			if u.TelegramID != want {
				continue
			}
			now := time.Now()
			pn.SetDevice(u.Username, "demo-iphone", paneltest.DeviceDetail{Platform: "iOS", Model: "iPhone 15", UserAgent: "Happ/3.2 iOS", UpdatedAt: now.Add(-20 * time.Minute)})
			pn.SetDevice(u.Username, "demo-mac", paneltest.DeviceDetail{Platform: "macOS", Model: "MacBook Air", UserAgent: "Hiddify/2.5 macOS", UpdatedAt: now.Add(-26 * time.Hour)})
			pn.SetDevice(u.Username, "demo-android", paneltest.DeviceDetail{Platform: "Android", Model: "Pixel 8", UserAgent: "v2rayNG/1.9", UpdatedAt: now.Add(-3 * 24 * time.Hour)})
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
	sd.skip("устройства: подписка не дошла до фейковой панели")
}

// demoPNG рисует картинку w×h: мягкий диагональный переход двух цветов, как фото экрана или иконка.
func demoPNG(w, h int, from, to color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			k := float64(x+y) / float64(w+h)
			mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-k) + float64(b)*k) }
			img.Set(x, y, color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
