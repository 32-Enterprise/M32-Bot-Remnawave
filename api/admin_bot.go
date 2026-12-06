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
	id, err := a.d.Core.RequestBotToken(r.Context(), ad.Actor, in.Token)
	return AdminSettingResult{Pending: err == nil, ConfirmID: id}, err
}
