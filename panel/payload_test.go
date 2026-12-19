package panel

import (
	"testing"
	"time"
)

// Создание абонента без Telegram не шлёт telegramId: у нового пользователя панели его и так нет. С Telegram шлёт.
func TestPayloadTelegramID(t *testing.T) {
	now := time.Now()
	s := State{Username: "e05", ExpireAt: now.Add(time.Hour), Enabled: true}
	if v, ok := payload(s, now)["telegramId"]; ok {
		t.Fatalf("создание без Telegram шлёт telegramId %v", v)
	}
	s.TelegramID = 777
	if v := payload(s, now)["telegramId"]; v != int64(777) {
		t.Fatalf("telegramId %v", v)
	}
}
