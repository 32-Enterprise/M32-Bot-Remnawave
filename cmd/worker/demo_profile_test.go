//go:build demo

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// demoProfile это профиль бота в фейковом Telegram витрины: имя и описания по языку, как их хранит Telegram.
// Пустой язык: для всех. Аватар принимается и снимается без хранения.
var demoProfileStart = map[string]string{
	"name|":              "Север",
	"short_description|": "Свой VPN: подписка, оплата и устройства в одном боте",
	"description|":       "Подключение за минуту. Оплата картой или звёздами, ключ приходит сразу.",
	"name|en":            "Sever",
}

// profileMethods это методы профиля и поле ответа.
var profileMethods = map[string]string{"MyName": "name", "MyShortDescription": "short_description", "MyDescription": "description"}

// profile отвечает на методы профиля бота. false: метод не профиля.
func (d *demoTelegram) profile(w http.ResponseWriter, req *http.Request) bool {
	method := req.URL.Path[strings.LastIndex(req.URL.Path, "/")+1:]
	if method == "setMyProfilePhoto" || method == "removeMyProfilePhoto" {
		_, _ = io.Copy(io.Discard, req.Body)
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		return true
	}
	field, ok := profileMethods[strings.TrimPrefix(strings.TrimPrefix(method, "get"), "set")]
	if !ok {
		return false
	}
	var in map[string]string
	_ = json.NewDecoder(req.Body).Decode(&in)
	key := field + "|" + in["language_code"]
	d.profMu.Lock()
	defer d.profMu.Unlock()
	if d.prof == nil {
		d.prof = map[string]string{}
		for k, v := range demoProfileStart {
			d.prof[k] = v
		}
	}
	if strings.HasPrefix(method, "set") {
		d.prof[key] = in[field]
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		return true
	}
	out, _ := json.Marshal(map[string]any{"ok": true, "result": map[string]string{field: d.prof[key]}})
	_, _ = w.Write(out)
	return true
}
