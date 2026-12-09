package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// fakeProfileAPI это методы профиля Telegram: записывает вызовы, err отвечает на все.
type fakeProfileAPI struct {
	calls []string
	err   error
}

func (f *fakeProfileAPI) rec(s string) error { f.calls = append(f.calls, s); return f.err }

func (f *fakeProfileAPI) GetMyName(_ context.Context, lang string) (string, error) {
	return "имя " + lang, f.rec("getMyName " + lang)
}
func (f *fakeProfileAPI) SetMyName(_ context.Context, v, lang string) error {
	return f.rec("setMyName " + lang + " " + v)
}
func (f *fakeProfileAPI) GetMyDescription(_ context.Context, lang string) (string, error) {
	return "описание " + lang, f.rec("getMyDescription " + lang)
}
func (f *fakeProfileAPI) SetMyDescription(_ context.Context, v, lang string) error {
	return f.rec("setMyDescription " + lang + " " + v)
}
func (f *fakeProfileAPI) GetMyShortDescription(_ context.Context, lang string) (string, error) {
	return "коротко " + lang, f.rec("getMyShortDescription " + lang)
}
func (f *fakeProfileAPI) SetMyShortDescription(_ context.Context, v, lang string) error {
	return f.rec("setMyShortDescription " + lang + " " + v)
}
func (f *fakeProfileAPI) SetMyProfilePhoto(_ context.Context, jpeg []byte) error {
	return f.rec("setMyProfilePhoto " + string(jpeg))
}
func (f *fakeProfileAPI) RemoveMyProfilePhoto(context.Context) error {
	return f.rec("removeMyProfilePhoto")
}

// Поле профиля ядра идёт своим методом Telegram, отказ Telegram становится ошибкой ядра с кодом и причиной,
// сбой сети уходит как есть.
func TestProfile(t *testing.T) {
	ctx := context.Background()
	api := &fakeProfileAPI{}
	p := Profile{API: api}
	for _, f := range []core.ProfileField{core.ProfileName, core.ProfileShort, core.ProfileAbout} {
		if _, err := p.ProfileText(ctx, f, "ru"); err != nil {
			t.Fatal(err)
		}
		if err := p.SetProfileText(ctx, f, "", "Север"); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.SetProfilePhoto(ctx, []byte("JPEG")); err != nil {
		t.Fatal(err)
	}
	if err := p.RemoveProfilePhoto(ctx); err != nil {
		t.Fatal(err)
	}
	want := "getMyName ru|setMyName  Север|getMyShortDescription ru|setMyShortDescription  Север|getMyDescription ru|" +
		"setMyDescription  Север|setMyProfilePhoto JPEG|removeMyProfilePhoto"
	if got := strings.Join(api.calls, "|"); got != want {
		t.Fatalf("вызовы\n%s\nждали\n%s", got, want)
	}
	if _, err := p.ProfileText(ctx, "avatar", ""); err == nil {
		t.Fatal("чужое поле прошло")
	}
	api.err = &tg.Error{Code: 429, Description: "Too Many Requests: retry after 120", RetryAfter: 120}
	if err := p.SetProfileText(ctx, core.ProfileName, "", "Север"); !errors.Is(err, core.ErrTelegramWait) {
		t.Fatalf("429: %v", err)
	}
	api.err = &tg.Error{Code: 400, Description: "Bad Request: PHOTO_INVALID"}
	if err := p.SetProfilePhoto(ctx, []byte("JPEG")); !errors.Is(err, core.ErrTelegramRefused) {
		t.Fatalf("400: %v", err)
	}
	api.err = errors.New("сеть")
	var ce *core.Error
	if _, err := p.ProfileText(ctx, core.ProfileName, ""); err == nil || errors.As(err, &ce) {
		t.Fatalf("сеть: %v", err)
	}
}
