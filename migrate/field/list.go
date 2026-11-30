package field

import (
	"encoding/json"
	"errors"
	"strings"
)

// MaxSquads: больше групп серверов у одной подписки не бывает, длиннее список значит мусор.
const MaxSquads = 100

var ErrList = errors.New("список групп серверов не разобран")

// UUID проверяет вид 8-4-4-4-12 из шестнадцатеричных цифр и отдаёт его в нижнем регистре.
func UUID(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) != 36 {
		return "", false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return "", false
			}
			continue
		}
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "", false
		}
	}
	return s, true
}

// Squads читает список UUID групп серверов: JSON-массив строк (connected_squads у Bedolaga, в дампе текстом,
// в database.json строкой с JSON внутри или самим массивом) или массив PostgreSQL {a,b} (internal_squads
// у remnashop). NULL и пустой список дают nil. Не UUID, не список и больше MaxSquads дают ошибку.
func Squads(v any) ([]string, error) {
	var items []any
	switch x := v.(type) {
	case nil:
		return nil, nil
	case []any:
		items = x
	default:
		s, ok := text(v)
		if !ok {
			return nil, ErrList
		}
		s = strings.TrimSpace(s)
		switch {
		case s == "" || s == "null":
			return nil, nil
		case strings.HasPrefix(s, "{"):
			return pgArray(s)
		}
		if len(s) > MaxSquads*40 || json.Unmarshal([]byte(s), &items) != nil {
			return nil, ErrList
		}
	}
	if len(items) > MaxSquads {
		return nil, ErrList
	}
	var out []string
	for _, it := range items {
		s, ok := it.(string)
		if !ok {
			return nil, ErrList
		}
		u, ok := UUID(s)
		if !ok {
			return nil, ErrList
		}
		out = append(out, u)
	}
	return out, nil
}

// pgArray читает одномерный массив uuid[] из дампа: {a,b}, элементы без кавычек или в двойных кавычках.
func pgArray(s string) ([]string, error) {
	if len(s) > MaxSquads*40 || !strings.HasSuffix(s, "}") {
		return nil, ErrList
	}
	body := s[1 : len(s)-1]
	if body == "" {
		return nil, nil
	}
	parts := strings.Split(body, ",")
	if len(parts) > MaxSquads {
		return nil, ErrList
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		u, ok := UUID(strings.Trim(p, `"`))
		if !ok {
			return nil, ErrList
		}
		out = append(out, u)
	}
	return out, nil
}
