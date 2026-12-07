package settings

import (
	"strings"
	"testing"
)

// Какой токен главнее: сохранённый на экране «Бот», пока BOT_TOKEN в окружении тот же, что был при смене;
// окружение, если владелец вписал туда другой токен уже после смены.
func TestBotToken(t *testing.T) {
	const env, saved, other = "1:env", "2:saved", "3:other"
	for _, c := range []struct{ name, env, saved, mark, want string }{
		{"смены не было", env, "", "", env},
		{"смена до отпечатков", env, saved, "", saved},
		{"смена, окружение прежнее", env, saved, BotTokenMark(env), saved},
		{"окружение сменили после смены", other, saved, BotTokenMark(env), other},
		{"окружение пустое", "", saved, BotTokenMark(env), saved},
	} {
		if got := BotToken(c.env, c.saved, c.mark); got != c.want {
			t.Errorf("%s: %q, ждали %q", c.name, got, c.want)
		}
	}
	if m := BotTokenMark(env); strings.Contains(m, "env") || m == BotTokenMark(other) {
		t.Error("отпечаток выдаёт токен или не различает токены")
	}
}
