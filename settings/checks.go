package settings

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func init() {
	SetCheck("addons.traffic", checkTrafficPacks)
	SetCheck("admin.allow_ips", checkAllowIPs)
	SetCheck("autorenew.days_before", intRange("в днях, от 1 до 30", 1, 30))
	SetCheck("grace.days", intRange("в днях, от 1 до 30", 1, 30))
	SetCheck("grace.traffic_gb", intRange("в гигабайтах, от 1 до 1000: 0 в панели значил бы «без лимита»", 1, 1000))
	SetCheck("grace.text", maxRunes(500, "не длиннее 500 знаков"))
	SetCheck("trial.traffic_gb", intRange("в гигабайтах, от 0 до 10000: 0 без лимита", 0, maxPackGB))
	SetCheck("trial.devices", intRange("от 0 до 1000: 0 без лимита", 0, maxTrialDevices))
	SetCheck("trial.squads", checkSquads)
	SetCheck("grace.squads", checkSquads)
	SetCheck("notify.connect_minutes", intRange("в минутах, от 0 до 1440: 0 выключает напоминание", 0, 1440))
	SetCheck("remind.trial_hours", intRange("в часах, от 0 до 72: 0 выключает напоминание", 0, 72))
	SetCheck("ref.days", intRange("в днях, от 0 до 90: 0 выключает дни за приглашённого", 0, 90))
	SetCheck("ref.withdraw_min", intRange("не меньше 1 ₽", 100, maxMoney))
	SetCheck("ref.withdraw_hold_days", intRange("в днях, от 0 до 90: 0 даёт выводить бонус сразу", 0, 90))
	SetCheck("app.name", checkAppName)
	SetCheck("http.trusted_proxies", checkAllowIPs)
	SetCheck("legal.offer_url", checkHTTPSLink)
	SetCheck("legal.privacy_url", checkHTTPSLink)
	SetCheck("legal.version", checkLegalVersion)
}

const (
	maxPacks        = 10
	maxPackGB       = 10000
	maxAllowIPs     = 50
	maxTrialDevices = 1000 // больше устройств на одного абонента не бывает
)

// checkTrafficPacks проверяет пакеты докупки трафика: «гигабайты:цена в копейках» через запятую. Пусто это «докупки нет».
// Строка с опечаткой не молчит и не пропускается: админ видит пример формата.
func checkTrafficPacks(v string) *Hint {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	bad := Bad("формат пакета: гигабайты:цена в копейках, пакеты через запятую, пример 10:15000,50:50000")
	seen := map[int64]bool{}
	items := strings.Split(v, ",")
	if len(items) > maxPacks {
		return Bad("пакетов не больше 10, пример 10:15000,50:50000")
	}
	for _, item := range items {
		gb, price, ok := strings.Cut(strings.TrimSpace(item), ":")
		g, err1 := strconv.ParseInt(gb, 10, 64)
		p, err2 := strconv.ParseInt(price, 10, 64)
		if !ok || err1 != nil || err2 != nil || g <= 0 || g > maxPackGB || p <= 0 || p > maxMoney {
			return bad
		}
		if seen[g] {
			return Bad("пакеты на одинаковый объём повторяются, пример 10:15000,50:50000")
		}
		seen[g] = true
	}
	return nil
}

// checkAllowIPs проверяет список адресов админки: IP или сети через запятую. Опечатка в списке заперла бы владельца
// или открыла лишнее, поэтому неразобранное не принимается.
func checkAllowIPs(v string) *Hint {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	items := strings.Split(v, ",")
	if len(items) > maxAllowIPs {
		return Bad("адресов не больше 50")
	}
	for _, item := range items {
		item = strings.TrimSpace(item)
		if _, err := netip.ParsePrefix(item); err == nil {
			continue
		}
		if _, err := netip.ParseAddr(item); err != nil {
			return Bad("не адрес и не сеть: пример 203.0.113.5, 10.0.0.0/8")
		}
	}
	return nil
}

var squadRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// checkSquads проверяет список сквадов: UUID через запятую. Имя сквада или другой разделитель панель не примет,
// и абонент остался бы без подписки в панели. Пусто можно: сквады не выбраны.
func checkSquads(v string) *Hint {
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" && !squadRe.MatchString(item) {
			return Bad("нужны UUID сквадов из Remnawave через запятую, а не их имена, пример 0f2c1f6e-3b1a-4c9d-8e57-6a1b2c3d4e5f")
		}
	}
	return nil
}

// intRange проверяет целое число в пределах. Тип значения уже проверен реестром.
func intRange(hint hintText, lo, hi int64) Check {
	return func(v string) *Hint {
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil || n < lo || n > hi {
			return Bad(hint)
		}
		return nil
	}
}

// maxRunes ограничивает длину текста в знаках.
func maxRunes(limit int, hint hintText) Check {
	return func(v string) *Hint {
		if utf8.RuneCountInString(v) > limit {
			return Bad(hint)
		}
		return nil
	}
}

// checkAppName проверяет название сервиса: пусто (тогда показывается имя бота) или до 45 знаков без управляющих
// знаков и не одни пробелы.
func checkAppName(v string) *Hint {
	if v == "" {
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" || utf8.RuneCountInString(v) > 45 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
		return Bad("название до 45 знаков без переводов строки или пусто")
	}
	return nil
}

const maxLinkLen = 500

// checkHTTPSLink проверяет ссылку на документ: пусто или адрес https без пробелов.
func checkHTTPSLink(v string) *Hint {
	if v == "" {
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(v) > maxLinkLen || strings.ContainsAny(v, " \t\r\n<>\"") {
		return Bad("нужна ссылка вида https://example.com/offer")
	}
	return nil
}

var legalVersionRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// checkLegalVersion проверяет версию документов: короткая метка из букв, цифр, точки, дефиса и подчёркивания.
func checkLegalVersion(v string) *Hint {
	if !legalVersionRe.MatchString(v) {
		return Bad("версия: до 32 символов, буквы, цифры, дефис и подчёркивание, пример 2026-12")
	}
	return nil
}
