package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminText это текст бота для редактора: умолчание рядом с правкой и список подстановок.
type AdminText struct {
	Key       string   `json:"key"`
	Params    []string `json:"params"`
	DefaultRu string   `json:"default_ru"`
	DefaultEn string   `json:"default_en"`
	Ru        string   `json:"ru"`
	En        string   `json:"en"`
	ChangedRu bool     `json:"changed_ru"`
	ChangedEn bool     `json:"changed_en"`
}

// AdminTextList это тексты, подходящие под поиск.
type AdminTextList struct {
	Items []AdminText `json:"items"`
}

// AdminSetting это настройка для экрана. У секрета в value только маска.
type AdminSetting struct {
	Key     string `json:"key"`
	Kind    string `json:"kind"`
	Group   string `json:"group"`
	Desc    string `json:"desc"`
	Default string `json:"default"`
	Value   string `json:"value"`
	Changed bool   `json:"changed"`
	Secret  bool   `json:"secret"`
	Confirm bool   `json:"confirm"` // меняется только через «Да» владельца в Telegram
	Restart bool   `json:"restart"` // новое значение действует после перезапуска службы
	Screen  string `json:"screen"`  // экран админки, где настройку правят; пусто: общие «Настройки»
	// Choices это варианты настройки-выбора: админка показывает список вместо поля.
	Choices []AdminChoice `json:"choices,omitempty"`
	// When это условие «ключ=значение»: настройка действует только при таком значении выбора, иначе не показывается.
	When string `json:"when,omitempty"`
	// Forced это значение, которое действует вместо value, пока его держит другая настройка: app.miniapp в режиме
	// Mini App всегда "true". Админка показывает его и не даёт менять настройку. Пусто: действует value.
	Forced string `json:"forced,omitempty"`
}

// AdminChoice это вариант настройки-выбора: значение и подпись.
type AdminChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// AdminSettingList это настройки, подходящие под поиск.
type AdminSettingList struct {
	Items []AdminSetting `json:"items"`
}

// AdminSettingResult это итог правки: pending значит, что ждём «Да» владельца, до него действует старое значение.
// Номер и срок заявки даёт ядро: после expires_at «Да» уже не примут. Если ничего не ждёт, срока нет.
type AdminSettingResult struct {
	Pending   bool       `json:"pending"`
	ConfirmID int64      `json:"confirm_id"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// pendingResult это ответ на действие, которое всегда ждёт «Да»: номер и срок заявки из ядра.
func pendingResult(p core.Pending, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return AdminSettingResult{Pending: true, ConfirmID: p.ID, ExpiresAt: optTime(p.ExpiresAt)}, nil
}

// AdminGateway это касса: состояние и её настройки (ключи маской).
type AdminGateway struct {
	Name       string         `json:"name"`
	Title      string         `json:"title"`
	Enabled    bool           `json:"enabled"`
	Configured bool           `json:"configured"`
	Sort       int64          `json:"sort"`
	LastPaidAt *time.Time     `json:"last_paid_at"`
	Pending    int            `json:"pending"`
	Settings   []AdminSetting `json:"settings"`
}

// AdminGatewayList это все кассы.
type AdminGatewayList struct {
	Items []AdminGateway `json:"items"`
}

func (a *adminAPI) textsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.TextList(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	out := AdminTextList{Items: []AdminText{}}
	for _, t := range list {
		if q != "" && !strings.Contains(strings.ToLower(t.Key), q) && !strings.Contains(strings.ToLower(t.Value["ru"]), q) {
			continue
		}
		out.Items = append(out.Items, AdminText{Key: t.Key, Params: t.Params, DefaultRu: t.Default["ru"], DefaultEn: t.Default["en"],
			Ru: t.Value["ru"], En: t.Value["en"], ChangedRu: t.Changed["ru"], ChangedEn: t.Changed["en"]})
	}
	return out, nil
}

func (a *adminAPI) textSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Key   string `json:"key"`
		Lang  string `json:"lang"`
		Value string `json:"value"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	res, err := a.d.Core.ChangeText(r.Context(), ad.Actor, in.Key, in.Lang, in.Value)
	return AdminSettingResult{Pending: res.Pending, ConfirmID: res.ConfirmID, ExpiresAt: optTime(res.ExpiresAt)}, err
}

func (a *adminAPI) textReset(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Key  string `json:"key"`
		Lang string `json:"lang"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	return nil, a.d.Core.ResetText(r.Context(), ad.Actor, in.Key, in.Lang)
}

func settingDTO(s core.SettingInfo) AdminSetting {
	out := AdminSetting{Key: s.Key, Kind: s.Kind, Group: s.Group, Desc: s.Desc, Default: s.Default, Value: s.Value,
		Changed: s.Changed, Secret: s.Secret, Confirm: s.Confirm, Restart: s.Restart, Screen: s.Screen, When: s.When, Forced: s.Forced}
	for _, c := range s.Choices {
		out.Choices = append(out.Choices, AdminChoice{Value: c.Value, Label: c.Label})
	}
	return out
}

func (a *adminAPI) settingsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.SettingList(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	group := r.URL.Query().Get("group")
	out := AdminSettingList{Items: []AdminSetting{}}
	for _, s := range list {
		if (group != "" && s.Group != group) ||
			(q != "" && !strings.Contains(strings.ToLower(s.Key), q) && !strings.Contains(strings.ToLower(s.Desc), q)) {
			continue
		}
		out.Items = append(out.Items, settingDTO(s))
	}
	return out, nil
}

func settingResult(res core.SettingResult, err error) (any, error) {
	return AdminSettingResult{Pending: res.Pending, ConfirmID: res.ConfirmID, ExpiresAt: optTime(res.ExpiresAt)}, err
}

func (a *adminAPI) settingSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	return settingResult(a.d.Core.SetSetting(r.Context(), ad.Actor, in.Key, in.Value))
}

// AdminSettingValue это настройка и новое значение.
type AdminSettingValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// AdminSettingsSetMany это несколько настроек одной правкой: применяются все или ни одной. Значение, равное
// умолчанию, сбрасывает настройку: «Меню по умолчанию» шлёт пустые bot.menu и bot.custom.
type AdminSettingsSetMany struct {
	Items []AdminSettingValue `json:"items"`
}

func (a *adminAPI) settingsSetMany(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminSettingsSetMany
	// Свои пункты меню со страницами длиннее обычного тела: предел как у черновика «Оформления».
	if err := DecodeMax(w, r, &in, maxDraftBody); err != nil {
		return nil, err
	}
	values := make(map[string]string, len(in.Items))
	for _, it := range in.Items {
		if _, dup := values[it.Key]; dup {
			return nil, core.WithDetail(core.ErrInvalid, "настройка повторяется")
		}
		values[it.Key] = it.Value
	}
	return settingResult(a.d.Core.SetSettings(r.Context(), ad.Actor, values))
}

func (a *adminAPI) settingReset(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Key string `json:"key"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	return settingResult(a.d.Core.ResetSetting(r.Context(), ad.Actor, in.Key))
}

func (a *adminAPI) gatewaysList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	states, err := a.d.Core.GatewayStates(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	all, err := a.d.Core.SettingList(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminGatewayList{Items: make([]AdminGateway, 0, len(states))}
	for _, g := range states {
		item := AdminGateway{Name: g.Name, Title: g.Title, Enabled: g.Enabled, Configured: g.Configured, Sort: g.Sort,
			LastPaidAt: optTime(g.LastPaidAt), Pending: g.Pending, Settings: []AdminSetting{}}
		for _, s := range all {
			if strings.HasPrefix(s.Key, g.Name+".") {
				item.Settings = append(item.Settings, settingDTO(s))
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

// AdminMaintenance это техработы: идут ли и какой текст видят абоненты.
type AdminMaintenance struct {
	On   bool   `json:"on"`
	Text string `json:"text"`
	// Pending: новый текст ждёт «Да» владельца в Telegram (ConfirmID), абоненты пока видят прежний. Только в ответе.
	Pending   bool       `json:"pending,omitempty"`
	ConfirmID int64      `json:"confirm_id,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (a *adminAPI) maintenanceGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	m, err := a.d.Core.MaintenanceState(r.Context(), ad.Actor)
	return AdminMaintenance{On: m.On, Text: m.Text}, err
}

func (a *adminAPI) maintenanceSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminMaintenance
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	res, err := a.d.Core.SetMaintenance(r.Context(), ad.Actor, in.On, in.Text)
	if err != nil {
		return nil, err
	}
	m, err := a.d.Core.MaintenanceState(r.Context(), ad.Actor)
	return AdminMaintenance{On: m.On, Text: m.Text, Pending: res.Pending, ConfirmID: res.ConfirmID, ExpiresAt: optTime(res.ExpiresAt)}, err
}

// AdminSettingProblem это что не так с настройкой черновика: ключ, код ошибки и пояснение владельцу.
type AdminSettingProblem struct {
	Key  string `json:"key"`
	Code string `json:"code"`
	Text string `json:"text"`
}
