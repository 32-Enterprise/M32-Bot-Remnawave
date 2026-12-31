package bot

import "testing"

// В режиме both «Проверить» на экране канала выдаёт пробный без оплаты, который абонент выбрал до экрана канала:
// экран выбора пробного второй раз не показывается.
func TestTrialChannelCheckBoth(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "trial.mode", "both", "trial.days", "3", "trial.price", "1000", "trial.paid_days", "3",
		"trial.channel", "@news")
	e.start(t)
	e.api.member = "left"
	e.press(t, userTg, 5, "trialf")
	calls := e.api.take()
	golden(t, "trial_channel", calls)

	e.api.member = "member"
	e.press(t, userTg, 5, buttonData(t, calls, "Проверить"))
	golden(t, "trial_done", e.api.take())
}

// buttonData это данные кнопки с таким текстом в последнем экране из calls.
func buttonData(t *testing.T, calls []call, text string) string {
	t.Helper()
	for i := len(calls) - 1; i >= 0; i-- {
		if calls[i].markup == nil {
			continue
		}
		for _, row := range calls[i].markup.InlineKeyboard {
			for _, btn := range row {
				if btn.Text == text {
					return btn.CallbackData
				}
			}
		}
	}
	t.Fatalf("нет кнопки %q", text)
	return ""
}
