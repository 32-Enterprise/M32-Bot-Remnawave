package migrate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/migratetest"
)

func TestFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "import")
	f := Files{Dir: dir, Max: 1 << 20}
	if names, err := f.Names(); err != nil || len(names) != 0 {
		t.Fatalf("каталога ещё нет: %v %v", names, err)
	}
	name, err := f.Save(strings.NewReader(string(migratetest.Remnashop("6ba7b810-9dad-11d1-80b4-00c04fd430c8"))))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, name): 0o600} {
		if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != want {
			t.Fatalf("права %s: %v %v", path, fi.Mode(), err)
		}
	}
	b, err := f.Read(core.MigRemnashop, name)
	if err != nil || b.Source != core.MigRemnashop || len(b.Users) != 2 {
		t.Fatalf("чтение: %+v %v", b, err)
	}
	// Не бэкап: ошибка с пояснением без значений из файла.
	junk, err := f.Save(strings.NewReader("секрет-из-файла\n"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Read(core.MigBedolaga, junk)
	var d interface{ Detail() string }
	if !errors.Is(err, core.ErrBadBackup) || !errors.As(err, &d) || d.Detail() == "" || strings.Contains(d.Detail(), "секрет") {
		t.Fatalf("не бэкап: %v", err)
	}
	if names, _ := f.Names(); len(names) != 2 {
		t.Fatalf("файлы: %v", names)
	}
	if err := f.Remove(junk); err != nil {
		t.Fatal(err)
	}
	if err := f.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err := f.Remove(name); err != nil {
		t.Fatalf("повтор удаления: %v", err)
	}
	if _, err := f.Read(core.MigRemnashop, name); !errors.Is(err, core.ErrBadBackup) || strings.Contains(err.Error(), dir) {
		t.Fatalf("файла нет: %v", err)
	}

	if _, err := f.Save(strings.NewReader(strings.Repeat("x", 1<<20+1))); !errors.Is(err, core.ErrBackupTooBig) {
		t.Fatalf("больше предела: %v", err)
	}
	if names, _ := f.Names(); len(names) != 0 {
		t.Fatalf("файл больше предела остался: %v", names)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Save(strings.NewReader("1")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
		t.Fatalf("права каталога не поправлены: %v", fi.Mode())
	}
	for _, bad := range []string{"", ".", "..", "../w.db", "a/b", `a\b`} {
		if _, err := f.Read(core.MigRemnashop, bad); !errors.Is(err, errName) {
			t.Errorf("чтение %q: %v", bad, err)
		}
		if err := f.Remove(bad); !errors.Is(err, errName) {
			t.Errorf("удаление %q: %v", bad, err)
		}
	}
}

func TestFilesSaveErrors(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (Files{Dir: filepath.Join(file, "import"), Max: 10}).Save(strings.NewReader("1")); err == nil {
		t.Fatal("каталог внутри файла создан")
	}
	if _, err := (Files{Dir: file, Max: 10}).Names(); err == nil {
		t.Fatal("список файлов в файле")
	}
	dir := t.TempDir()
	if _, err := (Files{Dir: dir, Max: 10}).Save(failReader{}); err == nil {
		t.Fatal("ошибка чтения тела не дошла")
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("после ошибки остался файл: %d", len(left))
	}
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("обрыв") }
