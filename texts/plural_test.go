package texts

import (
	"errors"
	"regexp"
	"strings"
	"testing"
)

// Форма слова после числа выбирается одной функцией: три формы для русского, две для английского.
func TestPlural(t *testing.T) {
	ru := []string{"день", "дня", "дней"}
	en := []string{"day", "days"}
	for n, want := range map[int64]string{0: "дней", 1: "день", 2: "дня", 4: "дня", 5: "дней", 11: "дней", 12: "дней",
		14: "дней", 21: "день", 22: "дня", 25: "дней", 101: "день", 111: "дней", 112: "дней", -1: "день"} {
		if got := Plural(n, ru); got != want {
			t.Errorf("ru %d: %q, ждали %q", n, got, want)
		}
	}
	for n, want := range map[int64]string{0: "days", 1: "day", 2: "days", 11: "days", 21: "days"} {
		if got := Plural(n, en); got != want {
			t.Errorf("en %d: %q, ждали %q", n, got, want)
		}
	}
	if got := Plural(7, []string{"ГБ"}); got != "ГБ" {
		t.Errorf("одна форма: %q", got)
	}
}

// Подстановка {days|день|дня|дней} пишет число и слово в нужной форме, одним проходом с остальными.
func TestFillForms(t *testing.T) {
	for _, c := range []struct{ tpl, days, want string }{
		{"Осталось {days|день|дня|дней}", "1", "Осталось 1 день"},
		{"Осталось {days|день|дня|дней}", "3", "Осталось 3 дня"},
		{"Осталось {days|день|дня|дней}", "30", "Осталось 30 дней"},
		{"{days|day|days} left", "1", "1 day left"},
		{"{days|day|days} left", "2", "2 days left"},
		{"{days|day|days} left, {days} total", "5", "5 days left, 5 total"},
		{"Осталось {days|день|дня|дней}", "{x}", "Осталось {x} дней"}, // не число: значение как есть, форма «много»
	} {
		if got := Fill(c.tpl, map[string]string{"days": c.days, "x": "X"}); got != c.want {
			t.Errorf("%q при %s: %q, ждали %q", c.tpl, c.days, got, c.want)
		}
	}
	if got := Fill("Осталось {days|день|дня|дней}", nil); got != "Осталось {days|день|дня|дней}" {
		t.Errorf("без значения подстановка остаётся как есть: %q", got)
	}
}

// Правка админа с формами проверяется: имя подстановки из списка ключа, от одной до трёх непустых форм.
func TestCheckForms(t *testing.T) {
	tx, _ := newTexts(t, "ru")
	if err := tx.Check("buy.success", "ru", "Ещё {days|день|дня|дней}"); err != nil {
		t.Fatalf("верные формы отклонены: %v", err)
	}
	if err := tx.Check("buy.success", "ru", "Ещё {foo|день|дня|дней} {days}"); !errors.Is(err, ErrUnknownParam) {
		t.Fatalf("неизвестная подстановка в формах: %v", err)
	}
	for _, bad := range []string{"Ещё {days|}", "Ещё {days|день||дней}", "Ещё {days|a|b|c|d}"} {
		if err := tx.Check("buy.success", "ru", bad); !errors.Is(err, ErrBadForms) {
			t.Errorf("%q: ждали ErrBadForms, получили %v", bad, err)
		}
	}
}

// Число перед словом-единицей пишется через формы: не бывает «1 days», «1 дн.» вперемешку с «2 дня» и «1-day».
func TestStyleCountForms(t *testing.T) {
	bare := regexp.MustCompile(`(?i)\{[a-z_]+\}(-day|( more| new)?[  ](days?|minutes?|hours?|attempts?|stars?|mismatch(es)?|subscriptions?|uses?|users?|` +
		`дн\.|дн[яейь]+|день|минут[аы]?|час(а|ов)?|попыт(ка|ки|ок)|звёзд[аы]?|звезд[аы]?)([^\p{L}]|$))`)
	// Эти подстановки не числа: «{tariff} subscription» это название тарифа, а не счёт.
	notCount := map[string]bool{"{tariff}": true, "{user}": true, "{admin}": true, "{app}": true, "{title}": true, "{name}": true}
	for _, d := range defs {
		for _, s := range []string{d.Default, d.En} {
			for _, m := range bare.FindAllString(s, -1) {
				if !notCount[m[:strings.IndexByte(m, '}')+1]] {
					t.Errorf("%s: «%s» без формы числа, нужно {имя|форма|…}: %q", d.Key, strings.TrimSpace(m), s)
				}
			}
		}
	}
	// «дн.» было и сокращением, и точкой: после формы числа новое предложение начинается с точки.
	lost := regexp.MustCompile(`\|[^{}]*\} [А-ЯЁA-Z]`)
	for _, d := range defs {
		for _, s := range []string{d.Default, d.En} {
			if m := lost.FindString(s); m != "" {
				t.Errorf("%s: нет точки после формы числа «%s»: %q", d.Key, m, s)
			}
		}
	}
}
