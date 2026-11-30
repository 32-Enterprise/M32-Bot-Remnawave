package bedolaga

import (
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/migrate/pgdump"
)

func gzipped(t testing.TB, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(s)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeFile(t testing.TB, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readBytes(t testing.TB, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

const meta = `{"format_version": "2.0", "database": {"type": "postgresql", "format": "sql"}}`

// Все виды бэкапа Bedolaga с одними данными дают один и тот же набор.
func TestReadFormats(t *testing.T) {
	sqlDump, jsonDump := dumpSQL(fixture), dumpJSON(fixture, "orm-1.0")
	sqlite := readBytes(t, dumpSQLite(t, fixture))
	cases := []struct {
		name string
		data []byte
	}{
		{"database.sql в tar.gz", makeTar(t, true, entry{name: MetaFile, body: meta}, entry{name: "data/", kind: '5'},
			entry{name: SQLFile, body: sqlDump}, entry{name: "files/bot.log", body: "лог"})},
		{"database.json в tar.gz", makeTar(t, true, entry{name: "./" + MetaFile, body: meta}, entry{name: JSONFile, body: jsonDump})},
		{"database.sqlite в tar.gz", makeTar(t, true, entry{name: SQLiteFile, body: sqlite}, entry{name: MetaFile, body: meta})},
		{"database.sqlite в tar", makeTar(t, false, entry{name: SQLiteFile, body: sqlite})},
		{"дамп pg_dump без архива", []byte(sqlDump)},
		{"старый JSON", []byte("\xef\xbb\xbf\n" + dumpJSON(fixture, ""))},
		{"старый JSON.gz", gzipped(t, jsonDump)},
		{"файл SQLite", []byte(sqlite)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			got, err := ReadFile(writeFile(t, "backup", c.data), Options{TempDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, wantBundle()) {
				t.Fatalf("набор не тот:\nполучили %+v\nждали    %+v", got, wantBundle())
			}
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Fatalf("временные файлы остались: %d", len(left))
			}
		})
	}
}

func TestReadErrors(t *testing.T) {
	sqlDump, jsonDump := dumpSQL(fixture), dumpJSON(fixture, "orm-1.0")
	sqlite := readBytes(t, dumpSQLite(t, fixture))
	few := Options{Dump: pgdump.Limits{Rows: 3}}
	cases := []struct {
		name string
		data []byte
		opt  Options
		is   error
		text string
	}{
		{"пустой файл", nil, Options{}, ErrFormat, ""},
		{"gzip не архив и не JSON", gzipped(t, "просто текст"), Options{}, ErrFormat, ""},
		{"битый gzip", []byte{0x1f, 0x8b, 1, 2, 3}, Options{}, ErrBroken, ""},
		{"архив без базы", makeTar(t, true, entry{name: MetaFile, body: meta}), Options{}, nil, "в архиве нет базы"},
		{"две базы", makeTar(t, true, entry{name: SQLFile, body: sqlDump}, entry{name: JSONFile, body: jsonDump}), Options{}, nil, "больше одной базы"},
		{"дамп другого бота", []byte("COPY public.customer (id) FROM stdin;\n1\n\\.\n"), Options{}, ErrNoUsers, ""},
		{"JSON без data", []byte(`{"metadata": {}}`), Options{}, errJSON, "нет раздела data"},
		{"JSON строка не объект", []byte(`{"data": {"users": [{"id": 1}, "hash-secret"]}}`), Options{}, errJSON, "строка 2"},
		{"JSON битый", []byte(`{"data": {"users": [{"id": 1, "password_hash": "hash-secret"`), Options{}, errJSON, ""},
		{"JSON таблица не массив", []byte(`{"data": {"users": {"id": 1}}}`), Options{}, errJSON, ""},
		{"JSON больше предела", []byte(jsonDump), Options{Archive: Limits{File: 100}}, ErrTooBig, ""},
		{"строк больше предела в SQL", []byte(sqlDump), few, pgdump.ErrTooManyRows, ""},
		{"строк больше предела в JSON", []byte(jsonDump), few, pgdump.ErrTooManyRows, ""},
		{"строк больше предела в SQLite", []byte(sqlite), few, pgdump.ErrTooManyRows, ""},
		{"SQLite больше предела", []byte(sqlite), Options{Archive: Limits{File: 1024}}, ErrTooBig, ""},
		{"битый SQLite", []byte("SQLite format 3\x00" + strings.Repeat("x", 200)), Options{}, nil, "database.sqlite"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			c.opt.TempDir = dir
			_, err := ReadFile(writeFile(t, "backup", c.data), c.opt)
			if err == nil {
				t.Fatal("ошибки нет")
			}
			if c.is != nil && !errors.Is(err, c.is) {
				t.Fatalf("ошибка %v, ждали %v", err, c.is)
			}
			if !strings.Contains(err.Error(), c.text) || strings.Contains(err.Error(), "secret") {
				t.Fatalf("текст ошибки: %v", err)
			}
			if left, _ := os.ReadDir(dir); len(left) != 0 {
				t.Fatalf("временные файлы остались: %d", len(left))
			}
		})
	}
	if _, err := ReadFile(filepath.Join(t.TempDir(), "нет"), Options{}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("нет файла: %v", err)
	}
}

// Таблица, повторённая в JSON, не обходит предел строк.
func TestReadJSONRowsAcrossRepeats(t *testing.T) {
	row := `{"id": 1, "telegram_id": 5}`
	data := `{"data": {"users": [` + row + `, ` + row + `]}, "data": {"users": [` + row + `, ` + row + `]}}`
	_, err := ReadFile(writeFile(t, "db.json", []byte(data)), Options{Dump: pgdump.Limits{Rows: 3}})
	if !errors.Is(err, pgdump.ErrTooManyRows) {
		t.Fatalf("ждали предел строк, получили %v", err)
	}
}
