package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// adminProfile это профиль бота в Telegram для тестов админки: значения по полю и языку, вызовы set*.
type adminProfile struct {
	vals   map[string]string
	sets   []string
	photo  []byte
	setErr error
}

func newAdminProfile() *adminProfile {
	return &adminProfile{vals: map[string]string{"name|": "Sever", "name|ru": "Север", "short_description|": "VPN без рекламы",
		"description|": "Подписка, оплата и устройства в одном боте"}}
}

func (p *adminProfile) ProfileText(_ context.Context, f core.ProfileField, lang string) (string, error) {
	return p.vals[string(f)+"|"+lang], nil
}

func (p *adminProfile) SetProfileText(_ context.Context, f core.ProfileField, lang, v string) error {
	if p.setErr != nil {
		return p.setErr
	}
	p.sets = append(p.sets, string(f)+":"+lang)
	p.vals[string(f)+"|"+lang] = v
	return nil
}

func (p *adminProfile) SetProfilePhoto(_ context.Context, data []byte) error {
	p.photo = data
	return p.setErr
}

func (p *adminProfile) RemoveProfilePhoto(context.Context) error {
	p.photo = nil
	return p.setErr
}

// Профиль бота: текущие значения из Telegram на трёх языках с пределами, смена только изменённого, отказ Telegram
// кодом и понятным текстом, аватар base64 с проверкой на границе.
func TestAdminBotProfile(t *testing.T) {
	e := newAdminEnv(t)
	golden(t, "admin_bot_profile", e.get(e.owner, "/api/admin/bot-profile").Body.Bytes())

	body := `{"langs":[{"lang":"","name":"Sever","short_description":"VPN без рекламы","description":"Подписка и оплата"},` +
		`{"lang":"ru","name":"Север","short_description":"","description":""},{"lang":"en","name":"","short_description":"","description":""}]}`
	rec := e.post(e.owner, "/api/admin/bot-profile", body)
	if rec.Code != 200 {
		t.Fatalf("смена: %d %s", rec.Code, rec.Body)
	}
	var st AdminBotProfile
	decode(t, rec, &st)
	if st.Changed != 1 || st.Langs[0].Description != "Подписка и оплата" || strings.Join(e.profile.sets, ",") != "description:" {
		t.Fatalf("после смены: %+v, вызовы %v", st, e.profile.sets)
	}

	e.profile.setErr = core.TelegramRefused(429, "Too Many Requests: retry after 600", 600)
	rec = e.post(e.owner, "/api/admin/bot-profile", strings.Replace(body, `"Север"`, `"Север плюс"`, 1))
	var eb ErrorBody
	decode(t, rec, &eb)
	if rec.Code != 409 || eb.Code != core.ErrTelegramWait.Code || eb.Detail != "повторить можно через 10 мин (код 429)" {
		t.Fatalf("429: %d %+v", rec.Code, eb)
	}
	e.profile.setErr = nil

	for name, c := range map[string]struct {
		body string
		code int
	}{
		"длинное имя":   {`{"langs":[{"lang":"ru","name":"` + strings.Repeat("я", 65) + `"}]}`, 413},
		"чужой язык":    {`{"langs":[{"lang":"de","name":"Nord"}]}`, 400},
		"лишнее поле":   {`{"langs":[],"avatar":"x"}`, 400},
		"не JSON":       {`{"langs":`, 400},
		"огромное тело": {`{"langs":[{"lang":"ru","description":"` + strings.Repeat("a", 64<<10) + `"}]}`, 413},
		"много языков":  {`{"langs":[` + strings.Repeat(`{"lang":"ru"},`, 10) + `{"lang":"ru"}]}`, 400},
	} {
		if rec := e.post(e.owner, "/api/admin/bot-profile", c.body); rec.Code != c.code {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 640, 640)), nil); err != nil {
		t.Fatal(err)
	}
	photo := `{"data_base64":"` + base64.StdEncoding.EncodeToString(buf.Bytes()) + `"}`
	if rec := e.post(e.owner, "/api/admin/bot-profile/photo", photo); rec.Code != 200 || !bytes.Equal(e.profile.photo, buf.Bytes()) {
		t.Fatalf("аватар: %d %s", rec.Code, rec.Body)
	}
	for name, c := range map[string]struct {
		body string
		code int
	}{
		"не картинка":   {`{"data_base64":"` + base64.StdEncoding.EncodeToString([]byte("hello")) + `"}`, 400},
		"битый base64":  {`{"data_base64":"@@@"}`, 400},
		"огромное тело": {`{"data_base64":"` + strings.Repeat("A", 8<<20) + `"}`, 413},
	} {
		if rec := e.post(e.owner, "/api/admin/bot-profile/photo", c.body); rec.Code != c.code {
			t.Errorf("аватар, %s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := e.post(e.owner, "/api/admin/bot-profile/photo/remove", `{}`); rec.Code != 200 || e.profile.photo != nil {
		t.Fatalf("убрать аватар: %d %s", rec.Code, rec.Body)
	}
}
