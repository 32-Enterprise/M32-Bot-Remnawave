package settings

import "testing"

// Первая настройка: скрыта ли она и когда прошла проверка бота. Обе в группе «Система» со своим экраном, «Да» им
// не нужно, а умолчания значат «не скрыта» и «не проверялась». Ядро пишет их своей транзакцией, как любую настройку.
func TestSetupSettings(t *testing.T) {
	s, _ := newSettings(t)
	if s.Bool("setup.done") || s.Int("setup.checked_at") != 0 {
		t.Fatal("умолчания первой настройки: ждали «не скрыта» и «не проверялась»")
	}
	for _, key := range []string{"setup.done", "setup.checked_at"} {
		d, ok := find(key)
		if !ok {
			t.Fatalf("%s нет в реестре", key)
		}
		if d.Group != "system" || d.Screen != ScreenSetup || d.Secret || d.Money || d.Restart || NeedsConfirm(key) {
			t.Errorf("%s: группа %q, экран %q, секрет %v, деньги %v, перезапуск %v, «Да» %v", key, d.Group, d.Screen,
				d.Secret, d.Money, d.Restart, NeedsConfirm(key))
		}
	}
	cases := []struct {
		name, key, value string
		ok               bool
	}{
		{"скрыта", "setup.done", "true", true},
		{"не скрыта", "setup.done", "false", true},
		{"скрыта словом", "setup.done", "да", false},
		{"время проверки", "setup.checked_at", "1767268800", true},
		{"время проверки словом", "setup.checked_at", "вчера", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.Validate(tc.key, tc.value); (err == nil) != tc.ok {
				t.Errorf("%s=%q: ошибка %v, ждали годность %v", tc.key, tc.value, err, tc.ok)
			}
		})
	}
}
