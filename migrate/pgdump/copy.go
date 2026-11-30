package pgdump

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// copyBlock это открытый блок COPY ... FROM stdin. cols пусто у чужой таблицы: её строки пропускаются.
type copyBlock struct {
	table string
	start int
	cols  *columns
}

// openCopy разбирает заголовок COPY схема.таблица (колонки) FROM stdin;
func (r *Reader) openCopy(line []byte, long bool) error {
	sc := scanner{s: line, std: true}
	_, _ = sc.next() // COPY
	schema, name, err := sc.qualified()
	if err != nil {
		return r.fail("заголовок COPY не разобран: %v", err)
	}
	if !r.wanted(schema, name) {
		if long || bytes.HasSuffix(line, []byte(" FROM stdin;")) {
			r.copy = &copyBlock{table: name, start: r.line}
		}
		return nil
	}
	if long {
		return r.fail("%w: заголовок COPY таблицы %s, предел %d байт", ErrLineTooLong, name, r.lim.Line)
	}
	names, err := copyColumns(&sc, r.creates[name])
	if err != nil {
		return r.fail("заголовок COPY таблицы %s: %v", name, err)
	}
	r.copy = &copyBlock{table: name, start: r.line, cols: newColumns(names)}
	return nil
}

// copyColumns читает список колонок и хвост FROM stdin; без списка берёт колонки из CREATE TABLE.
func copyColumns(sc *scanner, fromCreate []string) ([]string, error) {
	t, err := sc.next()
	names := fromCreate
	if err == nil && t.kind == tPunct && t.text == "(" {
		if names, err = sc.nameList(); err != nil {
			return nil, err
		}
		t, err = sc.next()
	}
	for _, want := range []string{"from", "stdin", ";", ""} {
		if err != nil || t.text != want {
			return nil, errors.New("ждали только FROM stdin; другие виды COPY не поддерживаются")
		}
		t, err = sc.next()
	}
	return names, nil
}

func newColumns(names []string) *columns {
	c := &columns{names: names, index: make(map[string]int, len(names))}
	for i, n := range names {
		c.index[n] = i
	}
	return c
}

// copyLine читает строку блока COPY. ok: отдана строка нужной таблицы.
func (r *Reader) copyLine() (row Row, ok bool, err error) {
	b := r.copy
	line, long, err := r.readLine(nil)
	if err == io.EOF {
		return Row{}, false, r.fail("блок COPY таблицы %s не закрыт строкой \\. (начат на строке %d)", b.table, b.start)
	}
	if err != nil {
		return Row{}, false, err
	}
	if !long && string(line) == `\.` {
		r.copy = nil
		return Row{}, false, nil
	}
	if b.cols == nil {
		return Row{}, false, nil
	}
	if long {
		return Row{}, false, r.fail("%w: таблица %s, предел %d байт", ErrLineTooLong, b.table, r.lim.Line)
	}
	if err := r.countRow(b.table); err != nil {
		return Row{}, false, err
	}
	vals, null, err := splitCopy(line, len(b.cols.names))
	if err != nil {
		return Row{}, false, r.fail("таблица %s: %v", b.table, err)
	}
	row = Row{Table: b.table, Line: r.line, cols: b.cols, vals: vals, null: null}
	if err := checkUTF8(row); err != nil {
		return Row{}, false, r.fail("%v", err)
	}
	return row, true, nil
}

// splitCopy делит строку COPY в текстовом формате на поля по табу и раскодирует их: \N это NULL,
// \b \f \n \r \t \v, \ooo (1-3 восьмеричные цифры), \xhh (1-2 шестнадцатеричные), остальное после \ как есть.
func splitCopy(line []byte, n int) ([]string, []bool, error) {
	vals := make([]string, 0, n)
	null := make([]bool, 0, n)
	if n == 0 && len(line) == 0 {
		return vals, null, nil
	}
	var cur []byte
	start := 0
	for i := 0; i <= len(line); i++ {
		if i == len(line) || line[i] == '\t' {
			isNull := string(line[start:i]) == `\N`
			v := string(cur)
			if isNull {
				v = ""
			}
			vals = append(vals, v)
			null = append(null, isNull)
			cur, start = cur[:0], i+1
			continue
		}
		if line[i] != '\\' {
			cur = append(cur, line[i])
			continue
		}
		i++
		if i == len(line) {
			return nil, nil, errors.New("обратная косая в конце строки")
		}
		c := line[i]
		if b, ok := simpleEscape(c); ok {
			cur = append(cur, b)
			continue
		}
		switch {
		case c >= '0' && c <= '7':
			v, k := digitsAt(line[i:], 3, 8)
			i += k - 1
			cur = append(cur, byte(v))
		case c == 'x' && i+1 < len(line) && hexVal(line[i+1]) >= 0:
			v, k := digitsAt(line[i+1:], 2, 16)
			i += k
			cur = append(cur, byte(v))
		default:
			cur = append(cur, c)
		}
	}
	if len(vals) != n {
		return nil, nil, fmt.Errorf("полей %d, а колонок %d", len(vals), n)
	}
	return vals, null, nil
}

// checkUTF8 не пускает дальше значения не в UTF-8: \377 и \xff в дампе дают любые байты.
func checkUTF8(row Row) error {
	for i, v := range row.vals {
		if !utf8.ValidString(v) {
			return fmt.Errorf("таблица %s, колонка %s: значение не в UTF-8", row.Table, row.cols.names[i])
		}
	}
	return nil
}

// createTable собирает колонки нужной таблицы из CREATE TABLE: они нужны INSERT без списка колонок.
type createTable struct {
	table string
	cols  []string
}

func (r *Reader) openCreate(line []byte, long bool) error {
	sc := scanner{s: line, std: true}
	for t, err := sc.next(); err == nil && t.text != "table"; t, err = sc.next() {
		if t.kind == tEnd {
			return nil
		}
	}
	schema, name, err := sc.qualified()
	if err != nil || long || !r.wanted(schema, name) || !bytes.HasSuffix(bytes.TrimSpace(line), []byte("(")) {
		return nil
	}
	r.create = &createTable{table: name}
	return nil
}

// createLine читает строку внутри CREATE TABLE: «    имя тип ...», CONSTRAINT пропускается, «)» закрывает.
// Строка без отступа и не «)» значит, что CREATE TABLE был не тот: он забывается, строка разбирается как команда.
func (r *Reader) createLine(line []byte) (done bool) {
	switch {
	case bytes.HasPrefix(line, []byte(")")):
		r.creates[r.create.table] = r.create.cols
		r.create = nil
		return true
	case len(line) == 0 || line[0] != ' ' && line[0] != '\t':
		r.create = nil
		return false
	}
	sc := scanner{s: line, std: true}
	t, err := sc.next()
	if err == nil && (t.kind == tName || t.kind == tWord && t.text != "constraint") {
		r.create.cols = append(r.create.cols, t.text)
	}
	return true
}
