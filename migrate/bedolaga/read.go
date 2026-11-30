package bedolaga

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/pgdump"
)

// Options задаёт пределы чтения бэкапа. Ноль в поле значит предел по умолчанию.
type Options struct {
	Archive Limits        // распаковка архива; File ещё и предел старого JSON и копии database.sqlite
	Dump    pgdump.Limits // database.sql; Rows ещё и предел строк таблицы в JSON и SQLite
	TempDir string        // куда класть копию database.sqlite, пусто: системный каталог
}

var ErrFormat = errors.New("файл не бэкап Bedolaga: ждали tar.gz, tar, database.sql, JSON, JSON.gz или SQLite")

// Вид файла по содержимому.
type kind int

const (
	kindArchive kind = iota
	kindJSON
	kindSQL
	kindSQLite
)

// ReadFile читает бэкап Bedolaga любого вида: архив backup_*.tar.gz или .tar (внутри database.sql, database.json
// или database.sqlite), старый одиночный JSON (.json или .json.gz), дамп pg_dump plain или файл SQLite. Вид
// определяется по содержимому, а не по имени.
func ReadFile(path string, opt Options) (core.MigBundle, error) {
	opt = opt.withDefaults()
	f, err := os.Open(path)
	if err != nil {
		return core.MigBundle{}, fmt.Errorf("бэкап: %w", err)
	}
	defer f.Close()
	k, gz, err := sniff(f)
	if err != nil {
		return core.MigBundle{}, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return core.MigBundle{}, fmt.Errorf("бэкап: %w", err)
	}
	bl := newBuilder()
	switch k {
	case kindArchive:
		err = readArchive(f, opt, bl)
	case kindJSON:
		var src io.Reader = f
		if gz {
			zr, zerr := gzip.NewReader(f)
			if zerr != nil {
				return core.MigBundle{}, fmt.Errorf("%w: %v", ErrBroken, zerr)
			}
			defer zr.Close()
			src = zr
		}
		err = readJSON(&capped{r: src, left: opt.Archive.File, what: "JSON"}, opt.Dump.Rows, bl)
	case kindSQL:
		err = readSQL(f, opt.Dump, bl)
	case kindSQLite:
		err = readSQLiteCopy(f, opt, bl)
	}
	if err != nil {
		return core.MigBundle{}, err
	}
	return bl.finish()
}

func (o Options) withDefaults() Options {
	if o.Archive.File <= 0 {
		o.Archive.File = DefaultLimits.File
	}
	if o.Archive.Total <= 0 {
		o.Archive.Total = DefaultLimits.Total
	}
	if o.Dump.Rows <= 0 {
		o.Dump.Rows = pgdump.Default.Rows
	}
	return o
}

// sniff смотрит начало файла (и начало распакованного, если это gzip) и говорит, что это.
func sniff(r io.Reader) (k kind, gz bool, err error) {
	br := bufio.NewReader(r)
	head, _ := br.Peek(512)
	if len(head) >= 2 && head[0] == 0x1f && head[1] == 0x8b {
		zr, zerr := gzip.NewReader(br)
		if zerr != nil {
			return 0, true, fmt.Errorf("%w: %v", ErrBroken, zerr)
		}
		defer zr.Close()
		head, _ = bufio.NewReader(zr).Peek(512)
		switch {
		case isTar(head):
			return kindArchive, true, nil
		case isJSON(head):
			return kindJSON, true, nil
		}
		return 0, true, ErrFormat
	}
	switch {
	case isTar(head):
		return kindArchive, false, nil
	case bytes.HasPrefix(head, []byte("SQLite format 3\x00")):
		return kindSQLite, false, nil
	case isJSON(head):
		return kindJSON, false, nil
	case len(head) > 0:
		return kindSQL, false, nil
	}
	return 0, false, ErrFormat
}

func isTar(head []byte) bool {
	return len(head) >= 262 && bytes.Equal(head[257:262], []byte("ustar"))
}

func isJSON(head []byte) bool {
	head = bytes.TrimLeft(bytes.TrimPrefix(head, []byte("\xef\xbb\xbf")), " \t\r\n")
	return len(head) > 0 && head[0] == '{'
}

// readArchive читает базу из архива. Файл базы в нём ровно один.
func readArchive(r io.Reader, opt Options, bl *builder) error {
	dbs := 0
	var tmp string
	defer func() {
		if tmp != "" {
			_ = os.Remove(tmp)
		}
	}()
	err := Each(r, opt.Archive, func(name string, body io.Reader) error {
		if name == MetaFile {
			return nil
		}
		if dbs++; dbs > 1 {
			return errors.New("в архиве больше одной базы: ждали один из database.sql, database.json, database.sqlite")
		}
		switch name {
		case SQLFile:
			return readSQL(body, opt.Dump, bl)
		case JSONFile:
			return readJSON(body, opt.Dump.Rows, bl)
		}
		var err error
		tmp, err = SaveTemp(opt.TempDir, body, opt.Archive.File)
		return err
	})
	switch {
	case err != nil:
		return err
	case dbs == 0:
		return errors.New("в архиве нет базы: ждали database.sql, database.json или database.sqlite")
	case tmp != "":
		return readSQLite(tmp, opt.Dump.Rows, bl)
	}
	return nil
}

// readSQLiteCopy читает отдельный файл SQLite через свою копию: исходный файл может быть живой базой бота.
func readSQLiteCopy(r io.Reader, opt Options, bl *builder) error {
	tmp, err := SaveTemp(opt.TempDir, r, opt.Archive.File)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return readSQLite(tmp, opt.Dump.Rows, bl)
}
