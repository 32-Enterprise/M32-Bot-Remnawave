package core

import (
	"archive/zip"
	"bytes"
	"errors"
	"hash/crc32"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

// zipEntry это запись тестового архива: имя, содержимое и режим (0: обычный файл).
type zipEntry struct {
	name string
	body string
	mode fs.FileMode
}

func makeZip(t testing.TB, entries ...zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func file(name, body string) zipEntry { return zipEntry{name: name, body: body} }

// rawZip это архив с одной записью, у которой заголовок задан руками: размер распакованного и способ сжатия.
func rawZip(t testing.TB, method uint16, size uint64, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.CreateRaw(&zip.FileHeader{Name: "index.html", Method: method, CRC32: crc32.ChecksumIEEE(body),
		CompressedSize64: uint64(len(body)), UncompressedSize64: size})
	if err == nil {
		_, err = w.Write(body)
	}
	if err == nil {
		err = zw.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const page = `<!doctype html><html><head><script type="module" src="./assets/app.js"></script></head><body></body></html>`

// Архив проверяется до сохранения: пределы по прочитанным байтам, пути, типы, дубли, корневые ссылки. Служебные
// файлы macOS пропускаются, единственная папка верхнего уровня снимается.
func TestCheckDesignArchive(t *testing.T) {
	many := []zipEntry{file("index.html", page)}
	for i := range DesignMaxFiles {
		many = append(many, file("f/"+strings.Repeat("a", 3)+itoa(int64(i))+".txt", "x"))
	}
	macos := []zipEntry{file("index.html", page)}
	for i := range designMaxEntries {
		macos = append(macos, file("__MACOSX/._"+itoa(int64(i)), ""))
	}
	zeros := strings.Repeat("0", DesignMaxUnpacked+1)
	half := strings.Repeat("0", DesignMaxUnpacked/2+1)
	cases := []struct {
		name   string
		data   []byte
		want   error
		detail string   // кусок подсказки
		files  []string // файлы после проверки
	}{
		{name: "сборка в корне", data: makeZip(t, file("index.html", page), file("assets/app.js", "1"), file("assets/app.css", "body{}")),
			files: []string{"assets/app.css", "assets/app.js", "index.html"}},
		{name: "единственная папка dist", data: makeZip(t, zipEntry{name: "dist/", mode: fs.ModeDir | 0o755}, file("dist/index.html", page),
			file("dist/assets/app.js", "1")), files: []string{"assets/app.js", "index.html"}},
		{name: "служебные macOS", data: makeZip(t, file("index.html", page), file("__MACOSX/._index.html", "x"), file(".DS_Store", "x"),
			file("assets/.DS_Store", "x")), files: []string{"index.html"}},
		{name: "все типы", data: makeZip(t, file("index.html", page), file("a.js", ""), file("a.mjs", ""), file("a.css", ""),
			file("a.json", ""), file("a.svg", ""), file("a.png", ""), file("a.jpg", ""), file("a.webp", ""), file("a.avif", ""),
			file("a.gif", ""), file("a.ico", ""), file("a.woff", ""), file("a.woff2", ""), file("a.txt", ""), file("a.js.map", ""),
			file("B.PNG", "")), files: []string{"B.PNG", "a.avif", "a.css", "a.gif", "a.ico", "a.jpg", "a.js", "a.js.map", "a.json",
			"a.mjs", "a.png", "a.svg", "a.txt", "a.webp", "a.woff", "a.woff2", "index.html"}},

		{name: "больше 5 МБ", data: make([]byte, DesignMaxZip+1), want: ErrDesignTooBig, detail: "5 МБ"},
		{name: "не zip", data: []byte("PK not a zip"), want: ErrDesignBadZip},
		{name: "пустой", data: nil, want: ErrDesignBadZip},
		{name: "файлов больше 300", data: makeZip(t, many...), want: ErrDesignTooBig, detail: "300"},
		{name: "zip-бомба", data: makeZip(t, file("index.html", page), file("big.txt", zeros)), want: ErrDesignTooBig, detail: "20 МБ"},
		{name: "сумма файлов больше 20 МБ", data: makeZip(t, file("index.html", page), file("a.txt", half), file("b.txt", half)),
			want: ErrDesignTooBig, detail: "20 МБ"},
		{name: "заголовок занижает размер", data: rawZip(t, zip.Store, 3, []byte(page)), want: ErrDesignBadZip},
		{name: "неизвестное сжатие", data: rawZip(t, 99, uint64(len(page)), []byte(page)), want: ErrDesignBadZip},
		{name: "записей больше 2000", data: makeZip(t, macos...), want: ErrDesignTooBig, detail: "300"},
		{name: "длинное имя в подсказке", data: makeZip(t, file("index.html", page), file(strings.Repeat("a", 150)+".sh", "")),
			want: ErrDesignBadFile, detail: strings.Repeat("a", 100) + "…»"},
		{name: "непечатный знак в подсказке", data: makeZip(t, file("index.html", page), file("a\x01.js", "")),
			want: ErrDesignBadFile, detail: "«a?.js»"},
		{name: "исполняемый файл", data: makeZip(t, file("index.html", page), file("run.sh", "rm -rf /")), want: ErrDesignBadFile, detail: "«run.sh»"},
		{name: "без расширения", data: makeZip(t, file("index.html", page), file("LICENSE", "")), want: ErrDesignBadFile, detail: "«LICENSE»"},
		{name: "путь с ..", data: makeZip(t, file("index.html", page), file("../evil.js", "")), want: ErrDesignBadFile, detail: ".."},
		{name: "путь с .. внутри", data: makeZip(t, file("index.html", page), file("a/../../evil.js", "")), want: ErrDesignBadFile, detail: ".."},
		{name: "абсолютный путь", data: makeZip(t, file("index.html", page), file("/etc/evil.js", "")), want: ErrDesignBadFile, detail: "абсолютный"},
		{name: "обратная черта", data: makeZip(t, file("index.html", page), file(`a\evil.js`, "")), want: ErrDesignBadFile, detail: "обратная"},
		{name: "диск windows", data: makeZip(t, file("index.html", page), file("C:/evil.js", "")), want: ErrDesignBadFile},
		{name: "пробел в имени", data: makeZip(t, file("index.html", page), file("my file.js", "")), want: ErrDesignBadFile, detail: "без пробелов"},
		{name: "имя с точки", data: makeZip(t, file("index.html", page), file(".env.js", "")), want: ErrDesignBadFile},
		{name: "пустая часть пути", data: makeZip(t, file("index.html", page), file("a//b.js", "")), want: ErrDesignBadFile},
		{name: "длинный путь", data: makeZip(t, file("index.html", page), file(strings.Repeat("a", 200)+".js", "")), want: ErrDesignBadFile, detail: "200"},
		{name: "глубокий путь", data: makeZip(t, file("index.html", page), file(strings.Repeat("a/", 8)+"b.js", "")), want: ErrDesignBadFile, detail: "8"},
		{name: "ссылка", data: makeZip(t, file("index.html", page), zipEntry{name: "link.js", body: "/etc/passwd", mode: fs.ModeSymlink | 0o777}),
			want: ErrDesignBadFile, detail: "ссылка"},
		{name: "дубль без учёта регистра", data: makeZip(t, file("index.html", page), file("App.js", ""), file("app.js", "")),
			want: ErrDesignBadFile, detail: "повторяются"},
		{name: "точный дубль", data: makeZip(t, file("index.html", page), file("app.js", "1"), file("app.js", "2")),
			want: ErrDesignBadFile, detail: "повторяются"},
		{name: "нет index.html", data: makeZip(t, file("main.html", page)), want: ErrDesignNoIndex},
		{name: "index.html глубже одной папки", data: makeZip(t, file("a/b/index.html", page)), want: ErrDesignNoIndex},
		{name: "две папки верхнего уровня", data: makeZip(t, file("a/index.html", page), file("b/x.js", "")), want: ErrDesignNoIndex},
		{name: "сборка Vite с base /", data: makeZip(t, file("index.html", `<script type="module" crossorigin src="/assets/index-Dk.js"></script>`),
			file("assets/index-Dk.js", "")), want: ErrDesignRootLinks, detail: "base: './'"},
		{name: "css с корневым шрифтом", data: makeZip(t, file("index.html", page), file("a.css", `@font-face{src:url(/assets/f.woff2)}`)),
			want: ErrDesignRootLinks, detail: "«a.css»"},
		{name: "ссылка на API", data: makeZip(t, file("index.html", `<form action=/api/app/promo>`)), want: ErrDesignRootLinks, detail: "/api/"},
		{name: "ссылка на кабинет", data: makeZip(t, file("index.html", `<a href='/app/'>`)), want: ErrDesignRootLinks, detail: "/app/"},
		{name: "корневая ссылка в js не в счёт", data: makeZip(t, file("index.html", page), file("a.js", `fetch("/api/app/me")`)),
			files: []string{"a.js", "index.html"}},
		{name: "внешний адрес не в счёт", data: makeZip(t, file("index.html", `<img src="https://cdn.example.com/assets/a.png">`)),
			files: []string{"index.html"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := checkDesignArchive(tc.data)
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("ждали %v, получили %v", tc.want, err)
				}
				if !strings.Contains(err.Error(), tc.detail) {
					t.Fatalf("в подсказке нет %q: %v", tc.detail, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for name := range a.Files {
				got = append(got, name)
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.files) {
				t.Fatalf("файлы %v, ждали %v", got, tc.files)
			}
		})
	}
}
