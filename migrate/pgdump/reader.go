// Package pgdump читает данные таблиц из текстового дампа PostgreSQL (pg_dump --format=plain): блоки
// COPY ... FROM stdin и команды INSERT. Отдаются только запрошенные таблицы, остальное пропускается потоком,
// весь файл в памяти не держится. Ошибки называют номер строки, таблицу и колонку, но не значения: в дампе
// бывают пароли и токены.
package pgdump

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Limits задаёт пределы чтения. Ноль в поле значит предел по умолчанию из Default.
type Limits struct {
	Bytes int64 // весь файл
	Line  int   // одна строка COPY, заголовок или команда INSERT нужной таблицы
	Rows  int   // строк одной таблицы во всех её блоках
}

// Default подходит для бэкапа бота с миллионами абонентов.
var Default = Limits{Bytes: 8 << 30, Line: 64 << 20, Rows: 20_000_000}

var (
	ErrTooBig      = errors.New("файл больше предела")
	ErrLineTooLong = errors.New("строка длиннее предела")
	ErrTooManyRows = errors.New("строк в таблице больше предела")
)

// Error говорит, на какой строке дампа чтение остановилось.
type Error struct {
	Line int
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("дамп, строка %d: %v", e.Line, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

// Row это строка таблицы. Значения текстом, как в COPY: булевы "t" и "f", даты и числа как в дампе.
type Row struct {
	Table string // имя таблицы без схемы
	Line  int    // строка дампа, с которой начинается строка таблицы
	cols  *columns
	vals  []string
	null  []bool
}

type columns struct {
	names []string
	index map[string]int
}

// Get отдаёт значение колонки. ok ложно, если значение NULL или такой колонки в дампе нет.
func (r Row) Get(col string) (val string, ok bool) {
	if r.cols == nil {
		return "", false
	}
	i, has := r.cols.index[col]
	if !has || r.null[i] {
		return "", false
	}
	return r.vals[i], true
}

// Has говорит, есть ли колонка в дампе этой таблицы.
func (r Row) Has(col string) bool {
	if r.cols == nil {
		return false
	}
	_, has := r.cols.index[col]
	return has
}

// Columns отдаёт колонки в порядке дампа.
func (r Row) Columns() []string {
	if r.cols == nil {
		return nil
	}
	return slices.Clone(r.cols.names)
}

// Reader читает дамп. Next отдаёт строки по одной, в конце io.EOF.
type Reader struct {
	br      *bufio.Reader
	lim     Limits
	want    map[string]bool
	line    int   // номер последней прочитанной строки
	read    int64 // прочитано байт
	rows    map[string]int
	lex     lexer
	copy    *copyBlock          // открытый блок COPY
	create  *createTable        // открытый CREATE TABLE нужной таблицы
	creates map[string][]string // колонки нужных таблиц из CREATE TABLE
	queue   []Row               // строки из INSERT, ещё не отданные
	err     error
}

// NewReader читает из r только таблицы tables: имя без схемы ("users") или со схемой ("public.users").
func NewReader(r io.Reader, lim Limits, tables ...string) *Reader {
	if lim.Bytes <= 0 {
		lim.Bytes = Default.Bytes
	}
	if lim.Line <= 0 {
		lim.Line = Default.Line
	}
	if lim.Rows <= 0 {
		lim.Rows = Default.Rows
	}
	want := map[string]bool{}
	for _, t := range tables {
		want[t] = true
	}
	return &Reader{br: bufio.NewReaderSize(r, 64<<10), lim: lim, want: want, rows: map[string]int{},
		creates: map[string][]string{}, lex: lexer{std: true}}
}

// Next отдаёт следующую строку нужной таблицы. Конец дампа: io.EOF. Ошибка повторяется на всех следующих вызовах.
func (r *Reader) Next() (Row, error) {
	if r.err != nil {
		return Row{}, r.err
	}
	row, err := r.next()
	if err != nil {
		r.err = err
	}
	return row, err
}

func (r *Reader) next() (Row, error) {
	for {
		if len(r.queue) > 0 {
			row := r.queue[0]
			r.queue = r.queue[1:]
			return row, nil
		}
		if r.copy != nil {
			row, ok, err := r.copyLine()
			if err != nil || ok {
				return row, err
			}
			continue
		}
		line, long, err := r.readLine(r.lex.feed)
		if err == io.EOF {
			if r.lex.open() {
				return Row{}, r.fail("кавычки или тело функции не закрыты до конца файла")
			}
			return Row{}, io.EOF
		}
		if err != nil {
			return Row{}, err
		}
		if err := r.statement(line, long); err != nil {
			return Row{}, err
		}
	}
}

// statement разбирает строку вне данных COPY: начало COPY, INSERT, CREATE TABLE нужной таблицы или настройку строк.
func (r *Reader) statement(line []byte, long bool) error {
	if r.create != nil && r.createLine(line) {
		return nil
	}
	if !r.lex.atStart() {
		return nil
	}
	switch {
	case bytes.HasPrefix(line, []byte("COPY ")):
		return r.openCopy(line, long)
	case bytes.HasPrefix(line, []byte("INSERT INTO ")):
		return r.insert(line, long)
	case bytes.HasPrefix(line, []byte("CREATE TABLE ")) || bytes.HasPrefix(line, []byte("CREATE UNLOGGED TABLE ")):
		return r.openCreate(line, long)
	case bytes.HasPrefix(line, []byte("SET standard_conforming_strings = ")):
		r.lex.std = !bytes.Contains(line, []byte("= off"))
	}
	return nil
}

// wanted говорит, нужна ли таблица: по имени без схемы или со схемой.
func (r *Reader) wanted(schema, name string) bool {
	return r.want[name] || (schema != "" && r.want[schema+"."+name])
}

// countRow считает строку таблицы и проверяет предел.
func (r *Reader) countRow(table string) error {
	r.rows[table]++
	if r.rows[table] > r.lim.Rows {
		return r.fail("%w: таблица %s, предел %d", ErrTooManyRows, table, r.lim.Rows)
	}
	return nil
}

func (r *Reader) fail(format string, args ...any) error {
	return &Error{Line: r.line, Err: fmt.Errorf(format, args...)}
}

// readLine читает строку без перевода строки. Длиннее предела: отдаёт начало строки и long, остаток пропускает.
// scan, если задан, видит все байты строки, и пропущенные тоже.
func (r *Reader) readLine(scan func([]byte)) (line []byte, long bool, err error) {
	var buf []byte
	for {
		chunk, err := r.br.ReadSlice('\n')
		if len(chunk) > 0 {
			r.read += int64(len(chunk))
			if r.read > r.lim.Bytes {
				return nil, false, &Error{Line: r.line + 1, Err: fmt.Errorf("%w: больше %d байт", ErrTooBig, r.lim.Bytes)}
			}
			if scan != nil {
				scan(chunk)
			}
			if room := r.lim.Line + 1 - len(buf); room > 0 {
				buf = append(buf, chunk[:min(room, len(chunk))]...)
			}
		}
		switch {
		case err == bufio.ErrBufferFull:
			continue
		case err == io.EOF && len(buf) == 0:
			return nil, false, io.EOF
		case err != nil && err != io.EOF:
			return nil, false, &Error{Line: r.line + 1, Err: fmt.Errorf("чтение: %w", err)}
		}
		r.line++
		buf = bytes.TrimSuffix(buf, []byte("\n"))
		buf = bytes.TrimSuffix(buf, []byte("\r"))
		if len(buf) > r.lim.Line {
			return buf[:r.lim.Line], true, nil
		}
		return buf, false, nil
	}
}
