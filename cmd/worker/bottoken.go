package main

import (
	"crypto/sha256"
	"encoding/hex"
)

// botTokenOf выбирает токен бота из BOT_TOKEN окружения и токена, сохранённого при смене на экране «Бот».
// Сохранённый главнее: после смены через экран действует новый, прежний BOT_TOKEN из /etc/worker/env его
// не перекрывает. При смене запоминается отпечаток BOT_TOKEN, каким он был в тот момент (mark). Если владелец потом
// сам вписал в окружение другой токен (например, сохранённый отозван в BotFather, бот молчит и «Да» на новую смену
// не подтвердить), отпечаток не совпадает и действует окружение. Смена без отпечатка (версия до него) оставляет
// сохранённый главным, как было.
func botTokenOf(envToken, saved, mark string) string {
	if saved == "" {
		return envToken
	}
	if mark != "" && envToken != "" && mark != botTokenMark(envToken) {
		return envToken
	}
	return saved
}

// botTokenMark это отпечаток токена из окружения: по нему видно, что BOT_TOKEN поменяли после смены в админке.
// Сам токен в отпечатке не восстановить.
func botTokenMark(token string) string {
	h := sha256.Sum256([]byte("worker/bot-token-env/v1\n" + token))
	return hex.EncodeToString(h[:])
}
