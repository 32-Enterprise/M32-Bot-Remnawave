package pgdump

// lexer следит за SQL вне данных COPY: строки в кавычках, имена в двойных кавычках, тела функций в $метка$,
// комментарии до конца строки и точки с запятой. По нему видно, начинается ли строка дампа с новой команды:
// COPY или INSERT внутри тела функции или строки данными не считаются.
type lexer struct {
	std     bool   // standard_conforming_strings: обратная косая в обычной строке не экранирует
	quote   bool   // внутри '...'
	esc     bool   // строка с экранированием обратной косой (E'...' или std выключен)
	slash   bool   // предыдущий байт в строке был экранирующей обратной косой
	dquote  bool   // внутри "..."
	comment bool   // после -- до конца строки
	body    string // открытая $метка$, пусто вне тела
	match   int    // сколько байт закрывающей метки совпало
	tag     []byte // собираемая метка, начиная с $
	prev    byte
	ends    int  // точек с запятой вне кавычек: конец команды
	mid     bool // внутри строки дампа, а не в её начале
	start   bool // последняя строка началась вне кавычек и тела функции
	ends0   int  // ends в начале последней строки
}

// feed пропускает через лексер кусок дампа.
func (l *lexer) feed(b []byte) {
	for _, c := range b {
		if !l.mid {
			l.start, l.ends0 = !l.open() && l.tag == nil, l.ends
		}
		l.byte(c)
		l.prev = c
		l.mid = c != '\n'
	}
}

func (l *lexer) byte(c byte) {
	switch {
	case l.body != "":
		l.inBody(c)
	case l.quote:
		l.inQuote(c)
	case l.dquote:
		l.dquote = c != '"'
	case l.comment:
		l.comment = c != '\n'
	case l.tag != nil:
		l.inTag(c)
	default:
		l.normal(c)
	}
}

func (l *lexer) normal(c byte) {
	switch c {
	case '\'':
		l.quote = true
		l.esc = !l.std || l.prev == 'E' || l.prev == 'e'
	case '"':
		l.dquote = true
	case '-':
		l.comment = l.prev == '-'
	case ';':
		l.ends++
	case '$':
		if !isIdent(l.prev) {
			l.tag = []byte{'$'}
		}
	}
}

func (l *lexer) inQuote(c byte) {
	switch {
	case l.slash:
		l.slash = false
	case c == '\\' && l.esc:
		l.slash = true
	case c == '\'':
		l.quote = false
	}
}

// inTag собирает $метка$: буква или _ первой, дальше ещё и цифры. Не метка: байт разбирается как обычный.
func (l *lexer) inTag(c byte) {
	switch {
	case c == '$':
		l.body = string(append(l.tag, '$'))
		l.tag = nil
	case len(l.tag) < 64 && (c == '_' || c >= 0x80 || c|0x20 >= 'a' && c|0x20 <= 'z' || len(l.tag) > 1 && c >= '0' && c <= '9'):
		l.tag = append(l.tag, c)
	default:
		l.tag = nil
		l.normal(c)
	}
}

func (l *lexer) inBody(c byte) {
	if c == l.body[l.match] {
		l.match++
		if l.match == len(l.body) {
			l.body, l.match = "", 0
		}
		return
	}
	l.match = 0
	if c == l.body[0] {
		l.match = 1
	}
}

// atStart: последняя прочитанная строка начиналась вне кавычек и тела функции.
func (l *lexer) atStart() bool { return l.start }

// open: что-то не закрыто, дамп оборван внутри строки или тела функции.
func (l *lexer) open() bool { return l.quote || l.dquote || l.body != "" }

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || c|0x20 >= 'a' && c|0x20 <= 'z' || c >= '0' && c <= '9'
}
