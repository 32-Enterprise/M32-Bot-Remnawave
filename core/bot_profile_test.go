package core_test

import (
	"bytes"
	"context"
	"errors"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// fakeProfile это профиль бота в Telegram: значения по полю и языку, вызовы set* и аватар.
type fakeProfile struct {
	vals    map[string]string // поле|язык
	sets    []string          // поле:язык в порядке вызовов
	photo   []byte
	removed int
	gets    int
	setErr  map[core.ProfileField]error
	getErr  error
	photoEr error
}

func newFakeProfile() *fakeProfile {
	return &fakeProfile{vals: map[string]string{
		"name|": "Sever", "name|ru": "Север", "name|en": "Sever",
		"short_description|": "VPN", "description|": "Быстрый доступ",
	}}
}

func (f *fakeProfile) ProfileText(_ context.Context, field core.ProfileField, lang string) (string, error) {
	f.gets++
	return f.vals[string(field)+"|"+lang], f.getErr
}

func (f *fakeProfile) SetProfileText(_ context.Context, field core.ProfileField, lang, value string) error {
	if err := f.setErr[field]; err != nil {
		return err
	}
	f.sets = append(f.sets, string(field)+":"+lang)
	f.vals[string(field)+"|"+lang] = value
	return nil
}

func (f *fakeProfile) SetProfilePhoto(_ context.Context, data []byte) error {
	if f.photoEr != nil {
		return f.photoEr
	}
	f.photo = data
	return nil
}

func (f *fakeProfile) RemoveProfilePhoto(context.Context) error {
	f.removed++
	return f.photoEr
}

func profileEnv(t *testing.T) (*env, *fakeProfile) {
	t.Helper()
	e := newEnv(t)
	p := newFakeProfile()
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Profile: p})
	return e, p
}

func lastAudit(e *env) core.AuditEntry {
	log := e.st.Audit()
	if len(log) == 0 {
		return core.AuditEntry{}
	}
	return log[len(log)-1]
}

// Профиль читается из Telegram на трёх языках: по умолчанию, русском и английском.
func TestBotProfileRead(t *testing.T) {
	e, p := profileEnv(t)
	got, err := e.c.BotProfile(context.Background(), core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	want := []core.BotProfileText{
		{Lang: "", Name: "Sever", Short: "VPN", About: "Быстрый доступ"},
		{Lang: "ru", Name: "Север"},
		{Lang: "en", Name: "Sever"},
	}
	if len(got) != len(want) {
		t.Fatalf("языков %d: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("язык %q: %+v, ждали %+v", want[i].Lang, got[i], want[i])
		}
	}
	p.getErr = errors.New("сеть")
	if _, err := e.c.BotProfile(context.Background(), core.AsActor(owner)); !errors.Is(err, core.ErrTelegramDown) {
		t.Fatalf("сбой сети: %v", err)
	}
}

// Ставится только изменённое: описания раньше имени (у setMyName жёсткий предел частоты), без изменений Telegram
// не трогается и журнал не пишется.
func TestSetBotProfileOnlyChanged(t *testing.T) {
	ctx := context.Background()
	e, p := profileEnv(t)
	want := []core.BotProfileText{
		{Lang: "", Name: "Sever", Short: "VPN", About: "Быстрый доступ\nбез рекламы"},
		{Lang: "ru", Name: "Север плюс"},
		{Lang: "en", Name: "Sever"},
	}
	n, err := e.c.SetBotProfile(ctx, core.AsActor(owner), want)
	if err != nil || n != 2 {
		t.Fatalf("изменено %d, %v", n, err)
	}
	if got := strings.Join(p.sets, ","); got != "description:,name:ru" {
		t.Fatalf("вызовы %s", got)
	}
	if a := lastAudit(e); a.Action != "bot.profile_set" || a.Details["fields"] != "description,name:ru" {
		t.Fatalf("журнал: %+v", a)
	}
	audits := len(e.st.Audit())
	p.sets = nil
	if n, err := e.c.SetBotProfile(ctx, core.AsActor(owner), want); err != nil || n != 0 || len(p.sets) != 0 {
		t.Fatalf("без изменений: %d %v %v", n, err, p.sets)
	}
	if len(e.st.Audit()) != audits {
		t.Fatal("без изменений журнал записан")
	}
	// Пробелы по краям Telegram не хранит: правкой они не считаются.
	want[1].Name = "  Север плюс "
	if n, err := e.c.SetBotProfile(ctx, core.AsActor(owner), want[1:2]); err != nil || n != 0 {
		t.Fatalf("пробелы по краям: %d %v", n, err)
	}
}

// Пределы Telegram: имя до 64 знаков в одну строку, короткое описание до 120, описание до 512. Знаки считаются
// как в Telegram и в браузере (UTF-16): смайлик идёт за два. Языки только свои и по разу.
func TestSetBotProfileChecks(t *testing.T) {
	ctx := context.Background()
	e, p := profileEnv(t)
	smile := "\U0001F600"
	cases := []struct {
		name string
		in   core.BotProfileText
		want error
	}{
		{"имя 64", core.BotProfileText{Lang: "ru", Name: strings.Repeat("я", 64)}, nil},
		{"имя 65", core.BotProfileText{Lang: "ru", Name: strings.Repeat("я", 65)}, core.ErrTooLong},
		{"имя из 32 смайликов", core.BotProfileText{Lang: "ru", Name: strings.Repeat(smile, 32)}, nil},
		{"имя из 33 смайликов", core.BotProfileText{Lang: "ru", Name: strings.Repeat(smile, 33)}, core.ErrTooLong},
		{"имя в две строки", core.BotProfileText{Lang: "ru", Name: "Север\nплюс"}, core.ErrInvalid},
		{"имя с разделителем строк", core.BotProfileText{Lang: "ru", Name: "Север\u2028плюс"}, core.ErrInvalid},
		{"короткое 121", core.BotProfileText{Lang: "en", Short: strings.Repeat("a", 121)}, core.ErrTooLong},
		{"описание 512 в строках", core.BotProfileText{Lang: "en", About: strings.Repeat("ab\n", 170) + "ab"}, nil},
		{"описание 513", core.BotProfileText{Lang: "en", About: strings.Repeat("a", 513)}, core.ErrTooLong},
		{"знак управления", core.BotProfileText{Lang: "en", About: "a\x07b"}, core.ErrInvalid},
		{"чужой язык", core.BotProfileText{Lang: "de", Name: "Nord"}, core.ErrInvalid},
	}
	for _, c := range cases {
		p.sets = nil
		_, err := e.c.SetBotProfile(ctx, core.AsActor(owner), []core.BotProfileText{c.in})
		if !errors.Is(err, c.want) || err == nil && c.want != nil {
			t.Errorf("%s: %v, ждали %v", c.name, err, c.want)
		}
		if c.want != nil && len(p.sets) != 0 {
			t.Errorf("%s: отказ, а Telegram вызван: %v", c.name, p.sets)
		}
	}
	var d interface{ Detail() string }
	_, err := e.c.SetBotProfile(ctx, core.AsActor(owner), []core.BotProfileText{{Lang: "", Short: strings.Repeat("a", 121)}})
	if !errors.As(err, &d) || d.Detail() != "короткое описание, по умолчанию: до 120 знаков" {
		t.Fatalf("пояснение: %v", err)
	}
	twice := []core.BotProfileText{{Lang: "ru", Name: "А"}, {Lang: "ru", Name: "Б"}}
	if _, err := e.c.SetBotProfile(ctx, core.AsActor(owner), twice); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("язык дважды: %v", err)
	}
}

// Отказ Telegram доходит до владельца кодом и понятным текстом: 429 с временем ожидания, 400 с причиной. То, что
// успело встать до отказа, пишется в журнал.
func TestSetBotProfileRefused(t *testing.T) {
	ctx := context.Background()
	e, p := profileEnv(t)
	p.setErr = map[core.ProfileField]error{core.ProfileName: core.TelegramRefused(429, "Too Many Requests: retry after 4000", 4000)}
	want := []core.BotProfileText{{Lang: "", Name: "Север", Short: "Свой VPN", About: "Быстрый доступ"}}
	_, err := e.c.SetBotProfile(ctx, core.AsActor(owner), want)
	var d interface{ Detail() string }
	if !errors.Is(err, core.ErrTelegramWait) || !errors.As(err, &d) || d.Detail() != "повторить можно через 1 ч 7 мин (код 429)" {
		t.Fatalf("429: %v", err)
	}
	if a := lastAudit(e); a.Action != "bot.profile_set" || a.Details["fields"] != "short_description" {
		t.Fatalf("журнал до отказа: %+v", a)
	}
	p.setErr = map[core.ProfileField]error{core.ProfileName: core.TelegramRefused(400, "Bad Request: name is invalid", 0)}
	_, err = e.c.SetBotProfile(ctx, core.AsActor(owner), want)
	if !errors.Is(err, core.ErrTelegramRefused) || !errors.As(err, &d) || d.Detail() != "Bad Request: name is invalid (код 400)" {
		t.Fatalf("400: %v", err)
	}
	p.setErr = map[core.ProfileField]error{core.ProfileName: errors.New("dial tcp: timeout")}
	if _, err = e.c.SetBotProfile(ctx, core.AsActor(owner), want); !errors.Is(err, core.ErrTelegramDown) {
		t.Fatalf("сеть: %v", err)
	}
}

// Время ожидания из retry_after словами.
func TestTelegramWaitText(t *testing.T) {
	var d interface{ Detail() string }
	for sec, want := range map[int]string{
		0: "через минуту", 1: "через минуту", 59: "через минуту", 60: "через минуту", 61: "через 2 мин",
		3600: "через 1 ч", 3601: "через 1 ч 1 мин", 86400: "через 24 ч",
	} {
		err := core.TelegramRefused(429, "", sec)
		if !errors.As(err, &d) || d.Detail() != "повторить можно "+want+" (код 429)" {
			t.Errorf("%d с: %v", sec, err)
		}
	}
}

// Профиль меняет только владелец: помощник со всеми правами получает отказ, Telegram не вызывается.
func TestBotProfileOwnerOnly(t *testing.T) {
	ctx := context.Background()
	e, p := profileEnv(t)
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		return tx.SaveAdmin(core.Admin{TgID: 50, PassHash: "x", Perms: core.HelperPerms, CreatedAt: e.clock.Now()})
	}); err != nil {
		t.Fatal(err)
	}
	helper := core.AsActor(50)
	_, err1 := e.c.BotProfile(ctx, helper)
	_, err2 := e.c.SetBotProfile(ctx, helper, []core.BotProfileText{{Lang: "ru", Name: "Чужое"}})
	err3 := e.c.SetBotPhoto(ctx, helper, jpegOf(t, 640, 640))
	err4 := e.c.RemoveBotPhoto(ctx, helper)
	for i, err := range []error{err1, err2, err3, err4} {
		if !errors.Is(err, core.ErrOwnerOnly) {
			t.Errorf("вызов %d: %v", i+1, err)
		}
	}
	if p.gets != 0 || len(p.sets) != 0 || p.photo != nil || p.removed != 0 {
		t.Fatalf("Telegram вызван: %+v", p)
	}
}

// Аватар: JPEG уходит как есть, PNG пересобирается в JPEG (Telegram берёт только его), прочее и тяжёлое
// отклоняются до Telegram. Смена и удаление пишутся в журнал.
func TestBotPhoto(t *testing.T) {
	ctx := context.Background()
	e, p := profileEnv(t)
	jpg := jpegOf(t, 640, 640)
	if err := e.c.SetBotPhoto(ctx, core.AsActor(owner), jpg); err != nil || !bytes.Equal(p.photo, jpg) {
		t.Fatalf("JPEG: %v", err)
	}
	if a := lastAudit(e); a.Action != "bot.photo_set" {
		t.Fatalf("журнал: %+v", a)
	}
	if err := e.c.SetBotPhoto(ctx, core.AsActor(owner), pngOf(t, 512, 512, false)); err != nil {
		t.Fatal(err)
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(p.photo)); err != nil || cfg.Width != 512 {
		t.Fatalf("PNG не стал JPEG: %v %+v", err, cfg)
	}
	p.photo = nil
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"GIF":     {[]byte("GIF89a...."), core.ErrInvalid},
		"пусто":   {nil, core.ErrInvalid},
		"обрезан": {jpg[:len(jpg)/2], core.ErrInvalid},
		"тяжёлый": {append([]byte("\xff\xd8\xff"), make([]byte, core.ScreenPhotoMaxBytes)...), core.ErrTooLong},
	} {
		if err := e.c.SetBotPhoto(ctx, core.AsActor(owner), c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if p.photo != nil {
		t.Fatal("плохой файл ушёл в Telegram")
	}
	p.photoEr = core.TelegramRefused(400, "Bad Request: PHOTO_INVALID_DIMENSIONS", 0)
	if err := e.c.SetBotPhoto(ctx, core.AsActor(owner), jpg); !errors.Is(err, core.ErrTelegramRefused) {
		t.Fatalf("отказ: %v", err)
	}
	p.photoEr = nil
	if err := e.c.RemoveBotPhoto(ctx, core.AsActor(owner)); err != nil || p.removed != 1 {
		t.Fatalf("удаление: %v", err)
	}
	if a := lastAudit(e); a.Action != "bot.photo_remove" {
		t.Fatalf("журнал: %+v", a)
	}
}

// Без подключённого бота профиль не читается и не меняется, а ошибка понятна.
func TestBotProfileNoBot(t *testing.T) {
	e := newEnv(t)
	if _, err := e.c.BotProfile(context.Background(), core.AsActor(owner)); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("без бота: %v", err)
	}
}
