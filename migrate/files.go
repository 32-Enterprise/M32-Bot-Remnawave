package migrate

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// Files хранит бэкапы, загруженные из админки для переезда, в своём каталоге в данных службы: каталог 0700,
// файлы 0600, читать их может только служба. Реализует core.BotBackups. Сколько файл живёт, решает ядро.
type Files struct {
	Dir string
	Max int64 // предел размера загрузки, он же предел файла при чтении
}

var errName = errors.New("имя файла бэкапа не из хранилища")

// Save пишет бэкап во временный файл. Больше Max: core.ErrBackupTooBig, файл убирается.
func (f Files) Save(r io.Reader) (string, error) {
	if err := os.MkdirAll(f.Dir, 0o700); err != nil {
		return "", err
	}
	// MkdirAll не трогает права каталога, который уже был: данные чужих ботов видит только служба.
	if err := os.Chmod(f.Dir, 0o700); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(f.Dir, "backup-*")
	if err != nil {
		return "", err
	}
	n, err := io.Copy(tmp, io.LimitReader(r, f.Max+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > f.Max {
		err = core.ErrBackupTooBig
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return filepath.Base(tmp.Name()), nil
}

// Read читает сохранённый бэкап бота source. Копия database.sqlite кладётся в тот же каталог.
func (f Files) Read(source core.MigSource, name string) (core.MigBundle, error) {
	path, err := f.path(name)
	if err != nil {
		return core.MigBundle{}, err
	}
	b, err := Read(string(source), path, Limits{File: f.Max, TempDir: f.Dir})
	var pe *fs.PathError
	switch {
	case errors.As(err, &pe):
		// В ошибке файловой системы путь на сервере: владельцу он ни к чему.
		return b, core.ErrBadBackup
	case err != nil:
		// Ошибки разбора бэкапа написаны без значений из файла: их можно показать владельцу.
		return b, core.WithDetail(core.ErrBadBackup, err.Error())
	}
	return b, nil
}

// Remove убирает файл. Файла уже нет: не ошибка.
func (f Files) Remove(name string) error {
	path, err := f.path(name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Names отдаёт все файлы каталога, в том числе брошенные прошлым запуском копии. Каталога нет: пусто.
func (f Files) Names() ([]string, error) {
	list, err := os.ReadDir(f.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range list {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// path принимает только имя файла внутри каталога: ни пути, ни «..».
func (f Files) path(name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || name != filepath.Base(name) {
		return "", errName
	}
	return filepath.Join(f.Dir, name), nil
}
