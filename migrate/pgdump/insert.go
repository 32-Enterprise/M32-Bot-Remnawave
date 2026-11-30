package pgdump

import (
	"errors"
	"fmt"
	"io"
)

// insert читает команду INSERT до точки с запятой вне кавычек, даже если строки в ней идут через несколько
// строк дампа. Чужая таблица пропускается без хранения, нужная разбирается в строки очереди.
func (r *Reader) insert(first []byte, long bool) error {
	start, ends0 := r.line, r.lex.ends0
	sc := scanner{s: first, std: r.lex.std}
	_, _ = sc.next() // INSERT
	_, _ = sc.next() // INTO
	schema, name, err := sc.qualified()
	if err != nil {
		return r.fail("INSERT не разобран: %v", err)
	}
	keep := r.wanted(schema, name)
	stmt, tooLong := first, long
	for r.lex.ends == ends0 {
		line, l2, err := r.readLine(r.lex.feed)
		if err == io.EOF {
			return r.fail("INSERT в таблицу %s не закончен (начат на строке %d)", name, start)
		}
		if err != nil {
			return err
		}
		if keep && !tooLong {
			tooLong = l2 || len(stmt)+1+len(line) > r.lim.Line
			stmt = append(append(stmt, '\n'), line...)
		}
	}
	if !keep {
		return nil
	}
	if tooLong {
		return &Error{Line: start, Err: fmt.Errorf("%w: INSERT в таблицу %s, предел %d байт", ErrLineTooLong, name, r.lim.Line)}
	}
	names, rows, err := parseInsert(stmt, r.lex.std)
	if err != nil {
		return &Error{Line: start, Err: fmt.Errorf("INSERT в таблицу %s: %v", name, err)}
	}
	if names == nil {
		names = r.creates[name]
	}
	if len(names) == 0 {
		return &Error{Line: start, Err: fmt.Errorf("у INSERT в таблицу %s нет списка колонок, а CREATE TABLE до него не найден", name)}
	}
	cols := newColumns(names)
	for _, v := range rows {
		if err := r.countRow(name); err != nil {
			return err
		}
		if len(v.vals) != len(names) {
			return &Error{Line: start, Err: fmt.Errorf("таблица %s: значений %d, а колонок %d", name, len(v.vals), len(names))}
		}
		row := Row{Table: name, Line: start, cols: cols, vals: v.vals, null: v.null}
		if err := checkUTF8(row); err != nil {
			return &Error{Line: start, Err: err}
		}
		r.queue = append(r.queue, row)
	}
	return nil
}

type values struct {
	vals []string
	null []bool
}

// parseInsert разбирает INSERT INTO имя [(колонки)] [OVERRIDING ... VALUE] VALUES (...), (...)
// [ON CONFLICT DO NOTHING]; Колонки nil, если списка нет.
func parseInsert(stmt []byte, std bool) ([]string, []values, error) {
	sc := scanner{s: stmt, std: std}
	_, _ = sc.next()
	_, _ = sc.next()
	if _, _, err := sc.qualified(); err != nil {
		return nil, nil, err
	}
	var names []string
	t, err := sc.next()
	if err == nil && t.kind == tPunct && t.text == "(" {
		if names, err = sc.nameList(); err != nil {
			return nil, nil, err
		}
		t, err = sc.next()
	}
	if err == nil && t.text == "overriding" {
		if err = sc.words("system", "value"); err != nil {
			return nil, nil, err
		}
		t, err = sc.next()
	}
	if err != nil || t.text != "values" {
		return nil, nil, errors.New("нет VALUES")
	}
	var rows []values
	for {
		if t, err = sc.next(); err != nil || t.text != "(" {
			return nil, nil, errors.New("нет скобки перед значениями")
		}
		v, err := sc.valueList()
		if err != nil {
			return nil, nil, err
		}
		rows = append(rows, v)
		if t, err = sc.next(); err != nil || t.text != "," {
			break
		}
	}
	if err == nil && t.text == "on" {
		err = sc.words("conflict", "do", "nothing")
		t, _ = sc.next()
	}
	if end, _ := sc.next(); err != nil || t.text != ";" || end.kind != tEnd {
		return nil, nil, errors.New("лишнее после значений")
	}
	return names, rows, nil
}

// words проверяет, что дальше идут ровно эти слова. После OVERRIDING второе слово может быть и USER.
func (sc *scanner) words(want ...string) error {
	for i, w := range want {
		t, err := sc.next()
		if err != nil || t.kind != tWord || t.text != w && !(i == 0 && w == "system" && t.text == "user") {
			return errors.New("ждали " + w)
		}
	}
	return nil
}

// valueList читает значения до закрывающей скобки: строки, числа, NULL, DEFAULT (как NULL), true и false
// (как "t" и "f", чтобы совпадать с COPY).
func (sc *scanner) valueList() (values, error) {
	var v values
	for {
		t, err := sc.next()
		if err != nil {
			return v, err
		}
		val, null := t.text, false
		switch {
		case t.kind == tString || t.kind == tNumber:
		case t.kind == tWord && (t.text == "null" || t.text == "default"):
			val, null = "", true
		case t.kind == tWord && t.text == "true":
			val = "t"
		case t.kind == tWord && t.text == "false":
			val = "f"
		default:
			return v, errors.New("непонятное значение")
		}
		v.vals = append(v.vals, val)
		v.null = append(v.null, null)
		sep, err := sc.next()
		switch {
		case err != nil || sep.kind != tPunct:
			return v, errors.New("после значения ждали запятую или скобку")
		case sep.text == ")":
			return v, nil
		case sep.text != ",":
			return v, errors.New("после значения ждали запятую или скобку")
		}
	}
}
