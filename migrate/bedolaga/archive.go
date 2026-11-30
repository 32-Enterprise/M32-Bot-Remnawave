// Package bedolaga читает бэкап бота Bedolaga для переезда.
package bedolaga

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Файлы бэкапа, которые нужны переезду. Остальное в архиве (data/, files/) пропускается.
const (
	MetaFile   = "metadata.json"
	SQLFile    = "database.sql"
	JSONFile   = "database.json"
	SQLiteFile = "database.sqlite"
)

// maxMeta: metadata.json в бэкапе несколько килобайт.
const maxMeta = 1 << 20

// Limits задаёт пределы распаковки. Ноль в поле значит предел по умолчанию из DefaultLimits.
type Limits struct {
	File  int64 // один нужный файл после распаковки
	Total int64 // всё распакованное из архива, пропущенные файлы тоже: защита от gzip-бомбы
}

var DefaultLimits = Limits{File: 4 << 30, Total: 8 << 30}

var (
	ErrTooBig     = errors.New("распакованный архив больше предела")
	ErrUnsafe     = errors.New("в архиве опасная запись")
	ErrNotArchive = errors.New("файл не tar-архив и не tar.gz")
	ErrBroken     = errors.New("архив повреждён")
)

// Each читает бэкап (tar.gz или tar) потоком и зовёт fn для каждого нужного файла в порядке архива. body отдаёт
// не больше предела. Архив с путём вне каталога (.., абсолютный), ссылкой, устройством или повтором нужного
// файла отвергается целиком. Ошибка fn возвращается как есть.
func Each(r io.Reader, lim Limits, fn func(name string, body io.Reader) error) error {
	if lim.File <= 0 {
		lim.File = DefaultLimits.File
	}
	if lim.Total <= 0 {
		lim.Total = DefaultLimits.Total
	}
	br := bufio.NewReader(r)
	var src io.Reader = br
	if magic, _ := br.Peek(2); len(magic) == 2 && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrNotArchive, err)
		}
		defer zr.Close()
		src = zr
	}
	tr := tar.NewReader(&capped{r: src, left: lim.Total, what: "архив целиком"})
	seen := map[string]bool{}
	for n := 0; ; n++ {
		h, err := tr.Next()
		switch {
		case err == io.EOF && n > 0:
			return nil
		case errors.Is(err, ErrTooBig):
			return err
		case n == 0 && err != nil:
			return fmt.Errorf("%w: %v", ErrNotArchive, err)
		case err != nil:
			return fmt.Errorf("%w: %v", ErrBroken, err)
		}
		name, err := check(h)
		if err != nil {
			return err
		}
		if !wanted(name) {
			continue
		}
		if seen[name] {
			return fmt.Errorf("файл %s встречается в архиве дважды", name)
		}
		seen[name] = true
		limit := lim.File
		if name == MetaFile {
			limit = maxMeta
		}
		if h.Size > limit {
			return fmt.Errorf("%w: %s %d байт, предел %d", ErrTooBig, name, h.Size, limit)
		}
		if err := fn(name, &capped{r: tr, left: limit, what: name}); err != nil {
			return err
		}
	}
}

// check проверяет запись архива и отдаёт имя без «./» в начале.
func check(h *tar.Header) (string, error) {
	name := strings.TrimPrefix(h.Name, "./")
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return "", fmt.Errorf("%w: путь %q выходит из каталога", ErrUnsafe, short(h.Name))
		}
	}
	if strings.HasPrefix(name, "/") || strings.HasPrefix(name, "\\") {
		return "", fmt.Errorf("%w: абсолютный путь %q", ErrUnsafe, short(h.Name))
	}
	switch h.Typeflag {
	case tar.TypeReg, tar.TypeDir, tar.TypeXGlobalHeader:
		return name, nil
	case tar.TypeSymlink, tar.TypeLink:
		return "", fmt.Errorf("%w: ссылка %q", ErrUnsafe, short(h.Name))
	case tar.TypeChar, tar.TypeBlock:
		return "", fmt.Errorf("%w: устройство %q", ErrUnsafe, short(h.Name))
	}
	return "", fmt.Errorf("%w: запись %q вида %q, ждали файл или каталог", ErrUnsafe, short(h.Name), h.Typeflag)
}

func wanted(name string) bool {
	return name == MetaFile || name == SQLFile || name == JSONFile || name == SQLiteFile
}

// short обрезает имя из архива для текста ошибки.
func short(name string) string {
	if r := []rune(name); len(r) > 100 {
		return string(r[:100]) + "…"
	}
	return name
}

// capped отдаёт не больше left байт и отвечает ErrTooBig на попытку прочитать больше. Сбой чтения под ним
// значит битый архив.
type capped struct {
	r    io.Reader
	left int64
	what string
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left <= 0 {
		var one [1]byte
		if n, _ := io.ReadFull(c.r, one[:]); n > 0 {
			return 0, fmt.Errorf("%w: %s", ErrTooBig, c.what)
		}
		return 0, io.EOF
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	if err != nil && err != io.EOF && !errors.Is(err, ErrTooBig) && !errors.Is(err, ErrBroken) {
		err = fmt.Errorf("%w: %v", ErrBroken, err)
	}
	return n, err
}

// SaveTemp пишет body во временный файл в dir (пусто: системный каталог) с правами 0600 и пределом limit байт.
// Удалить файл должен тот, кто позвал. При ошибке файл удаляется сразу.
func SaveTemp(dir string, body io.Reader, limit int64) (path string, err error) {
	f, err := os.CreateTemp(dir, "bedolaga-*.sqlite")
	if err != nil {
		return "", fmt.Errorf("временный файл: %w", err)
	}
	defer func() {
		if cerr := f.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("временный файл: %w", cerr)
		}
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	if _, err := io.Copy(f, &capped{r: body, left: limit, what: "временный файл"}); err != nil {
		return "", err
	}
	return f.Name(), nil
}
