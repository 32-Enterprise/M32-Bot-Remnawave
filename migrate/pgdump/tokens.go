package pgdump

import (
	"errors"
	"unicode/utf8"
)

type tokKind byte

const (
	tEnd    tokKind = iota
	tWord           // слово без кавычек в нижнем регистре: имя или ключевое слово
	tName           // имя в двойных кавычках
	tNumber         // число как написано
	tString         // строка в одинарных кавычках, уже раскодированная
	tPunct          // ( ) , ; .
)

type token struct {
	kind tokKind
	text string
}

// scanner делит команду SQL на слова. Тексты ошибок без значений из дампа.
type scanner struct {
	s   []byte
	i   int
	std bool // standard_conforming_strings
}

var (
	errSyntax = errors.New("непонятный символ")
	errLong   = errors.New("имя длиннее 63 байт")
)

// maxName: PostgreSQL не даёт имён длиннее 63 байт, длинное имя значит мусор, а ошибка остаётся короткой.
const maxName = 63

func (sc *scanner) next() (token, error) {
	for sc.i < len(sc.s) && isSpace(sc.s[sc.i]) {
		sc.i++
	}
	if sc.i >= len(sc.s) {
		return token{kind: tEnd}, nil
	}
	c := sc.s[sc.i]
	switch {
	case c == '\'':
		return sc.str(!sc.std)
	case c == '"':
		return sc.quoted()
	case c == '(' || c == ')' || c == ',' || c == ';' || c == '.':
		sc.i++
		return token{tPunct, string(c)}, nil
	case c == '-' || c == '+' || c >= '0' && c <= '9':
		return sc.number()
	case isIdent(c) && c != '$' && (c < '0' || c > '9'):
		return sc.word()
	}
	return token{}, errSyntax
}

func (sc *scanner) word() (token, error) {
	start := sc.i
	for sc.i < len(sc.s) && isIdent(sc.s[sc.i]) {
		sc.i++
	}
	if sc.i-start > maxName {
		return token{}, errLong
	}
	w := lower(sc.s[start:sc.i])
	if sc.i < len(sc.s) && sc.s[sc.i] == '\'' {
		switch w {
		case "e":
			return sc.str(true)
		case "b", "x":
			return sc.str(false)
		}
	}
	return token{tWord, w}, nil
}

func (sc *scanner) number() (token, error) {
	start := sc.i
	if c := sc.s[sc.i]; c == '-' || c == '+' {
		sc.i++
	}
	digits := false
	for sc.i < len(sc.s) {
		c := sc.s[sc.i]
		switch {
		case c >= '0' && c <= '9':
			digits = true
		case c == '.' || c == 'e' || c == 'E':
		case (c == '-' || c == '+') && (sc.s[sc.i-1] == 'e' || sc.s[sc.i-1] == 'E'):
		default:
			return sc.numberEnd(start, digits)
		}
		sc.i++
	}
	return sc.numberEnd(start, digits)
}

func (sc *scanner) numberEnd(start int, digits bool) (token, error) {
	if !digits {
		return token{}, errSyntax
	}
	return token{tNumber, string(sc.s[start:sc.i])}, nil
}

// quoted читает имя в двойных кавычках, "" внутри значит одну кавычку.
func (sc *scanner) quoted() (token, error) {
	var out []byte
	for sc.i++; sc.i < len(sc.s); sc.i++ {
		c := sc.s[sc.i]
		if c == '"' {
			if sc.i+1 < len(sc.s) && sc.s[sc.i+1] == '"' {
				out = append(out, '"')
				sc.i++
				continue
			}
			sc.i++
			if len(out) > maxName {
				return token{}, errLong
			}
			return token{tName, string(out)}, nil
		}
		out = append(out, c)
	}
	return token{}, errors.New("имя в кавычках не закрыто")
}

// str читает строку в одинарных кавычках. esc: обратная косая экранирует, как в E'...'.
func (sc *scanner) str(esc bool) (token, error) {
	var out []byte
	for sc.i++; sc.i < len(sc.s); sc.i++ {
		c := sc.s[sc.i]
		switch {
		case c == '\'' && sc.i+1 < len(sc.s) && sc.s[sc.i+1] == '\'':
			out = append(out, '\'')
			sc.i++
		case c == '\'':
			sc.i++
			return token{tString, string(out)}, nil
		case c == '\\' && esc:
			var err error
			if out, err = sc.escape(out); err != nil {
				return token{}, err
			}
		default:
			out = append(out, c)
		}
	}
	return token{}, errors.New("строка в кавычках не закрыта")
}

// escape разбирает экранирование E-строки после обратной косой: \b \f \n \r \t, \ooo, \xhh, \uXXXX, \UXXXXXXXX,
// остальное как есть.
func (sc *scanner) escape(out []byte) ([]byte, error) {
	sc.i++
	if sc.i >= len(sc.s) {
		return nil, errors.New("строка оборвана после обратной косой")
	}
	c := sc.s[sc.i]
	if b, ok := simpleEscape(c); ok {
		return append(out, b), nil
	}
	switch {
	case c >= '0' && c <= '7':
		v, n := digitsAt(sc.s[sc.i:], 3, 8)
		sc.i += n - 1
		return append(out, byte(v)), nil
	case c == 'x' && sc.i+1 < len(sc.s) && hexVal(sc.s[sc.i+1]) >= 0:
		v, n := digitsAt(sc.s[sc.i+1:], 2, 16)
		sc.i += n
		return append(out, byte(v)), nil
	case c == 'u' || c == 'U':
		size := 4
		if c == 'U' {
			size = 8
		}
		v, n := digitsAt(sc.s[sc.i+1:], size, 16)
		if n != size || v > utf8.MaxRune || v >= 0xD800 && v <= 0xDFFF {
			return nil, errors.New("неверный \\u в строке")
		}
		sc.i += n
		return utf8.AppendRune(out, rune(v)), nil
	}
	return append(out, c), nil
}

// simpleEscape: однобуквенные экранирования, общие для E-строк и COPY (\v только в COPY, здесь тоже безвредно).
func simpleEscape(c byte) (byte, bool) {
	switch c {
	case 'b':
		return '\b', true
	case 'f':
		return '\f', true
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case 'v':
		return '\v', true
	}
	return 0, false
}

// digitsAt читает до max цифр по основанию base и отдаёт значение и число цифр.
func digitsAt(s []byte, max, base int) (int, int) {
	v, n := 0, 0
	for n < max && n < len(s) {
		d := hexVal(s[n])
		if d < 0 || d >= base {
			break
		}
		v = v*base + d
		n++
	}
	return v, n
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c|0x20 >= 'a' && c|0x20 <= 'f':
		return int(c|0x20-'a') + 10
	}
	return -1
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// lower приводит к нижнему регистру только латиницу, как PostgreSQL для имён без кавычек.
func lower(b []byte) string {
	out := []byte(string(b))
	for i, c := range out {
		if c >= 'A' && c <= 'Z' {
			out[i] = c + 32
		}
	}
	return string(out)
}

// qualified читает имя таблицы: имя или схема.имя.
func (sc *scanner) qualified() (schema, name string, err error) {
	t, err := sc.next()
	if err != nil || (t.kind != tWord && t.kind != tName) {
		return "", "", errors.New("нет имени таблицы")
	}
	save := sc.i
	if dot, _ := sc.next(); dot.kind != tPunct || dot.text != "." {
		sc.i = save
		return "", t.text, nil
	}
	t2, err := sc.next()
	if err != nil || (t2.kind != tWord && t2.kind != tName) {
		return "", "", errors.New("нет имени таблицы после схемы")
	}
	return t.text, t2.text, nil
}

// nameList читает (имя, имя, ...) после открывающей скобки и проверяет повторы.
func (sc *scanner) nameList() ([]string, error) {
	var names []string
	seen := map[string]bool{}
	for {
		t, err := sc.next()
		if err != nil || (t.kind != tWord && t.kind != tName) {
			return nil, errors.New("в списке колонок не имя")
		}
		if seen[t.text] {
			return nil, errors.New("колонка " + t.text + " повторяется")
		}
		seen[t.text] = true
		names = append(names, t.text)
		sep, err := sc.next()
		switch {
		case err != nil || sep.kind != tPunct:
			return nil, errors.New("в списке колонок нет запятой или скобки")
		case sep.text == ")":
			return names, nil
		case sep.text != ",":
			return nil, errors.New("в списке колонок нет запятой или скобки")
		}
	}
}
