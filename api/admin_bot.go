package api

import "net/http"

// botToken просит сменить токен бота: ядро проверяет его в Telegram и ждёт «Да» владельца, после «Да» ставит
// вебхук на новый токен. Общий путь настроек bot.token не принимает.
func (a *adminAPI) botToken(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Token string `json:"token"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	return pendingResult(a.d.Core.RequestBotToken(r.Context(), ad.Actor, in.Token))
}

// miniAppMode переводит бота в режим Mini App или обратно одной правкой ядра: раздел, кнопка меню и режим вместе.
func (a *adminAPI) miniAppMode(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		On bool `json:"on"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.d.Core.SetAppMode(r.Context(), ad.Actor, in.On); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
