package bedolaga

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type entry struct {
	name string
	kind byte
	body string
	size int // нулей вместо body
}

func makeTar(t testing.TB, gz bool, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	var w io.Writer = &buf
	var zw *gzip.Writer
	if gz {
		zw = gzip.NewWriter(&buf)
		w = zw
	}
	tw := tar.NewWriter(w)
	for _, e := range entries {
		body := []byte(e.body)
		if e.size > 0 {
			body = make([]byte, e.size)
		}
		h := &tar.Header{Name: e.name, Typeflag: e.kind, Mode: 0o644, Size: int64(len(body))}
		switch e.kind {
		case 0:
			h.Typeflag = tar.TypeReg
		case tar.TypeSymlink, tar.TypeLink:
			h.Linkname, h.Size, body = "/etc/passwd", 0, nil
		case tar.TypeDir, tar.TypeChar, tar.TypeFifo:
			h.Size, body = 0, nil
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if zw != nil {
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// collect отдаёт найденные файлы как «имя=содержимое».
func collect(data []byte, lim Limits) ([]string, error) {
	var got []string
	err := Each(bytes.NewReader(data), lim, func(name string, body io.Reader) error {
		b, err := io.ReadAll(body)
		got = append(got, name+"="+string(b))
		return err
	})
	return got, err
}

var normal = []entry{
	{name: "data", kind: tar.TypeDir},
	{name: "data/state.json", body: "{}"},
	{name: "database.sql", body: "COPY ..."},
	{name: "files/bot.log", body: "лог"},
	{name: "metadata.json", body: `{"format_version": "2.0"}`},
}

func TestEachNormal(t *testing.T) {
	for _, gz := range []bool{true, false} {
		got, err := collect(makeTar(t, gz, normal...), Limits{})
		want := []string{"database.sql=COPY ...", `metadata.json={"format_version": "2.0"}`}
		if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("gzip %v: %v %v", gz, got, err)
		}
	}
	got, err := collect(makeTar(t, true, entry{name: "./database.sqlite", body: "SQLite"}), Limits{})
	if err != nil || len(got) != 1 || got[0] != "database.sqlite=SQLite" {
		t.Fatalf("./ в начале имени: %v %v", got, err)
	}
}

func TestEachRejects(t *testing.T) {
	cases := []struct {
		name    string
		data    func(t *testing.T) []byte
		lim     Limits
		is      error
		message string
	}{
		{name: "бомба: распакованное больше предела", lim: Limits{File: 1 << 20, Total: 1 << 20}, is: ErrTooBig,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data/zeros", size: 3 << 20}) }},
		{name: "нужный файл больше предела", lim: Limits{File: 1 << 10}, is: ErrTooBig, message: "database.sql",
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "database.sql", size: 2 << 10}) }},
		{name: "metadata.json больше мегабайта", is: ErrTooBig, message: "metadata.json",
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "metadata.json", size: 2 << 20}) }},
		{name: "путь ../", is: ErrUnsafe, message: "../database.sql",
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "../database.sql", body: "x"}) }},
		{name: "путь ../ в середине", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data/../../x", body: "x"}) }},
		{name: "путь ..\\", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data\\..\\..\\x", body: "x"}) }},
		{name: "абсолютный путь", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "/etc/cron.d/x", body: "x"}) }},
		{name: "симлинк с нужным именем", is: ErrUnsafe, message: "ссылка",
			data: func(t *testing.T) []byte {
				return makeTar(t, true, entry{name: "database.sqlite", kind: tar.TypeSymlink})
			}},
		{name: "симлинк в data", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data/x", kind: tar.TypeSymlink}) }},
		{name: "жёсткая ссылка", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "database.sql", kind: tar.TypeLink}) }},
		{name: "устройство", is: ErrUnsafe, message: "устройство",
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data/tty", kind: tar.TypeChar}) }},
		{name: "канал", is: ErrUnsafe,
			data: func(t *testing.T) []byte { return makeTar(t, true, entry{name: "data/fifo", kind: tar.TypeFifo}) }},
		{name: "файл дважды", message: "дважды", data: func(t *testing.T) []byte {
			return makeTar(t, true, entry{name: "database.sql", body: "a"}, entry{name: "./database.sql", body: "b"})
		}},
		{name: "не архив", is: ErrNotArchive,
			data: func(*testing.T) []byte { return []byte(strings.Repeat("не архив ", 100)) }},
		{name: "gzip не с tar внутри", is: ErrNotArchive, data: func(*testing.T) []byte {
			var b bytes.Buffer
			zw := gzip.NewWriter(&b)
			_, _ = zw.Write([]byte(strings.Repeat("{}", 600)))
			_ = zw.Close()
			return b.Bytes()
		}},
		{name: "оборванный архив", message: "повреждён", data: func(t *testing.T) []byte {
			b := makeTar(t, true, normal...)
			return b[:len(b)/2]
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := collect(c.data(t), c.lim)
			if err == nil || c.is != nil && !errors.Is(err, c.is) || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("ошибка %v, ждали %v %q", err, c.is, c.message)
			}
		})
	}
}

// Ошибка из обработчика файла возвращается как есть, чтение архива на этом кончается.
func TestEachStopsOnCallbackError(t *testing.T) {
	stop := errors.New("стоп")
	calls := 0
	err := Each(bytes.NewReader(makeTar(t, true, normal...)), Limits{}, func(string, io.Reader) error {
		calls++
		return stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatalf("%v, вызовов %d", err, calls)
	}
}

func TestSaveTemp(t *testing.T) {
	dir := t.TempDir()
	path, err := SaveTemp(dir, strings.NewReader("SQLite format 3"), 100)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "SQLite format 3" {
		t.Fatalf("%q %v", b, err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 || filepath.Dir(path) != dir {
		t.Fatalf("права %v, место %s", st.Mode().Perm(), path)
	}
	if _, err := SaveTemp(dir, strings.NewReader(strings.Repeat("x", 101)), 100); !errors.Is(err, ErrTooBig) {
		t.Fatalf("предел: %v", err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Fatalf("после ошибки остался файл: %d", len(left))
	}
}

// Любой файл даёт нужные файлы в пределах или ошибку, без паники.
func FuzzEach(f *testing.F) {
	f.Add(makeTar(f, true, normal...))
	f.Add(makeTar(f, false, entry{name: "../database.sql", body: "x"}))
	f.Add([]byte("не архив"))
	lim := Limits{File: 1 << 12, Total: 1 << 16}
	f.Fuzz(func(t *testing.T, data []byte) {
		_ = Each(bytes.NewReader(data), lim, func(name string, body io.Reader) error {
			if !wanted(name) {
				t.Fatalf("лишний файл %q", name)
			}
			n, err := io.Copy(io.Discard, body)
			if n > lim.File {
				t.Fatalf("%s: %d байт сверх предела", name, n)
			}
			return err
		})
	})
}
