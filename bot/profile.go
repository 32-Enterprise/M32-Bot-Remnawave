package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// ProfileAPI это методы Telegram для профиля бота. Реализует *tg.Client.
type ProfileAPI interface {
	GetMyName(ctx context.Context, lang string) (string, error)
	SetMyName(ctx context.Context, name, lang string) error
	GetMyDescription(ctx context.Context, lang string) (string, error)
	SetMyDescription(ctx context.Context, text, lang string) error
	GetMyShortDescription(ctx context.Context, lang string) (string, error)
	SetMyShortDescription(ctx context.Context, text, lang string) error
	SetMyProfilePhoto(ctx context.Context, jpeg []byte) error
	RemoveMyProfilePhoto(ctx context.Context) error
}

var _ ProfileAPI = (*tg.Client)(nil)

// errProfileField значит, что ядро спросило поле профиля, которого бот не знает: ошибка кода, не Telegram.
var errProfileField = errors.New("поле профиля бота не знаю")

// Profile это профиль бота для ядра (core.BotProfileAPI): поле профиля идёт своим методом Telegram, отказ
// Telegram становится ошибкой ядра с кодом и причиной.
type Profile struct{ API ProfileAPI }

func (p Profile) ProfileText(ctx context.Context, f core.ProfileField, lang string) (string, error) {
	var v string
	var err error
	switch f {
	case core.ProfileName:
		v, err = p.API.GetMyName(ctx, lang)
	case core.ProfileShort:
		v, err = p.API.GetMyShortDescription(ctx, lang)
	case core.ProfileAbout:
		v, err = p.API.GetMyDescription(ctx, lang)
	default:
		return "", errProfileField
	}
	return v, refused(err)
}

func (p Profile) SetProfileText(ctx context.Context, f core.ProfileField, lang, value string) error {
	switch f {
	case core.ProfileName:
		return refused(p.API.SetMyName(ctx, value, lang))
	case core.ProfileShort:
		return refused(p.API.SetMyShortDescription(ctx, value, lang))
	case core.ProfileAbout:
		return refused(p.API.SetMyDescription(ctx, value, lang))
	}
	return errProfileField
}

func (p Profile) SetProfilePhoto(ctx context.Context, jpeg []byte) error {
	return refused(p.API.SetMyProfilePhoto(ctx, jpeg))
}

func (p Profile) RemoveProfilePhoto(ctx context.Context) error {
	return refused(p.API.RemoveMyProfilePhoto(ctx))
}

// refused делает отказ Telegram ошибкой ядра, прочее оставляет как есть.
func refused(err error) error {
	var te *tg.Error
	if errors.As(err, &te) {
		return core.TelegramRefused(te.Code, te.Description, te.RetryAfter)
	}
	return err
}
