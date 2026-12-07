package settings

import (
	"crypto/sha256"
	"encoding/hex"
)

// BotToken выбирает токен бота из BOT_TOKEN окружения и токена, сохранённого при смене на экране «Бот».
// Сохранённый главнее: после смены через экран действует новый, прежний BOT_TOKEN из /etc/worker/env его
// не перекрывает. При смене ядро той же транзакцией запоминает отпечаток BOT_TOKEN, каким он был в тот момент
// (mark, ключ KeyBotTokenEnv). Если владелец потом сам вписал в окружение другой токен (например, сохранённый
// отозван в BotFather, бот молчит и «Да» на новую смену не подтвердить), отпечаток не совпадает и действует
// окружение. Смена без отпечатка (версия до него) оставляет сохранённый главным, как было.
func BotToken(envToken, saved, mark string) string {
	if saved == "" {
		return envToken
	}
	if mark != "" && envToken != "" && mark != BotTokenMark(envToken) {
		return envToken
	}
	return saved
}

// BotTokenMark это отпечаток токена из окружения: по нему видно, что BOT_TOKEN поменяли после смены в админке.
// Сам токен в отпечатке не восстановить.
func BotTokenMark(token string) string {
	h := sha256.Sum256([]byte("worker/bot-token-env/v1\n" + token))
	return hex.EncodeToString(h[:])
}
