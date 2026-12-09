package core

import "strconv"

// TelegramRefused это отказ Telegram в действии владельца с понятным пояснением. 429: ErrTelegramWait и через
// сколько можно повторить (retry_after в секундах), иначе ErrTelegramRefused с причиной от Telegram. Код ответа
// Telegram стоит в пояснении в скобках.
func TelegramRefused(code int, description string, retryAfter int) error {
	tail := " (код " + strconv.Itoa(code) + ")"
	if code == 429 {
		return WithDetail(ErrTelegramWait, "повторить можно "+waitText(retryAfter)+tail)
	}
	if description == "" {
		description = "без причины"
	}
	return WithDetail(ErrTelegramRefused, description+tail)
}

// waitText это время ожидания словами с округлением вверх до минуты: «через 1 ч 7 мин».
func waitText(sec int) string {
	if sec <= 60 {
		return "через минуту"
	}
	m := (sec + 59) / 60
	switch {
	case m < 60:
		return "через " + strconv.Itoa(m) + " мин"
	case m%60 == 0:
		return "через " + strconv.Itoa(m/60) + " ч"
	}
	return "через " + strconv.Itoa(m/60) + " ч " + strconv.Itoa(m%60) + " мин"
}
