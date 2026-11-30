// Package migrate читает бэкап чужого бота в набор core.MigBundle для переезда. Сам переезд делает ядро.
package migrate

import (
	"cmp"
	"errors"
	"fmt"
	"os"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/bedolaga"
	"github.com/32-Enterprise/worker/migrate/pgdump"
	"github.com/32-Enterprise/worker/migrate/remnashop"
)

// Limits задаёт пределы чтения. Ноль в поле значит предел по умолчанию.
type Limits struct {
	File    int64           // сам файл бэкапа, как он лежит на диске; 0 значит DefaultFile
	Archive bedolaga.Limits // распаковка архива Bedolaga, один файл базы и всё вместе
	Dump    pgdump.Limits   // дамп SQL; Rows ещё и предел строк таблицы в JSON и SQLite
	TempDir string          // куда класть временную копию database.sqlite
}

// DefaultFile это предел размера файла бэкапа по умолчанию: 2 ГБ.
const DefaultFile = 2 << 30

var (
	ErrSource     = errors.New("неизвестный бот: ждали bedolaga или remnashop")
	ErrFileTooBig = errors.New("файл бэкапа больше предела")
)

// Read читает бэкап бота source из файла path. Вид бэкапа Bedolaga (архив, JSON, дамп, SQLite) определяется
// по содержимому файла, у remnashop это дамп pg_dump plain.
func Read(source, path string, lim Limits) (core.MigBundle, error) {
	if src := core.MigSource(source); src != core.MigBedolaga && src != core.MigRemnashop {
		return core.MigBundle{}, ErrSource
	}
	if err := checkSize(path, cmp.Or(lim.File, DefaultFile)); err != nil {
		return core.MigBundle{}, err
	}
	switch core.MigSource(source) {
	case core.MigBedolaga:
		return bedolaga.ReadFile(path, bedolaga.Options{Archive: lim.Archive, Dump: lim.Dump, TempDir: lim.TempDir})
	case core.MigRemnashop:
		f, err := os.Open(path)
		if err != nil {
			return core.MigBundle{}, fmt.Errorf("бэкап: %w", err)
		}
		defer f.Close()
		return remnashop.Read(f, lim.Dump)
	}
	return core.MigBundle{}, ErrSource
}

// checkSize не даёт читать файл больше предела: архив может распаковаться в разы больше, а дамп читается целиком.
func checkSize(path string, limit int64) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("бэкап: %w", err)
	}
	if fi.Size() > limit {
		return fmt.Errorf("%w: %d МБ при пределе %d МБ", ErrFileTooBig, fi.Size()>>20, limit>>20)
	}
	return nil
}
