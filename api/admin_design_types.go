package api

import (
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Типы ответов и запросов раздела «Оформление». Обработчики в admin_design.go.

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

// AdminPreviewButton это кнопка превью.
type AdminPreviewButton struct {
	Text   string `json:"text"`
	Style  string `json:"style"`
	Icon   string `json:"icon"`
	Action string `json:"action"`
	URL    string `json:"url"`
}
