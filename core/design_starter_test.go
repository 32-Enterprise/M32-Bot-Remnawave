package core

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// starterDir это шаблон своего дизайна: папка design уходит в архив, README и типы лежат рядом для разработчика.
const starterDir = "../examples/design-starter"

// zipDir упаковывает папку, как владелец, который жмёт «Сжать» на папке design.
func zipDir(t *testing.T, dir string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(filepath.Dir(dir), p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDesignStarterPassesArchiveCheck(t *testing.T) {
	a, err := checkDesignArchive(zipDir(t, filepath.Join(starterDir, "design")))
	if err != nil {
		t.Fatalf("шаблон не проходит проверку архива: %v", err)
	}
	for _, name := range []string{"index.html", "app.js", "style.css", "worker-design.iife.js"} {
		if _, ok := a.Files[name]; !ok {
			t.Errorf("в архиве шаблона нет %s", name)
		}
	}
}

// Шаблон выглядит нейтрально и как сделанный человеком: без фиолетово-синих градиентов, градиентного текста,
// размытого стекла, пятен на фоне и эмодзи; в текстах без длинных тире.
func TestDesignStarterLooksPlain(t *testing.T) {
	banned := regexp.MustCompile(`(?i)gradient|backdrop-filter|background-clip:\s*text|blur\(`)
	err := filepath.WalkDir(starterDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, ".iife.js") || strings.HasSuffix(p, ".d.ts") {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		text := string(data)
		if strings.HasSuffix(p, ".css") {
			if m := banned.FindString(text); m != "" {
				t.Errorf("%s: %q", p, m)
			}
		}
		if strings.ContainsRune(text, '\u2014') {
			t.Errorf("%s: длинное тире", p)
		}
		for _, r := range text {
			if r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF) || unicode.Is(unicode.Variation_Selector, r) {
				t.Errorf("%s: эмодзи %q", p, r)
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
