package pgdump

import (
	"bytes"
	"io"
	"testing"
)

// Любой ввод даёт строки или понятную ошибку, без паники и без выхода за пределы.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		header + "COPY public.users (id, telegram_id, \"Name\") FROM stdin;\n1\t\\N\tИ\\tван\\x41\\101\n\\.\n",
		"INSERT INTO t (a, b) VALUES (E'\\u0416\\'', NULL), (-1.5e3, true) ON CONFLICT DO NOTHING;\n",
		"INSERT INTO users VALUES ('a\nb');\n",
		"SET standard_conforming_strings = off;\nINSERT INTO t (a) VALUES ('a\\'b');\n",
		"CREATE FUNCTION f() AS $x$\nCOPY t (a) FROM stdin;\n$x$;\nCOPY t (a) FROM stdin;\n\\.\n",
		"COPY t (a) FROM stdin;\nx\n",
	} {
		f.Add([]byte(seed))
	}
	lim := Limits{Bytes: 1 << 16, Line: 1 << 10, Rows: 100}
	f.Fuzz(func(t *testing.T, data []byte) {
		r := NewReader(bytes.NewReader(data), lim, "t", "users")
		for n := 0; ; n++ {
			row, err := r.Next()
			if err != nil {
				if _, again := r.Next(); again != err {
					t.Fatalf("ошибка не повторилась: %v, затем %v", err, again)
				}
				if err != io.EOF && len(err.Error()) > 300 {
					t.Fatalf("ошибка слишком длинная: %d", len(err.Error()))
				}
				return
			}
			if n >= 2*lim.Rows || len(row.vals) != len(row.cols.names) || len(row.null) != len(row.vals) {
				t.Fatalf("строка %d: %d значений, %d колонок", n, len(row.vals), len(row.cols.names))
			}
			if row.Table != "t" && row.Table != "users" {
				t.Fatalf("чужая таблица %q", row.Table)
			}
		}
	})
}
