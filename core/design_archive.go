package core

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Пределы архива своего дизайна. Размер распакованного считается по прочитанным байтам, а не по заголовкам zip:
// заголовок zip-бомбы врёт.
const (
	DesignMaxZip      = 5 << 20  // архив
	DesignMaxUnpacked = 20 << 20 // распакованные файлы вместе
	DesignMaxFiles    = 300
	designMaxEntries  = 2000 // записей zip вместе с папками и служебными файлами macOS
	designMaxPath     = 200
	designMaxDepth    = 8
)

// designTypes это расширения файлов архива и тип, с которым их отдаёт сервер. Тип ставит сервер, не архив.
var designTypes = map[string]string{
	"html": "text/html; charset=utf-8", "js": "text/javascript; charset=utf-8", "mjs": "text/javascript; charset=utf-8",
	"css": "text/css; charset=utf-8", "json": "application/json", "map": "application/json",
	"txt": "text/plain; charset=utf-8", "svg": "image/svg+xml", "png": "image/png", "jpg": "image/jpeg",
	"webp": "image/webp", "avif": "image/avif", "gif": "image/gif", "ico": "image/x-icon",
	"woff": "font/woff", "woff2": "font/woff2",
}

// DesignArchive это проверенный и распакованный архив: файлы по пути от корня, где лежит index.html.
type DesignArchive struct {
	Files map[string]DesignFile
	Bytes int64 // распакованных байт
}

// DesignFile это файл архива и тип, с которым его отдают.
type DesignFile struct {
	Data []byte
	Type string
}

var (
	// segmentRe это часть пути: латиница, цифры и знаки . _ - ~ @ +, не с точки.
	segmentRe = regexp.MustCompile(`^[A-Za-z0-9_~@+-][A-Za-z0-9._~@+-]*$`)
	// rootLinkRe находит в html и css ссылку на корневые пути Worker: в кавычках, в url(), после = или запятой.
	rootLinkRe = regexp.MustCompile(`["'(=,]\s*/(assets|app|api)/`)
)

// checkDesignArchive проверяет и распаковывает архив дизайна. Отказ идёт ошибкой ядра с подсказкой для владельца.
func checkDesignArchive(data []byte) (*DesignArchive, error) {
	if len(data) > DesignMaxZip {
		return nil, WithDetail(ErrDesignTooBig, "архив больше 5 МБ")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, ErrDesignBadZip
	}
	if len(zr.File) > designMaxEntries {
		return nil, WithDetail(ErrDesignTooBig, "файлов больше 300")
	}
	files := map[string]DesignFile{}
	lower := map[string]string{}
	var total int64
	for _, f := range zr.File {
		if skipDesignEntry(f.Name) {
			continue
		}
		if err := checkDesignPath(f.Name); err != nil {
			return nil, err
		}
		if f.Mode().IsDir() {
			continue
		}
		if len(files) == DesignMaxFiles {
			return nil, WithDetail(ErrDesignTooBig, "файлов больше 300")
		}
		key := strings.ToLower(f.Name)
		if prev, ok := lower[key]; ok {
			return nil, WithDetail(ErrDesignBadFile, "имена повторяются без учёта регистра: "+shown(prev)+" и "+shown(f.Name))
		}
		lower[key] = f.Name
		file, err := designFile(f, DesignMaxUnpacked-total)
		if err != nil {
			return nil, err
		}
		total += int64(len(file.Data))
		files[f.Name] = file
	}
	files = stripTop(files)
	if _, ok := files["index.html"]; !ok {
		return nil, ErrDesignNoIndex
	}
	if err := checkRootLinks(files); err != nil {
		return nil, err
	}
	return &DesignArchive{Files: files, Bytes: total}, nil
}

// skipDesignEntry говорит, что запись служебная: папка __MACOSX и .DS_Store из архива macOS молча пропускаются.
func skipDesignEntry(name string) bool {
	return strings.HasPrefix(name, "__MACOSX/") || path.Base(name) == ".DS_Store"
}

// checkDesignPath проверяет путь записи: относительный, без .., без обратной косой черты, имена латиницей.
func checkDesignPath(name string) error {
	clean := strings.TrimSuffix(name, "/")
	switch {
	case strings.Contains(name, `\`):
		return WithDetail(ErrDesignBadFile, "обратная косая черта в пути: "+shown(name))
	case strings.HasPrefix(name, "/"):
		return WithDetail(ErrDesignBadFile, "абсолютный путь: "+shown(name))
	case len(name) > designMaxPath || strings.Count(clean, "/") >= designMaxDepth:
		return WithDetail(ErrDesignBadFile, "путь длиннее 200 знаков или глубже 8 папок: "+shown(name))
	}
	for _, seg := range strings.Split(clean, "/") {
		if seg == ".." || seg == "." {
			return WithDetail(ErrDesignBadFile, "путь с .. или .: "+shown(name))
		}
		if !segmentRe.MatchString(seg) {
			return WithDetail(ErrDesignBadFile, "имя латиницей, цифрами и знаками . _ - без пробелов и не с точки: "+shown(name))
		}
	}
	return nil
}

// designFile читает файл записи, не больше left байт: читается на байт больше, и лишний байт значит предел.
func designFile(f *zip.File, left int64) (DesignFile, error) {
	mode := f.Mode()
	if mode&fs.ModeSymlink != 0 || !mode.IsRegular() {
		return DesignFile{}, WithDetail(ErrDesignBadFile, "ссылка или особый файл: "+shown(f.Name))
	}
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(f.Name), "."))
	typ, ok := designTypes[ext]
	if !ok {
		return DesignFile{}, WithDetail(ErrDesignBadFile, "тип файла не подходит: "+shown(f.Name)+
			"; можно html, js, mjs, css, json, svg, png, jpg, webp, avif, gif, ico, woff, woff2, txt, map")
	}
	rc, err := f.Open()
	if err != nil {
		return DesignFile{}, ErrDesignBadZip
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, left+1))
	switch {
	case int64(len(data)) > left:
		return DesignFile{}, WithDetail(ErrDesignTooBig, "распакованный архив больше 20 МБ")
	case err != nil:
		return DesignFile{}, ErrDesignBadZip
	}
	return DesignFile{Data: data, Type: typ}, nil
}

// stripTop снимает единственную папку верхнего уровня, если index.html не в корне: так zip папки dist годится как есть.
func stripTop(files map[string]DesignFile) map[string]DesignFile {
	if _, ok := files["index.html"]; ok {
		return files
	}
	top := ""
	for name := range files {
		first, _, found := strings.Cut(name, "/")
		if !found || (top != "" && first != top) {
			return files
		}
		top = first
	}
	out := make(map[string]DesignFile, len(files))
	for name, f := range files {
		out[strings.TrimPrefix(name, top+"/")] = f
	}
	return out
}

// checkRootLinks ищет в html и css ссылки на корневые пути Worker. Под /design/<sha>/ такой путь ведёт не в архив,
// а в файлы кабинета или API: обычно это сборка Vite с base: '/'.
func checkRootLinks(files map[string]DesignFile) error {
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if ext := path.Ext(name); ext != ".html" && ext != ".css" {
			continue
		}
		if m := rootLinkRe.FindSubmatch(files[name].Data); m != nil {
			return WithDetail(ErrDesignRootLinks, shown(name)+" ссылается на корневой путь /"+string(m[1])+
				"/: пути в архиве нужны относительные, в сборке Vite поставьте base: './'")
		}
	}
	return nil
}

// shown показывает имя файла в подсказке: в кавычках-ёлочках, до 100 знаков, непечатные знаки заменены.
func shown(name string) string {
	var b strings.Builder
	n := 0
	for _, r := range name {
		if n == 100 {
			b.WriteString("…")
			break
		}
		if r == utf8.RuneError || !unicode.IsGraphic(r) {
			r = '?'
		}
		b.WriteRune(r)
		n++
	}
	return "«" + b.String() + "»"
}
