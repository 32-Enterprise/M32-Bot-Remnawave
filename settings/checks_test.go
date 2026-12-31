package settings

import (
	"errors"
	"strings"
	"testing"
)

func TestAddonsTrafficCheck(t *testing.T) {
	s, _ := newSettings(t)
	cases := []struct {
		name, value string
		ok          bool
	}{
		{"пусто: докупки нет", "", true},
		{"один пакет", "10:15000", true},
		{"два пакета с пробелом", "10:15000, 50:50000", true},
		{"единицы измерения в числе", "10ГБ:150", false},
		{"без цены", "10", false},
		{"без гигабайт", ":15000", false},
		{"нулевая цена", "10:0", false},
		{"отрицательные гигабайты", "-5:100", false},
		{"слишком много гигабайт", "100000:100", false},
		{"повтор пакета", "10:100,10:200", false},
		{"лишняя запятая", "10:100,", false},
		{"слишком много пакетов", "1:1,2:1,3:1,4:1,5:1,6:1,7:1,8:1,9:1,10:1,11:1", false},
		{"цена не число", "10:много", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := s.Validate("addons.traffic", c.value)
			if c.ok != (err == nil) {
				t.Fatalf("%q: %v", c.value, err)
			}
			if !c.ok {
				if !errors.Is(err, ErrBadValue) || !strings.Contains(err.Error(), "10:15000") {
					t.Errorf("в ошибке нет примера формата: %v", err)
				}
				if err := s.Set("addons.traffic", c.value); err == nil {
					t.Errorf("Set принял %q", c.value)
				}
			}
		})
	}
}

func TestAllowIPsCheck(t *testing.T) {
	s, _ := newSettings(t)
	for _, ok := range []string{"", "203.0.113.5", "203.0.113.5, 10.0.0.0/8", "2001:db8::1", "2001:db8::/32"} {
		if err := s.Validate("admin.allow_ips", ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"300.1.1.1", "ivan", "10.0.0.0/33", "1.1.1.1,", "1.1.1.1;2.2.2.2", "*"} {
		if err := s.Validate("admin.allow_ips", bad); !errors.Is(err, ErrBadValue) {
			t.Errorf("%q прошло: %v", bad, err)
		}
	}
	if d, ok := find("admin.allow_ips"); !ok || d.Default != "" || d.Secret {
		t.Errorf("настройка в реестре: %+v", d)
	}
}

func TestGraceChecks(t *testing.T) {
	s, _ := newSettings(t)
	cases := []struct {
		key, value string
		ok         bool
	}{
		{"grace.days", "3", true},
		{"grace.days", "30", true},
		{"grace.days", "0", false},
		{"grace.days", "31", false},
		{"grace.traffic_gb", "1", true},
		{"grace.traffic_gb", "0", false}, // 0 в панели значит «без лимита»
		{"grace.traffic_gb", "-1", false},
		{"grace.traffic_gb", "1001", false},
		{"grace.text", "Доступны основные сайты", true},
		{"grace.text", strings.Repeat("я", 501), false},
	}
	for _, c := range cases {
		if err := s.Validate(c.key, c.value); c.ok != (err == nil) {
			t.Errorf("%s=%q: %v", c.key, c.value, err)
		}
	}
	if s.Bool("grace.enabled") || s.Int("grace.days") != 3 || s.Int("grace.traffic_gb") != 1 {
		t.Error("умолчания мягкого доступа: выключен, 3 дня, 1 ГБ")
	}
}

// Лимиты пробного уходят в панель: отрицательное число панель не примет, 0 значит «без лимита».
func TestTrialLimitChecks(t *testing.T) {
	s, _ := newSettings(t)
	cases := []struct {
		key, value string
		ok         bool
	}{
		{"trial.devices", "1", true},
		{"trial.devices", "0", true},
		{"trial.devices", "-1", false},
		{"trial.devices", "1001", false},
		{"trial.traffic_gb", "5", true},
		{"trial.traffic_gb", "0", true},
		{"trial.traffic_gb", "-1", false},
		{"trial.traffic_gb", "10001", false},
	}
	for _, c := range cases {
		err := s.Validate(c.key, c.value)
		if c.ok != (err == nil) {
			t.Errorf("%s=%q: %v", c.key, c.value, err)
		}
		if !c.ok && err != nil && !strings.Contains(err.Error(), "0 без лимита") {
			t.Errorf("%s=%q: в ошибке нет пояснения: %v", c.key, c.value, err)
		}
	}
}

// Сквады пробного и мягкого доступа панель принимает только по UUID: имя, другой разделитель и обрывок отклоняются.
func TestSquadChecks(t *testing.T) {
	s, _ := newSettings(t)
	const a, b = "0f2c1f6e-3b1a-4c9d-8e57-6a1b2c3d4e5f", "9A7D5B3C-1E2F-4A6B-9C8D-7E6F5A4B3C2D"
	cases := []struct {
		value string
		ok    bool
	}{
		{"", true},
		{" , ", true},
		{a, true},
		{a + ", " + b, true},
		{a + "," + b + ",", true},
		{"Germany", false},
		{a + ", Germany", false},
		{a + ";" + b, false},
		{a + " " + b, false},
		{a[:35], false},
		{"{" + a + "}", false},
	}
	for _, key := range []string{"trial.squads", "grace.squads"} {
		for _, c := range cases {
			err := s.Validate(key, c.value)
			if c.ok != (err == nil) {
				t.Errorf("%s=%q: %v", key, c.value, err)
			}
			if !c.ok && err != nil && !strings.Contains(err.Error(), "UUID") {
				t.Errorf("%s=%q: в ошибке нет пояснения: %v", key, c.value, err)
			}
		}
	}
}

func TestAppNameCheck(t *testing.T) {
	s, _ := newSettings(t)
	// Пусто можно: тогда абонент видит имя бота. Одни пробелы это ошибка ввода, а не пустое название.
	for v, ok := range map[string]bool{"Мой VPN": true, "": true, "   ": false, strings.Repeat("я", 45): true,
		strings.Repeat("я", 46): false, "строка\nвторая": false} {
		if err := s.Validate("app.name", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
}

func TestTrustedProxiesSetting(t *testing.T) {
	s, _ := newSettings(t)
	if d, ok := find("http.trusted_proxies"); !ok || d.Default != "127.0.0.1,::1" || d.Secret {
		t.Errorf("настройка в реестре: %+v", d)
	}
	if d, ok := find("http.addr"); !ok || d.Default != "127.0.0.1:8080" {
		t.Errorf("адрес по умолчанию: %+v", d)
	}
	for _, ok := range []string{"", "127.0.0.1,::1", "10.0.0.0/8, 192.168.1.5"} {
		if err := s.Validate("http.trusted_proxies", ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"proxy", "10.0.0.0/33", "*"} {
		if err := s.Validate("http.trusted_proxies", bad); !errors.Is(err, ErrBadValue) {
			t.Errorf("%q прошло: %v", bad, err)
		}
	}
}

func TestLegalSettings(t *testing.T) {
	s, _ := newSettings(t)
	for _, key := range []string{"legal.offer_url", "legal.privacy_url"} {
		for _, ok := range []string{"", "https://example.com/offer"} {
			if err := s.Validate(key, ok); err != nil {
				t.Errorf("%s %q: %v", key, ok, err)
			}
		}
		for _, bad := range []string{"http://example.com/offer", "example.com/offer", "javascript:alert(1)", "https://", "https://a b.com"} {
			if err := s.Validate(key, bad); !errors.Is(err, ErrBadValue) {
				t.Errorf("%s %q прошло: %v", key, bad, err)
			}
		}
	}
	for _, ok := range []string{"1", "2026-12", "v2_a"} {
		if err := s.Validate("legal.version", ok); err != nil {
			t.Errorf("версия %q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "1.2", "two words", "очень"} {
		if err := s.Validate("legal.version", bad); !errors.Is(err, ErrBadValue) {
			t.Errorf("версия %q прошла: %v", bad, err)
		}
	}
	if v, _ := s.Current("legal.version"); v != "1" {
		t.Errorf("версия по умолчанию %q", v)
	}
	if v, _ := s.Current("legal.offer_url"); v != "" {
		t.Errorf("ссылка по умолчанию %q", v)
	}
}

func TestConnectMinutesCheck(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"0": true, "15": true, "1440": true, "-1": false, "1441": false, "полчаса": false} {
		if err := s.Validate("notify.connect_minutes", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
	if d, ok := find("notify.connect_minutes"); !ok || d.Kind != KindInt || d.Default != "0" || d.Screen != ScreenNotify || d.Money {
		t.Errorf("настройка в реестре: %+v", d)
	}
}

func TestTrialHoursCheck(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"0": true, "3": true, "72": true, "-1": false, "73": false, "три": false} {
		if err := s.Validate("remind.trial_hours", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
	if d, ok := find("remind.trial_hours"); !ok || d.Kind != KindInt || d.Default != "0" || d.Group != "notify" || d.Screen != ScreenNotify || d.Money {
		t.Errorf("настройка в реестре: %+v", d)
	}
}

func TestRefDaysCheck(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"0": true, "7": true, "90": true, "-1": false, "91": false, "неделя": false} {
		if err := s.Validate("ref.days", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
	if d, ok := find("ref.days"); !ok || d.Kind != KindInt || d.Default != "7" || d.Group != "referral" || !d.Money {
		t.Errorf("настройка в реестре: %+v", d)
	}
}

// Вывод денег за друзей выключен по умолчанию, порог 500 ₽ и не меньше 1 ₽. Оба ключа меняют деньги (через «Да»
// владельца) и показываются только в режиме денег.
func TestRefWithdrawSettings(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"100": true, "50000": true, "99": false, "0": false, "-1": false, "пятьсот": false} {
		if err := s.Validate("ref.withdraw_min", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
	for key, def := range map[string]string{"ref.withdraw": "false", "ref.withdraw_min": "50000"} {
		if d, ok := find(key); !ok || d.Default != def || d.Group != "referral" || !d.Money || d.When != "ref.reward=money" {
			t.Errorf("настройка в реестре: %+v", d)
		}
	}
}

// Удержание бонуса перед выводом: по умолчанию 14 дней, от 0 до 90, меняется через «Да» владельца и видно только
// в режиме денег с включённым выводом.
func TestRefWithdrawHoldSetting(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"0": true, "14": true, "90": true, "91": false, "-1": false, "две недели": false} {
		if err := s.Validate("ref.withdraw_hold_days", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
	d, ok := find("ref.withdraw_hold_days")
	if !ok || d.Kind != KindInt || d.Default != "14" || d.Group != "referral" || !d.Money ||
		d.When != "ref.reward=money&ref.withdraw=true" {
		t.Errorf("настройка в реестре: %+v", d)
	}
}

// ref.reward это выбор режима бонуса за друга: деньги (умолчание, как раньше) или дни. Ключи приглашений
// показываются в админке только в своём режиме (When).
func TestRefRewardChoice(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"money": true, "days": true, "": false, "Days": false, "both": false} {
		err := s.Validate("ref.reward", v)
		if ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
		if err != nil && !strings.Contains(err.Error(), "money, days") {
			t.Errorf("в отказе нет вариантов: %v", err)
		}
	}
	d, ok := find("ref.reward")
	if !ok || d.Kind != KindString || d.Default != "money" || d.Group != "referral" || !d.Money || len(d.Choices) != 2 {
		t.Fatalf("настройка в реестре: %+v", d)
	}
	when := map[string]string{"ref.first_percent": "ref.reward=money", "ref.first_fixed": "ref.reward=money",
		"ref.each_percent": "ref.reward=money", "ref.welcome_bonus": "ref.reward=money", "ref.min_paid": "ref.reward=money",
		"ref.days": "ref.reward=days", "ref.reward": "", "ref.withdraw": "ref.reward=money", "ref.withdraw_min": "ref.reward=money"}
	for key, want := range when {
		if d, _ := find(key); d.When != want {
			t.Errorf("%s показывается при %q, ждали %q", key, d.When, want)
		}
	}
}

// У настройки-выбора умолчание входит в варианты, а каждое условие показа ссылается на выбор с таким вариантом
// или на флаг со значением true.
func TestChoicesAndWhenConsistent(t *testing.T) {
	for _, d := range Registry() {
		if len(d.Choices) > 0 && !d.hasChoice(d.Default) {
			t.Errorf("%s: умолчание %q не из вариантов", d.Key, d.Default)
		}
		if d.When == "" {
			continue
		}
		for _, cond := range strings.Split(d.When, "&") {
			key, val, _ := strings.Cut(cond, "=")
			c, ok := find(key)
			if !ok || !(c.hasChoice(val) || c.Kind == KindBool && val == "true") {
				t.Errorf("%s: условие %q не про вариант настройки-выбора или флаг", d.Key, cond)
			}
		}
	}
}

// Срок продления с баланса от 1 дня: 0 и минус выключали бы продление у всех молча.
func TestAutoRenewDaysCheck(t *testing.T) {
	s, _ := newSettings(t)
	for v, ok := range map[string]bool{"1": true, "30": true, "0": false, "-1": false, "31": false} {
		if err := s.Set("autorenew.days_before", v); ok != (err == nil) || (!ok && !errors.Is(err, ErrBadValue)) {
			t.Errorf("%s: %v", v, err)
		}
	}
}
