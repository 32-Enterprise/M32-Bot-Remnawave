// Package field переводит значения из бэкапов чужих ботов в типы Go. Значение приходит тем, что дал читатель:
// текст из дампа PostgreSQL (булевы "t"/"f"), json.Number, bool и строка из JSON или int64, float64, []byte
// и time.Time из SQLite. nil значит NULL. Ошибки не содержат самих значений: в бэкапе бывают секреты.
package field

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrType  = errors.New("значение не того вида")
	ErrRange = errors.New("число вне допустимого диапазона")
	ErrTime  = errors.New("дата не разобрана")
)

// Int читает целое. ok ложно у NULL. Дробь, мусор и число вне int64 дают ошибку: копейки не округляются.
func Int(v any) (n int64, ok bool, err error) {
	switch x := v.(type) {
	case nil:
		return 0, false, nil
	case int64:
		return x, true, nil
	case int:
		return int64(x), true, nil
	case bool:
		return 0, false, ErrType
	case float64:
		// SQLite отдаёт REAL, если в колонку записали дробь: целым считается только целое значение.
		if x != math.Trunc(x) || math.IsInf(x, 0) || math.IsNaN(x) {
			return 0, false, ErrType
		}
		if x >= 1<<63 || x < -(1<<63) {
			return 0, false, ErrRange
		}
		return int64(x), true, nil
	}
	s, ok := text(v)
	if !ok {
		return 0, false, ErrType
	}
	n, err = strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if errors.Is(err, strconv.ErrRange) {
		return 0, false, ErrRange
	}
	if err != nil {
		return 0, false, ErrType
	}
	return n, true, nil
}

// Bool читает булево: true/false, t/f, 1/0 и такие же строки. ok ложно у NULL.
func Bool(v any) (b bool, ok bool, err error) {
	switch x := v.(type) {
	case nil:
		return false, false, nil
	case bool:
		return x, true, nil
	case int64:
		if x == 0 || x == 1 {
			return x == 1, true, nil
		}
		return false, false, ErrType
	}
	s, ok := text(v)
	if !ok {
		return false, false, ErrType
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "t", "true", "1":
		return true, true, nil
	case "f", "false", "0":
		return false, true, nil
	}
	return false, false, ErrType
}

// Дата и время, как их пишут pg_dump (timestamptz "2026-11-30 12:00:00.5+03"), isoformat Python и SQLAlchemy
// в SQLite. Без зоны время считается UTC.
var layouts = []string{
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999Z07",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04:05.999999999Z07:00",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02",
}

// Time читает дату. ok ложно у NULL. Пустая строка, infinity и год вне 1970..9999 дают ошибку.
func Time(v any) (t time.Time, ok bool, err error) {
	switch x := v.(type) {
	case nil:
		return time.Time{}, false, nil
	case time.Time:
		t = x.UTC()
	default:
		s, isText := text(v)
		if !isText || len(s) > 64 {
			return time.Time{}, false, ErrTime
		}
		s = strings.TrimSpace(s)
		parsed := false
		for _, l := range layouts {
			if t, err = time.Parse(l, s); err == nil {
				parsed = true
				break
			}
		}
		if !parsed {
			return time.Time{}, false, ErrTime
		}
		t = t.UTC()
	}
	if t.Year() < 1970 || t.Year() > 9999 {
		return time.Time{}, false, ErrTime
	}
	return t, true, nil
}

// Str читает текст: строки и байты как есть, числа их записью. Неверный UTF-8 заменяется. ok ложно у NULL
// и у значения, которое текстом не бывает (bool, время).
func Str(v any) (string, bool) {
	s, ok := text(v)
	if !ok {
		return "", false
	}
	return strings.ToValidUTF8(s, "�"), true
}

// Cut обрезает текст до max символов. cut истинно, если обрезал.
func Cut(s string, max int) (out string, cut bool) {
	if utf8.RuneCountInString(s) <= max {
		return s, false
	}
	return string([]rune(s)[:max]), true
}

func text(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case []byte:
		return string(x), true
	case json.Number:
		return string(x), true
	case int64:
		return strconv.FormatInt(x, 10), true
	}
	return "", false
}

// Lang приводит язык бота к языку текстов: русский, украинский, белорусский и казахский дают ru, остальные en,
// пусто остаётся пустым. Регистр не важен (remnashop пишет RU).
func Lang(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	if i := strings.IndexAny(code, "-_"); i > 0 {
		code = code[:i]
	}
	switch code {
	case "":
		return ""
	case "ru", "uk", "ua", "be", "kk":
		return "ru"
	}
	return "en"
}

// GB переводит гигабайты в байты. Отрицательное и переполнение дают ErrRange.
func GB(n int64) (int64, error) {
	if n < 0 || n > math.MaxInt64>>30 {
		return 0, ErrRange
	}
	return n << 30, nil
}

// URL проверяет ссылку подписки: http или https, без пробелов и управляющих символов, не длиннее 2048.
func URL(s string) bool {
	if len(s) > 2048 || !(strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")) {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r == 0x7f })
}
