package settings

import "testing"

func TestRecurringAndPaidTrialDefaults(t *testing.T) {
	s, _ := newSettings(t)
	if s.Bool("recurring.enabled") || s.Int("recurring.before_hours") != 48 {
		t.Fatal("умолчания автоплатежа не те")
	}
	if s.Int("trial.price") != 0 || s.Int("trial.paid_days") != 3 || s.String("trial.mode") != "free" {
		t.Fatal("умолчания платного пробного не те: с ними всё работает как раньше")
	}
}

func TestRecurringSettingsAreMoney(t *testing.T) {
	for _, key := range []string{"recurring.enabled", "recurring.before_hours", "trial.price", "trial.paid_days", "trial.mode"} {
		if !IsMoney(key) {
			t.Errorf("%s меняет деньги, но не требует «Да» владельца", key)
		}
	}
}

func TestRecurringSettingsValidated(t *testing.T) {
	s, _ := newSettings(t)
	bad := map[string][]string{
		"recurring.before_hours": {"0", "47", "241", "-1", "x"},
		"trial.paid_days":        {"0", "366", "x"},
		"trial.mode":             {"", "Free", "paid,both", "x"},
		"trial.price":            {"-5", "1.5", "x"},
	}
	for key, values := range bad {
		for _, v := range values {
			if err := s.Set(key, v); err == nil {
				t.Errorf("%s=%q принято", key, v)
			}
		}
	}
	for key, v := range map[string]string{"recurring.before_hours": "72", "trial.paid_days": "7", "trial.mode": "both", "trial.price": "1000"} {
		if err := s.Set(key, v); err != nil {
			t.Errorf("%s=%q: %v", key, v, err)
		}
	}
}
