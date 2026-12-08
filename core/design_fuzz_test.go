package core

import (
	"strings"
	"testing"
)

// Разбор чужого архива не падает ни на каком входе, а принятый архив держит все пределы: index.html в корне,
// не больше 300 файлов и 20 МБ, каждый путь и тип из разрешённых.
func FuzzDesignArchive(f *testing.F) {
	f.Add(makeZip(f, file("index.html", page), file("assets/app.js", "1")))
	f.Add(makeZip(f, file("dist/index.html", page), file("dist/a.css", "body{}"), file("__MACOSX/._a", "x")))
	f.Add(makeZip(f, file("index.html", page), file("../evil.js", "")))
	f.Add(makeZip(f, file("index.html", `<script src="/assets/a.js">`)))
	f.Add([]byte("PK\x03\x04"))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		a, err := checkDesignArchive(data)
		if err != nil {
			return
		}
		if _, ok := a.Files["index.html"]; !ok || len(a.Files) > DesignMaxFiles || a.Bytes > DesignMaxUnpacked {
			t.Fatalf("принят архив вне пределов: %d файлов, %d байт", len(a.Files), a.Bytes)
		}
		var sum int64
		for name, file := range a.Files {
			if checkDesignPath(name) != nil || strings.HasSuffix(name, "/") || file.Type == "" {
				t.Fatalf("принят файл %q типа %q", name, file.Type)
			}
			sum += int64(len(file.Data))
		}
		if sum != a.Bytes {
			t.Fatalf("сумма файлов %d, в архиве %d", sum, a.Bytes)
		}
	})
}
