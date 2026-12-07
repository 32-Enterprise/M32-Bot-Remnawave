package api

import (
	"context"
	"encoding/base64"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Пределы «Оформления»: тело с фото до 5 МБ в base64 с запасом, черновик превью, частота «Прислать мне».
const (
	maxPhotoBody  = 7 << 20
	maxDraftBody  = 128 << 10
	sendPreviewIn = 5 * time.Second
)

// Designer это бот для раздела «Оформление»: что настраивается, превью экрана и отправка его админу.
type Designer interface {
	DesignInfo() DesignInfo
	Preview(ctx context.Context, adminTg int64, screen string, draft map[string]string) (AdminDesignPreview, error)
	SendPreview(ctx context.Context, adminTg int64, screen string, draft map[string]string) error
}

// DesignInfo это то, что знает о себе бот: экраны превью, кнопки, пункты меню и текущее оформление кнопок
// (bot.buttons вместе со значками из устаревшей bot.button_emoji).
type DesignInfo struct {
	Previews []string
	Buttons  []AdminDesignButton
	Items    []AdminDesignItem
	Looks    string
	Limits   AdminDesignLimits
	Menu     string // сохранённая bot.menu
	Custom   string // сохранённая bot.custom
	Legacy   bool   // задана устаревшая bot.button_emoji: при сохранении кнопок её очищают
	// DefaultMenu это раскладка бота без bot.menu: с неё конструктор начинает, пока владелец меню не менял.
	DefaultMenu [][]string
}

// AdminDesign это раздел «Оформление» целиком.
type AdminDesign struct {
	Screens  []AdminDesignScreen  `json:"screens"`
	Previews []string             `json:"previews"`
	Buttons  []AdminDesignButton  `json:"buttons"`
	Items    []AdminDesignItem    `json:"items"`
	Limits   AdminDesignLimits    `json:"limits"`
	Features []AdminDesignFeature `json:"features"`
	Looks    string               `json:"looks"`
	Menu     string               `json:"menu"`
	Custom   string               `json:"custom"`
	Legacy   bool                 `json:"legacy"`
	// DefaultMenu это меню бота по умолчанию: оно на экране, пока bot.menu пустая.
	DefaultMenu [][]string `json:"default_menu"`
}

// AdminDesignScreen это экран и его фото. Нет фото: null.
type AdminDesignScreen struct {
	Key   string            `json:"key"`
	Photo *AdminScreenPhoto `json:"photo"`
}

// AdminScreenPhoto это заданное фото без файла.
type AdminScreenPhoto struct {
	Mime      string    `json:"mime"`
	Size      int       `json:"size"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AdminScreenPhotoFile это файл фото для превью.
type AdminScreenPhotoFile struct {
	Mime string `json:"mime"`
	Data string `json:"data_base64"`
}

// AdminDesignButton это кнопка бота: ключ, текст на языке по умолчанию и что с ней нельзя.
type AdminDesignButton struct {
	Key    string `json:"key"`
	Text   string `json:"text"`
	NoHide bool   `json:"no_hide"`
	NoIcon bool   `json:"no_icon"`
}

// AdminDesignItem это встроенный пункт главного меню.
type AdminDesignItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// AdminDesignLimits это пределы конструктора меню, те же, что проверяет бот при записи: рядов, кнопок в ряду,
// своих пунктов, знаков в тексте кнопки, заголовке и тексте страницы, байт в ссылке.
type AdminDesignLimits struct {
	MenuRows   int `json:"menu_rows"`
	MenuInRow  int `json:"menu_in_row"`
	Custom     int `json:"custom"`
	CustomText int `json:"custom_text"`
	PageTitle  int `json:"page_title"`
	PageBody   int `json:"page_body"`
	CustomURL  int `json:"custom_url"`
	PhotoBytes int `json:"photo_bytes"` // самое большое фото экрана, байт, из ядра
}

// AdminDesignFeature это выключатель раздела и его настройка.
type AdminDesignFeature struct {
	Name string `json:"name"`
	Key  string `json:"key"`
	On   bool   `json:"on"`
}

// AdminDesignPhotoSet это новое фото экрана.
type AdminDesignPhotoSet struct {
	Screen string `json:"screen"`
	Data   string `json:"data_base64"`
}

// AdminDesignScreenReq это запрос про один экран.
type AdminDesignScreenReq struct {
	Screen string `json:"screen"`
}

// AdminDesignPreviewReq это экран и несохранённые настройки оформления.
type AdminDesignPreviewReq struct {
	Screen string           `json:"screen"`
	Draft  AdminDesignDraft `json:"draft"`
}

// AdminDesignDraft это несохранённые правки: bot.buttons, bot.menu, bot.custom и выключатели разделов по имени.
// Пустое поле: как сохранено.
type AdminDesignDraft struct {
	Buttons  *string         `json:"buttons"`
	Menu     *string         `json:"menu"`
	Custom   *string         `json:"custom"`
	Features map[string]bool `json:"features"`
}

// settings переводит черновик в настройки по ключам. Неизвестный раздел это ошибка.
func (d AdminDesignDraft) settings() (map[string]string, error) {
	out := map[string]string{}
	for key, v := range map[string]*string{"bot.buttons": d.Buttons, "bot.menu": d.Menu, "bot.custom": d.Custom} {
		if v != nil {
			out[key] = *v
		}
	}
	for name, on := range d.Features {
		key := core.FeatureSetting(name)
		if key == "" {
			return nil, core.WithDetail(core.ErrInvalid, "нет такого раздела")
		}
		out[key] = strconv.FormatBool(on)
	}
	return out, nil
}

// AdminDesignPreview это экран, как его покажет бот. Blocks это блоки Rich-сообщения Telegram. Problems это
// что не так с черновиком: проверки те же, что при сохранении. Пусто: черновик можно сохранять.
type AdminDesignPreview struct {
	Blocks   []any                  `json:"blocks"`
	Rows     [][]AdminPreviewButton `json:"rows"`
	Photo    string                 `json:"photo"`
	Problems []AdminSettingProblem  `json:"problems"`
}

// AdminSettingProblem это что не так с настройкой черновика: ключ, код ошибки и пояснение владельцу.
type AdminSettingProblem struct {
	Key  string `json:"key"`
	Code string `json:"code"`
	Text string `json:"text"`
}

// AdminPreviewButton это кнопка превью.
type AdminPreviewButton struct {
	Text   string `json:"text"`
	Style  string `json:"style"`
	Icon   string `json:"icon"`
	Action string `json:"action"`
	URL    string `json:"url"`
}

// sendLimit помнит, когда админ последний раз присылал себе экран.
type sendLimit struct {
	mu   sync.Mutex
	last map[int64]time.Time
}

func (l *sendLimit) allow(tg int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.last == nil {
		l.last = map[int64]time.Time{}
	}
	if t, ok := l.last[tg]; ok && now.Sub(t) < sendPreviewIn {
		return false
	}
	for k, t := range l.last {
		if now.Sub(t) >= sendPreviewIn {
			delete(l.last, k) // память не растёт от админов, которые давно не присылали
		}
	}
	l.last[tg] = now
	return true
}

func (a *adminAPI) designer() (Designer, error) {
	if a.d.Design == nil {
		return nil, core.WithDetail(core.ErrInvalid, "бот не подключён")
	}
	return a.d.Design, nil
}

func (a *adminAPI) designGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	d, err := a.designer()
	if err != nil {
		return nil, err
	}
	photos, err := a.d.Core.ScreenPhotos(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	info := d.DesignInfo()
	out := AdminDesign{Previews: info.Previews, Buttons: info.Buttons, Items: info.Items, Limits: info.Limits, Looks: info.Looks,
		Menu: info.Menu, Custom: info.Custom, Legacy: info.Legacy, DefaultMenu: info.DefaultMenu}
	out.Limits.PhotoBytes = core.ScreenPhotoMaxBytes
	if out.DefaultMenu == nil {
		out.DefaultMenu = [][]string{}
	}
	for _, key := range core.ScreenKeys() {
		s := AdminDesignScreen{Key: key}
		if i := slices.IndexFunc(photos, func(p core.ScreenPhoto) bool { return p.Screen == key }); i >= 0 {
			p := photos[i]
			s.Photo = &AdminScreenPhoto{Mime: p.Mime, Size: p.Size, UpdatedAt: p.UpdatedAt}
		}
		out.Screens = append(out.Screens, s)
	}
	for _, name := range core.AllFeatures() {
		out.Features = append(out.Features, AdminDesignFeature{Name: name, Key: core.FeatureSetting(name), On: a.d.Core.Feature(name)})
	}
	return out, nil
}

func (a *adminAPI) designPhotoSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminDesignPhotoSet
	if err := DecodeMax(w, r, &in, maxPhotoBody); err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(in.Data)
	if err != nil {
		return nil, core.ErrInvalid
	}
	if err := a.d.Core.SetScreenPhoto(r.Context(), ad.Actor, in.Screen, data); err != nil {
		return nil, err
	}
	return a.designGet(w, r, ad)
}

func (a *adminAPI) designPhotoReset(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminDesignScreenReq
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.d.Core.ResetScreenPhoto(r.Context(), ad.Actor, in.Screen); err != nil {
		return nil, err
	}
	return a.designGet(w, r, ad)
}

func (a *adminAPI) designPhotoFile(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	p, err := a.d.Core.ScreenPhotoFile(r.Context(), ad.Actor, r.PathValue("screen"))
	if err != nil {
		return nil, err
	}
	return AdminScreenPhotoFile{Mime: p.Mime, Data: base64.StdEncoding.EncodeToString(p.Data)}, nil
}

func (a *adminAPI) previewReq(w http.ResponseWriter, r *http.Request) (Designer, string, map[string]string, error) {
	var in AdminDesignPreviewReq
	if err := DecodeMax(w, r, &in, maxDraftBody); err != nil {
		return nil, "", nil, err
	}
	draft, err := in.Draft.settings()
	if err != nil {
		return nil, "", nil, err
	}
	d, err := a.designer()
	return d, in.Screen, draft, err
}

func (a *adminAPI) designPreview(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	d, screen, draft, err := a.previewReq(w, r)
	if err != nil {
		return nil, err
	}
	p, err := d.Preview(r.Context(), ad.Admin.TgID, screen, draft)
	if err != nil {
		return nil, err
	}
	p.Problems = []AdminSettingProblem{}
	problems, err := a.d.Core.CheckSettings(r.Context(), ad.Actor, draft)
	if err != nil {
		return nil, err
	}
	for _, x := range problems {
		p.Problems = append(p.Problems, AdminSettingProblem{Key: x.Key, Code: x.Code, Text: x.Text})
	}
	return p, nil
}

func (a *adminAPI) designSend(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	d, screen, draft, err := a.previewReq(w, r)
	if err != nil {
		return nil, err
	}
	now := time.Now
	if a.d.Now != nil {
		now = a.d.Now
	}
	if !a.sends.allow(ad.Admin.TgID, now()) {
		return nil, core.ErrTooManyTries
	}
	if err := d.SendPreview(r.Context(), ad.Admin.TgID, screen, draft); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
