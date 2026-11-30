package pgdump

import (
	"strings"
	"testing"
)

func TestInsert(t *testing.T) {
	cases := []struct {
		name, dump string
		tables     []string
		want       []string
		err        string
	}{
		{name: "колонки по именам", tables: []string{"t"},
			dump: "INSERT INTO public.t (b, a) VALUES (1, 'x');\n",
			want: []string{`t: b="1" a="x"`}},
		{name: "колонки из CREATE TABLE", tables: []string{"users"},
			dump: header + "INSERT INTO public.users VALUES (1, 100, 'Иван');\n",
			want: []string{`users: id="1" telegram_id="100" Name="Иван"`}},
		{name: "нет колонок и нет CREATE TABLE", tables: []string{"t"},
			dump: "INSERT INTO t VALUES (1);\n", err: "строка 1: у INSERT в таблицу t нет списка колонок"},
		{name: "несколько строк в одной команде", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES\n\t(1),\n\t(2);\nINSERT INTO t (a) VALUES (3);\n",
			want: []string{`t: a="1"`, `t: a="2"`, `t: a="3"`}},
		{name: "литералы", tables: []string{"t"},
			dump: "INSERT INTO t (a, b, c, d, e, f, g, h) VALUES ('it''s', NULL, true, false, -1.5e3, DEFAULT, B'0101', 'NaN');\n",
			want: []string{`t: a="it's" b=∅ c="t" d="f" e="-1.5e3" f=∅ g="0101" h="NaN"`}},
		{name: "E-строка", tables: []string{"t"},
			dump: `INSERT INTO t (a) VALUES (E'a\nb\t\\\x41\101\u0416\U0001F600\'q''z\q');` + "\n",
			want: []string{`t: a="a\nb\t\\AAЖ😀'q'zq"`}},
		{name: "строка через несколько строк и точка с запятой внутри", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES ('раз;\nдва\n);\nCOPY t (a) FROM stdin;');\n",
			want: []string{`t: a="раз;\nдва\n);\nCOPY t (a) FROM stdin;"`}},
		{name: "чужая команда с хитрой строкой пропускается", tables: []string{"t"},
			dump: "INSERT INTO other VALUES ('x'';\nCOPY t (a) FROM stdin;\n\\.\n', E'\\';\n');\nINSERT INTO t (a) VALUES (1);\n",
			want: []string{`t: a="1"`}},
		{name: "OVERRIDING и ON CONFLICT", tables: []string{"t"},
			dump: "INSERT INTO t (a) OVERRIDING SYSTEM VALUE VALUES (1) ON CONFLICT DO NOTHING;\n",
			want: []string{`t: a="1"`}},
		{name: "standard_conforming_strings off", tables: []string{"t"},
			dump: "SET standard_conforming_strings = off;\nINSERT INTO t (a) VALUES ('a\\nb\\'c');\n",
			want: []string{`t: a="a\nb'c"`}},
		{name: "кавычки в имени", tables: []string{"my t"},
			dump: `INSERT INTO "public"."my t" ("a""b") VALUES (1);` + "\n",
			want: []string{`my t: a"b="1"`}},
		{name: "обрыв команды", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES (1)\n", err: "INSERT в таблицу t не закончен"},
		{name: "незакрытая строка", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES ('x);\n", err: "не закончен"},
		{name: "значений больше колонок", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES (1, 2);\n", err: "строка 1: таблица t: значений 2, а колонок 1"},
		{name: "мусор после значения", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES (1::int);\n", err: "строка 1: INSERT в таблицу t"},
		{name: "мусор после команды", tables: []string{"t"},
			dump: "INSERT INTO t (a) VALUES (1) RETURNING a;\n", err: "строка 1: INSERT в таблицу t"},
		{name: "не UTF-8 в E-строке", tables: []string{"t"},
			dump: `INSERT INTO t (a) VALUES (E'\377');` + "\n", err: "колонка a: значение не в UTF-8"},
		{name: "плохой \\u", tables: []string{"t"},
			dump: `INSERT INTO t (a) VALUES (E'\uD800');` + "\n", err: "INSERT в таблицу t"},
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

// Длинная команда INSERT нужной таблицы упирается в предел строки, чужая пропускается.
func TestInsertLimit(t *testing.T) {
	dump := "INSERT INTO t (a) VALUES ('" + strings.Repeat("x", 200) + "');\n"
	if _, err := readAll(dump, Limits{Line: 100}, "t"); err == nil || !strings.Contains(err.Error(), "длиннее") {
		t.Fatalf("ошибка %v", err)
	}
	if _, err := readAll(dump, Limits{Line: 100}, "x"); err != nil {
		t.Fatal(err)
	}
}
