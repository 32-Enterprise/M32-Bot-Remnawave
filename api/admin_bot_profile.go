package api

import (
	"encoding/base64"
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// maxBotPhotoBody это предел тела запроса с аватаром бота: фото до core.ScreenPhotoMaxBytes в base64 и обёртка.
const maxBotPhotoBody = maxPhotoBody

// AdminBotProfileLang это тексты профиля бота на одном языке. Пустой lang: для всех, у кого нет своего.
type AdminBotProfileLang struct {
	Lang             string `json:"lang"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	Description      string `json:"description"`
}

// AdminBotProfileLimits это пределы Telegram в знаках UTF-16, как их считает строка в браузере.
type AdminBotProfileLimits struct {
	Name             int `json:"name"`
	ShortDescription int `json:"short_description"`
	Description      int `json:"description"`
}

// AdminBotProfile это профиль бота из Telegram: тексты на языках профиля, пределы, предел файла аватара.
// Changed после смены: сколько полей изменено.
type AdminBotProfile struct {
	Langs         []AdminBotProfileLang `json:"langs"`
	Limits        AdminBotProfileLimits `json:"limits"`
	PhotoMaxBytes int                   `json:"photo_max_bytes"`
	Changed       int                   `json:"changed"`
}

// AdminBotProfileSet это новые тексты профиля. Языки вне списка не трогаются.
type AdminBotProfileSet struct {
	Langs []AdminBotProfileLang `json:"langs"`
}

// AdminBotPhotoSet это новый аватар бота: JPEG или PNG в base64.
type AdminBotPhotoSet struct {
	Data string `json:"data_base64"`
}

func (a *adminAPI) botProfileGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	langs, err := a.d.Core.BotProfile(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	return botProfileOf(langs, 0), nil
}

func (a *adminAPI) botProfileSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminBotProfileSet
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	want := make([]core.BotProfileText, 0, len(in.Langs))
	for _, l := range in.Langs {
		want = append(want, core.BotProfileText{Lang: l.Lang, Name: l.Name, Short: l.ShortDescription, About: l.Description})
	}
	n, err := a.d.Core.SetBotProfile(r.Context(), ad.Actor, want)
	if err != nil {
		return nil, err
	}
	langs, err := a.d.Core.BotProfile(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	return botProfileOf(langs, n), nil
}

func (a *adminAPI) botPhotoSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminBotPhotoSet
	if err := DecodeMax(w, r, &in, maxBotPhotoBody); err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		return nil, core.ErrInvalid
	}
	return nil, a.d.Core.SetBotPhoto(r.Context(), ad.Actor, data)
}

func (a *adminAPI) botPhotoRemove(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in EmptyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	return nil, a.d.Core.RemoveBotPhoto(r.Context(), ad.Actor)
}

func botProfileOf(langs []core.BotProfileText, changed int) AdminBotProfile {
	out := AdminBotProfile{
		Langs: make([]AdminBotProfileLang, 0, len(langs)),
		Limits: AdminBotProfileLimits{Name: core.ProfileLimit(core.ProfileName), ShortDescription: core.ProfileLimit(core.ProfileShort),
			Description: core.ProfileLimit(core.ProfileAbout)},
		PhotoMaxBytes: core.ScreenPhotoMaxBytes,
		Changed:       changed,
	}
	for _, l := range langs {
		out.Langs = append(out.Langs, AdminBotProfileLang{Lang: l.Lang, Name: l.Name, ShortDescription: l.Short, Description: l.About})
	}
	return out
}
