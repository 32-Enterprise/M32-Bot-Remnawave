package core

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
)

// ProfileField это текст профиля бота в Telegram.
type ProfileField string

const (
	ProfileName  ProfileField = "name"              // имя бота, setMyName
	ProfileShort ProfileField = "short_description" // в профиле и превью ссылки, setMyShortDescription
	ProfileAbout ProfileField = "description"       // в пустом чате «Что умеет этот бот», setMyDescription
)

// profileLimits это пределы Telegram в знаках (core.telegram.org/bots/api#setmyname и соседние методы).
var profileLimits = map[ProfileField]int{ProfileName: 64, ProfileShort: 120, ProfileAbout: 512}

// ProfileLimit отдаёт предел поля профиля в знаках UTF-16, как их считают Telegram и браузер.
func ProfileLimit(f ProfileField) int { return profileLimits[f] }

// profileLangs это языки профиля: пустой (для всех, у кого нет своего), русский, английский.
var profileLangs = []string{"", "ru", "en"}

// ProfileLangs отдаёт языки профиля бота, язык для всех первым.
func ProfileLangs() []string { return slices.Clone(profileLangs) }

// profileOrder это порядок смены полей: описания раньше имени, у setMyName жёсткий предел частоты, и его отказ
// не должен задерживать описания.
var profileOrder = []ProfileField{ProfileAbout, ProfileShort, ProfileName}

// BotProfileText это тексты профиля бота на одном языке.
type BotProfileText struct {
	Lang  string
	Name  string
	Short string
	About string
}

func (p BotProfileText) get(f ProfileField) string {
	switch f {
	case ProfileName:
		return p.Name
	case ProfileShort:
		return p.Short
	}
	return p.About
}

func (p *BotProfileText) set(f ProfileField, v string) {
	switch f {
	case ProfileName:
		p.Name = v
	case ProfileShort:
		p.Short = v
	default:
		p.About = v
	}
}

// BotProfileAPI это профиль бота в Telegram. Реализует bot.Profile. Отказ Telegram приходит ошибкой
// TelegramRefused, прочая ошибка значит, что Telegram не ответил.
type BotProfileAPI interface {
	ProfileText(ctx context.Context, f ProfileField, lang string) (string, error)
	SetProfileText(ctx context.Context, f ProfileField, lang, value string) error
	SetProfilePhoto(ctx context.Context, jpeg []byte) error
	RemoveProfilePhoto(ctx context.Context) error
}

// BotProfile читает профиль бота из Telegram на каждом языке профиля. Только владелец.
func (c *Core) BotProfile(ctx context.Context, actor Actor) ([]BotProfileText, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "bot.profile_view"); err != nil {
		return nil, err
	}
	return c.readProfile(ctx)
}

func (c *Core) readProfile(ctx context.Context) ([]BotProfileText, error) {
	if c.profile == nil {
		return nil, WithDetail(ErrInvalid, "бот не подключён к Telegram")
	}
	out := make([]BotProfileText, 0, len(profileLangs))
	for _, lang := range profileLangs {
		p := BotProfileText{Lang: lang}
		for _, f := range profileOrder {
			v, err := c.profile.ProfileText(ctx, f, lang)
			if err != nil {
				return nil, c.telegramErr("профиль бота не прочитан", err)
			}
			p.set(f, v)
		}
		out = append(out, p)
	}
	return out, nil
}

// SetBotProfile меняет профиль бота в Telegram. Только владелец. want это тексты на языках профиля, каждый язык
// не больше раза; языки вне want не трогаются. Текущие значения читаются из Telegram, и set* зовутся только для
// изменённых полей. Новое имя по умолчанию сразу становится запасным названием сервиса (SetBotTitle). Отказ Telegram
// останавливает смену: что успело встать, пишется в журнал. Отдаёт, сколько полей изменено.
func (c *Core) SetBotProfile(ctx context.Context, actor Actor, want []BotProfileText) (int, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "bot.profile_set"); err != nil {
		return 0, err
	}
	want, err := checkProfile(want)
	if err != nil {
		return 0, err
	}
	have, err := c.readProfile(ctx)
	if err != nil {
		return 0, err
	}
	var done []string
	for _, f := range profileOrder {
		for _, w := range want {
			i := slices.IndexFunc(have, func(h BotProfileText) bool { return h.Lang == w.Lang })
			if have[i].get(f) == w.get(f) {
				continue
			}
			if err = c.profile.SetProfileText(ctx, f, w.Lang, w.get(f)); err != nil {
				err = c.telegramErr("профиль бота не изменён", err)
				break
			}
			if f == ProfileName && w.Lang == "" && w.Name != "" {
				c.SetBotTitle(w.Name) // getMe отдаст это имя: название сервиса не ждёт перезапуска
			}
			done = append(done, profileLabel(f, w.Lang))
		}
		if err != nil {
			break
		}
	}
	if len(done) > 0 {
		if aerr := c.ownerAction(ctx, actor, "bot.profile_set", func(_ Tx, _ time.Time, res *ownerResult) error {
			res.Target, res.Details = "bot.profile", map[string]string{"fields": strings.Join(done, ",")}
			return nil
		}); aerr != nil && err == nil {
			err = aerr
		}
	}
	return len(done), err
}

// checkProfile проверяет тексты на пределы Telegram и чистит пробелы по краям: Telegram их не хранит.
func checkProfile(want []BotProfileText) ([]BotProfileText, error) {
	out := make([]BotProfileText, 0, len(want))
	seen := map[string]bool{}
	for _, w := range want {
		if !slices.Contains(profileLangs, w.Lang) || seen[w.Lang] {
			return nil, WithDetail(ErrInvalid, "язык профиля: по умолчанию, ru или en, каждый по разу")
		}
		seen[w.Lang] = true
		for _, f := range profileOrder {
			v := strings.TrimSpace(strings.ReplaceAll(w.get(f), "\r\n", "\n"))
			if utf16Len(v) > profileLimits[f] {
				return nil, WithDetail(ErrTooLong, profileTitle(f, w.Lang)+": до "+itoa(int64(profileLimits[f]))+" знаков")
			}
			if strings.ContainsFunc(v, func(r rune) bool { return badProfileRune(f, r) }) {
				return nil, WithDetail(ErrInvalid, profileTitle(f, w.Lang)+": без служебных знаков, имя в одну строку")
			}
			w.set(f, v)
		}
		out = append(out, w)
	}
	return out, nil
}

// badProfileRune это знак, которого не должно быть в поле: служебный, кроме перевода строки в описаниях; в имени
// ещё и разделители строк и абзацев.
func badProfileRune(f ProfileField, r rune) bool {
	if f == ProfileName {
		return unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp)
	}
	return unicode.IsControl(r) && r != '\n'
}

// utf16Len считает знаки, как Telegram и строка в браузере: знак вне BMP (смайлик) идёт за два.
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// profileLabel это поле и язык для журнала и ошибки: name, name:ru.
func profileLabel(f ProfileField, lang string) string {
	if lang == "" {
		return string(f)
	}
	return string(f) + ":" + lang
}

// profileTitle это поле и язык для ошибки владельцу: «имя, ru», «описание, по умолчанию».
func profileTitle(f ProfileField, lang string) string {
	if lang == "" {
		lang = "по умолчанию"
	}
	return map[ProfileField]string{ProfileName: "имя", ProfileShort: "короткое описание", ProfileAbout: "описание"}[f] + ", " + lang
}
