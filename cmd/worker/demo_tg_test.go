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
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/tg"
)

// demoBotName это имя бота витрины: нейтральное, на снимках не видно имени продукта.
const demoBotName = "example_demo_bot"

// demoTelegram это фейковый Bot API витрины: всё как у recordingTelegram, а getMe отдаёт нейтральное имя, загрузка фото отвечает сообщением
// с фото, как настоящий Telegram, чтобы «Оформление» могло сохранить фото экрана, и профиль бота читается и меняется.
type demoTelegram struct {
	recordingTelegram
	profMu sync.Mutex
	prof   map[string]string // профиль бота: поле|язык
}

func (d *demoTelegram) handler(w http.ResponseWriter, req *http.Request) {
	if strings.HasSuffix(req.URL.Path, "/getMe") {
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"Север","username":"` + demoBotName + `"}}`))
		return
	}
	if strings.HasSuffix(req.URL.Path, "/sendPhoto") {
		_, _ = io.Copy(io.Discard, req.Body)
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":9,"chat":{"id":1},` +
			`"photo":[{"file_id":"demo-photo","file_unique_id":"demo-photo-u","width":1280,"height":640}]}}`))
		return
	}
	if d.profile(w, req) {
		return
	}
	d.recordingTelegram.handler(w, req)
}

func newDemoServer(d *demoTelegram) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(d.handler))
}

// buttons отдаёт данные кнопок с текстом text в сообщениях владельцу в порядке отправки.
func (d *demoTelegram) buttons(text string) []string {
	var out []string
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
				if b.Text == text && b.Data != "" {
					out = append(out, b.Data)
				}
			}
		}
	}
	return out
}

// loginButton ищет в сообщениях владельцу кнопку входа с кодом code и отдаёт её данные.
func (d *demoTelegram) loginButton(code string) string {
	if b := d.buttons(code); len(b) > 0 {
		return b[0]
	}
	return ""
}

// demoYes нажимает «Да» владельца на каждое новое подтверждение (кнопка cf:<номер>:y) один раз, пока витрина
// работает: обновление уходит боту, как от настоящего Telegram.
func demoYes(ctx context.Context, a *app, d *demoTelegram) {
	pressed := map[string]bool{}
	next := int64(100)
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		for _, data := range d.buttons("Да") {
			if pressed[data] || !strings.HasPrefix(data, "cf:") || !strings.HasSuffix(data, ":y") {
				continue
			}
			pressed[data] = true
			next++
			u := tg.Update{UpdateID: next, CallbackQuery: &tg.CallbackQuery{ID: "demo-yes", Data: data,
				From:    tg.User{ID: demoOwner, FirstName: "Владелец"},
				Message: &tg.Message{MessageID: 7, Chat: tg.Chat{ID: demoOwner, Type: "private"}}}}
			select {
			case a.tg.updates <- u:
			case <-ctx.Done():
				return
			}
		}
	}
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
// (active), без подписки (none), с пробным, который кончится завтра (ending), и с кончившейся подпиской (expired).
// По ним снимки видят главную во всех состояниях срока.
func demoInitData(sd *seeder) map[string]string {
	out := map[string]string{}
	who := map[string]demoPerson{"active": sd.people[0], "none": sd.people[len(sd.people)-1]}
	for _, p := range sd.people {
		switch p.name {
		case "denis":
			who["ending"] = p
		case "katya_m":
			who["expired"] = p
		}
	}
	for name, u := range who {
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

// demoBanner рисует баннер бота w×h: глубокий тон from с переходом в to и тонкая розетка линий справа, как гильош
// на карте подписки.
func demoBanner(w, h int, from, to color.RGBA) []byte {
	const rings, petals = 26, 9
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy, unit := 0.74*float64(w), 0.5*float64(h), 0.92*float64(h)
	for y := range h {
		for x := range w {
			dx, dy := float64(x)-cx, float64(y)-cy
			r, a := math.Hypot(dx, dy), math.Atan2(dy, dx)
			line := 0.0
			for i := range rings {
				k := float64(i+3) / rings
				wave := 1 + 0.16*k*math.Sin(petals*a+7*k)
				line = max(line, 1-math.Abs(r-unit*k*wave)/1.3)
			}
			line *= 0.34 * max(0, 1-r/(1.15*unit))
			t := float64(x+y) / float64(w+h)
			mix := func(a, b uint8) uint8 {
				c := float64(a)*(1-t) + float64(b)*t
				return uint8(c + (255-c)*line)
			}
			img.Set(x, y, color.RGBA{mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
