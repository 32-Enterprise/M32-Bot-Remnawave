package texts

import (
	"strconv"
	"strings"
)

// Plural выбирает форму слова после числа n. Три формы это русский (и другие языки с тем же правилом):
// «1 день, 2 дня, 5 дней, 21 день, 11 дней». Две формы это английский: «1 day, 2 days». Одна форма не меняется.
func Plural(n int64, forms []string) string {
	if n < 0 {
		n = -n
	}
	switch len(forms) {
	case 0:
		return ""
	case 1:
		return forms[0]
	case 2:
		if n == 1 {
			return forms[0]
		}
		return forms[1]
	}
	switch d, dd := n%10, n%100; {
	case d == 1 && dd != 11:
		return forms[0]
	case d >= 2 && d <= 4 && (dd < 12 || dd > 14):
		return forms[1]
	}
	return forms[2]
}

// Fill подставляет значения в текст одним проходом. {days} это значение как есть, {days|день|дня|дней} это число
// и слово в нужной форме: «3 дня». Подстановка без значения остаётся как есть, подставленное повторно не разбирается.
// Значение не число: оно как есть и последняя форма.
func Fill(tpl string, vars map[string]string) string {
	return placeholderRe.ReplaceAllStringFunc(tpl, func(m string) string {
		name, forms, _ := splitPlaceholder(m)
		v, ok := vars[name]
		if !ok {
			return m
		}
		if len(forms) == 0 {
			return v
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return v + " " + forms[len(forms)-1]
		}
		return v + " " + Plural(n, forms)
	})
}

// splitPlaceholder разбирает «{имя}» или «{имя|форма|форма}». ok=false значит, что формы заданы неверно:
// пустая форма или больше трёх.
func splitPlaceholder(m string) (name string, forms []string, ok bool) {
	parts := strings.Split(m[1:len(m)-1], "|")
	name, forms = parts[0], parts[1:]
	if len(parts) == 1 {
		return name, nil, true
	}
	if len(forms) > 3 {
		return name, forms, false
	}
	for _, f := range forms {
		if strings.TrimSpace(f) == "" {
			return name, forms, false
		}
	}
	return name, forms, true
}
