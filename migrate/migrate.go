// Package migrate читает бэкап чужого бота в набор core.MigBundle для переезда. Сам переезд делает ядро.
package migrate

import (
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
	Archive bedolaga.Limits // распаковка архива Bedolaga, один файл базы и всё вместе
	Dump    pgdump.Limits   // дамп SQL; Rows ещё и предел строк таблицы в JSON и SQLite
	TempDir string          // куда класть временную копию database.sqlite
}

var ErrSource = errors.New("неизвестный бот: ждали bedolaga или remnashop")

// Read читает бэкап бота source из файла path. Вид бэкапа Bedolaga (архив, JSON, дамп, SQLite) определяется
// по содержимому файла, у remnashop это дамп pg_dump plain.
func Read(source, path string, lim Limits) (core.MigBundle, error) {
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
