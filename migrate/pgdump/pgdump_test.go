package pgdump

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
)

// render записывает строку одной строкой текста: таблица, колонки по порядку, NULL как ∅.
func render(r Row) string {
	var b strings.Builder
	b.WriteString(r.Table + ":")
	for _, c := range r.Columns() {
		b.WriteString(" " + c + "=")
		if v, ok := r.Get(c); ok {
			b.WriteString(strconv.Quote(v))
		} else {
			b.WriteString("∅")
		}
	}
	return b.String()
}

func readAll(dump string, lim Limits, tables ...string) ([]string, error) {
	r := NewReader(strings.NewReader(dump), lim, tables...)
	var got []string
	for {
		row, err := r.Next()
		if err == io.EOF {
			return got, nil
		}
		if err != nil {
			return got, err
		}
		got = append(got, render(row))
	}
}

const header = `--
-- PostgreSQL database dump
--

\restrict abc123

SET statement_timeout = 0;
SET standard_conforming_strings = on;

CREATE TABLE public.users (
    id integer NOT NULL,
    telegram_id bigint,
    "Name" character varying(255),
    CONSTRAINT users_pk PRIMARY KEY (id)
);

CREATE FUNCTION public.f() RETURNS trigger
    LANGUAGE plpgsql
    AS $_$
BEGIN
COPY public.users (id) FROM stdin;
INSERT INTO public.users VALUES (99, 99, 'тело функции');
END;
$_$;

`

func TestCopy(t *testing.T) {
	cases := []struct {
		name, dump string
		tables     []string
		want       []string
		err        string
	}{
		{name: "простые строки и NULL", tables: []string{"users"},
			dump: header + "COPY public.users (id, telegram_id, \"Name\") FROM stdin;\n1\t100\tИван\n2\t\\N\t\n\\.\n",
			want: []string{`users: id="1" telegram_id="100" Name="Иван"`, `users: id="2" telegram_id=∅ Name=""`}},
		{name: "все экранирования", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin;\n\\t\\n\\r\\\\\\b\\f\\v\\101\\7\\x41\\x4g\\q\\N1\n\\.\n",
			want: []string{`t: a="\t\n\r\\\b\f\vA\aA\x04gqN1"`}},
		{name: "таб внутри значения и юникод", tables: []string{"t"},
			dump: "COPY public.t (a, b) FROM stdin;\nтаб\\tвнутри\t😀 \\\\N\n\\.\n",
			want: []string{`t: a="таб\tвнутри" b="😀 \\N"`}},
		{name: "пустые поля", tables: []string{"t"},
			dump: "COPY t (a, b, c) FROM stdin;\n\t\t\n\\.\n",
			want: []string{`t: a="" b="" c=""`}},
		{name: "CRLF", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin;\r\nx\r\n\\.\r\n",
			want: []string{`t: a="x"`}},
		{name: "неизвестные таблицы пропускаются", tables: []string{"t"},
			dump: "COPY other (a) FROM stdin;\nмусор\\\tбез\tправил\\\n\\.\nCOPY t (a) FROM stdin;\nx\n\\.\nCOPY t2 (a) FROM stdin;\ny\n\\.\n",
			want: []string{`t: a="x"`}},
		{name: "таблица по имени со схемой", tables: []string{"public.t"},
			dump: "COPY public.t (a) FROM stdin;\nx\n\\.\nCOPY other.t (a) FROM stdin;\ny\n\\.\n",
			want: []string{`t: a="x"`}},
		{name: "пустой блок", tables: []string{"t"}, dump: "COPY t (a) FROM stdin;\n\\.\n"},
		{name: "обрыв без конца блока", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin;\nx\n", want: []string{`t: a="x"`}, err: "строка 2: блок COPY таблицы t не закрыт"},
		{name: "обрыв чужой таблицы", tables: []string{"t"},
			dump: "COPY other (a) FROM stdin;\nx\n", err: "блок COPY таблицы other не закрыт"},
		{name: "лишнее поле", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin;\nx\ty\n\\.\n", err: "строка 2: таблица t: полей 2, а колонок 1"},
		{name: "не хватает поля", tables: []string{"t"},
			dump: "COPY t (a, b) FROM stdin;\nx\n\\.\n", err: "полей 1, а колонок 2"},
		{name: "не UTF-8", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin;\n\\377\n\\.\n", err: "строка 2: таблица t, колонка a: значение не в UTF-8"},
		{name: "повтор колонки", tables: []string{"t"},
			dump: "COPY t (a, a) FROM stdin;\n\\.\n", err: "строка 1: заголовок COPY таблицы t: колонка a повторяется"},
		{name: "CSV не разбираем", tables: []string{"t"},
			dump: "COPY t (a) FROM stdin WITH (FORMAT csv);\n\\.\n", err: "строка 1: заголовок COPY"},
		{name: "тело функции не путается с данными", tables: []string{"users"}, dump: header},
		{name: "незакрытое тело функции", tables: []string{"t"},
			dump: "CREATE FUNCTION f() AS $$\nCOPY t (a) FROM stdin;\n", err: "кавычки или тело функции не закрыты"},
		{name: "мусор вместо дампа", tables: []string{"t"}, dump: "\x00\x01\xff garbage\n\n\t\\.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := readAll(c.dump, Limits{}, c.tables...)
			if strings.Join(got, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("строки:\n%s\nждали:\n%s", strings.Join(got, "\n"), strings.Join(c.want, "\n"))
			}
			checkErr(t, err, c.err)
		})
	}
}

func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	switch {
	case want == "" && err != nil:
		t.Errorf("ошибка: %v", err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Errorf("ошибка %v, ждали %q", err, want)
	}
}

func TestLimits(t *testing.T) {
	big := "COPY t (a) FROM stdin;\n" + strings.Repeat("x", 100) + "\n\\.\n"
	cases := []struct {
		name, dump string
		lim        Limits
		tables     []string
		is         error
		err        string
	}{
		{name: "длинная строка нужной таблицы", dump: big, lim: Limits{Line: 50}, tables: []string{"t"},
			is: ErrLineTooLong, err: "строка 2"},
		{name: "длинная строка чужой таблицы не мешает", dump: big, lim: Limits{Line: 50}, tables: []string{"x"}},
		{name: "длинная строка вне данных не мешает", lim: Limits{Line: 50}, tables: []string{"t"},
			dump: "-- " + strings.Repeat("комментарий", 30) + "\nCOPY t (a) FROM stdin;\n\\.\n"},
		{name: "длинный заголовок", lim: Limits{Line: 30}, tables: []string{"t"}, is: ErrLineTooLong,
			dump: "COPY t (aaaaaaaaaa, bbbbbbbbbbbb, cccccccccc) FROM stdin;\n\\.\n"},
		{name: "размер файла", dump: big, lim: Limits{Bytes: 60}, tables: []string{"x"}, is: ErrTooBig, err: "строка 2"},
		{name: "строк в таблице", lim: Limits{Rows: 2}, tables: []string{"t"}, is: ErrTooManyRows, err: "строка 4",
			dump: "COPY t (a) FROM stdin;\n1\n2\n3\n\\.\n"},
		{name: "строки считаются по всем блокам таблицы", lim: Limits{Rows: 2}, tables: []string{"t"}, is: ErrTooManyRows,
			dump: "COPY t (a) FROM stdin;\n1\n2\n\\.\nINSERT INTO t (a) VALUES (3);\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := readAll(c.dump, c.lim, c.tables...)
			if c.is == nil {
				checkErr(t, err, "")
				return
			}
			if !errors.Is(err, c.is) {
				t.Fatalf("ошибка %v, ждали %v", err, c.is)
			}
			if c.err != "" {
				checkErr(t, err, c.err)
			}
		})
	}
}

// Ошибка не показывает значения из дампа: в них могут быть пароли и токены.
func TestErrorHidesValues(t *testing.T) {
	_, err := readAll("COPY t (a) FROM stdin;\nсекрет\tещё\n\\.\n", Limits{}, "t")
	if err == nil || strings.Contains(err.Error(), "секрет") {
		t.Fatalf("ошибка %v", err)
	}
	_, err = readAll("INSERT INTO t (a) VALUES ('секрет' 1);\n", Limits{}, "t")
	if err == nil || strings.Contains(err.Error(), "секрет") {
		t.Fatalf("ошибка %v", err)
	}
}

// Ошибка повторяется на следующем вызове, а не продолжает чтение с середины.
func TestErrorSticks(t *testing.T) {
	r := NewReader(strings.NewReader("COPY t (a) FROM stdin;\nx\ty\n1\n\\.\n"), Limits{}, "t")
	_, err1 := r.Next()
	_, err2 := r.Next()
	if err1 == nil || err1 != err2 {
		t.Fatalf("%v, затем %v", err1, err2)
	}
}

func TestRowAccess(t *testing.T) {
	r := NewReader(strings.NewReader("COPY t (a, b) FROM stdin;\n1\t\\N\n\\.\n"), Limits{}, "t")
	row, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if !row.Has("a") || !row.Has("b") || row.Has("c") || row.Line != 2 {
		t.Fatalf("Has или Line: %+v", row)
	}
	if v, ok := row.Get("a"); !ok || v != "1" {
		t.Fatalf("a = %q %v", v, ok)
	}
	if _, ok := row.Get("b"); ok {
		t.Fatal("NULL отдан значением")
	}
	if _, ok := row.Get("c"); ok {
		t.Fatal("нет колонки, а значение есть")
	}
	cols := row.Columns()
	cols[0] = "x"
	if row.Columns()[0] != "a" {
		t.Fatal("Columns отдаёт внутренний срез")
	}
}

func TestZeroRow(t *testing.T) {
	var r Row
	if _, ok := r.Get("a"); ok || r.Has("a") || r.Columns() != nil {
		t.Fatal("пустая строка что-то отдала")
	}
}
