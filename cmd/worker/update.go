package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/release"
)

// version задаётся при сборке релиза (-X main.version=vX.Y.Z).
var version = "dev"

// releasesURL это адрес релизов проекта на GitHub.
const releasesURL = "https://github.com/32-Enterprise/M32-Bot-Remnawave/releases"

const (
	maxSums   = 1 << 20
	maxSig    = 1 << 10
	maxBinary = 256 << 20
)

var versionTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// updater обновляет бинарник из релиза. Всё внешнее (сеть, бэкап, перезапуск службы) подставляется,
// поэтому порядок шагов и откат проверяются тестами без сервера.
type updater struct {
	BaseURL string // адрес релизов; в тестах фейковый сервер
	Client  *http.Client
	PubKey  []byte // открытый ключ подписи релизов (PEM)
	Arch    string // amd64 или arm64
	BinPath string // путь к бинарнику, который заменяется
	// Current это версия работающего бинарника (vX.Y.Z). Не тег (сборка dev): сравнение версий пропускается.
	Current string
	// AllowDowngrade разрешает поставить версию ниже текущей (флаг --allow-downgrade).
	AllowDowngrade bool
	Out            io.Writer
	Backup         func(ctx context.Context) (string, error)
	Restart        func(ctx context.Context) error
	// Guard вызывается перед заменой бинарника и возвращает функцию, которая снимает защиту. Пока она включена,
	// процесс не умирает от Ctrl+C, обрыва ssh (SIGHUP, SIGPIPE) и SIGTERM: проверка и откат доводятся до конца.
	Guard func() func()
	// CheckDir проверяет папку бинарника до скачивания. nil: без проверки (тесты).
	CheckDir func(dir string) error
	// Health ждёт, пока служба ответит на /healthz. Нет (nil): проверки нет.
	Health func(ctx context.Context) error
	// SchemaVersion отдаёт версию схемы базы. Stop останавливает службу, Restore восстанавливает базу из бэкапа.
	// Нужны для отката: новая версия могла поднять схему базы, а прежняя бинарник её не откроет. Нет (nil): откат только бинарника.
	SchemaVersion func() (int, error)
	Stop          func(ctx context.Context) error
	Restore       func(ctx context.Context, backupPath string) (string, error)
}

// Run обновляет до версии tag ("" значит последняя). Порядок: подпись списка сумм, скачивание и сумма бинарника,
// бэкап, копия прежнего бинарника, атомарная замена, перезапуск. До бэкапа на сервере ничего не меняется.
func (u *updater) Run(ctx context.Context, tag string) error {
	if tag != "" && !versionTag.MatchString(tag) {
		return errors.New("версия задаётся как v1.2.3")
	}
	if u.Arch != "amd64" && u.Arch != "arm64" {
		return fmt.Errorf("архитектура %s не поддерживается, есть amd64 и arm64", u.Arch)
	}
	if u.CheckDir != nil {
		if err := u.CheckDir(filepath.Dir(u.BinPath)); err != nil {
			return err
		}
	}
	if tag == "" {
		var err error
		if tag, err = u.latestTag(ctx); err != nil {
			return err
		}
	}
	base := u.BaseURL + "/download/" + tag + "/"
	name := "worker-linux-" + u.Arch

	sums, err := u.get(ctx, base+"SHA256SUMS", maxSums)
	if err != nil {
		return err
	}
	sig, err := u.get(ctx, base+"SHA256SUMS.sig", maxSig)
	if err != nil {
		return err
	}
	if err := release.Verify(u.PubKey, sums, sig); err != nil {
		return fmt.Errorf("релиз не принят, прежняя версия работает: %w", err)
	}
	// Версия подписана вместе с суммами: старый подписанный релиз под новым тегом не пройдёт.
	signed, err := signedVersion(sums)
	if err != nil {
		return err
	}
	if signed != tag {
		return fmt.Errorf("версия в подписи (%s) не совпадает с запрошенной (%s): релиз подменён или перепутан, прежняя версия работает", signed, tag)
	}
	if versionTag.MatchString(u.Current) && compareVersions(signed, u.Current) < 0 && !u.AllowDowngrade {
		return fmt.Errorf("версия %s ниже установленной %s; если это нужно, добавьте --allow-downgrade", signed, u.Current)
	}
	want, err := sumFor(sums, name)
	if err != nil {
		return err
	}

	newPath := u.BinPath + ".new"
	got, err := u.download(ctx, base+name, newPath)
	if err != nil {
		_ = os.Remove(newPath)
		return err
	}
	defer os.Remove(newPath)
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return errors.New("сумма скачанного файла не совпала с подписанным списком, прежняя версия работает")
	}

	cur, err := fileSum(u.BinPath)
	if err != nil {
		return err
	}
	if cur == want {
		fmt.Fprintln(u.Out, "Уже стоит эта версия, обновлять нечего.")
		return nil
	}

	backupPath, err := u.Backup(ctx)
	if err != nil {
		return fmt.Errorf("бэкап не сделан, обновление остановлено: %w", err)
	}
	fmt.Fprintf(u.Out, "Бэкап готов: %s\n", backupPath)
	return u.swap(ctx, newPath, backupPath)
}

// swap кладёт новый бинарник на место прежнего: прежний копируется рядом, новый встаёт переименованием.
// Потом служба перезапускается и проверяется. Не поднялась: возвращается прежний бинарник.
func (u *updater) swap(ctx context.Context, newPath, backupPath string) error {
	if u.Guard != nil {
		defer u.Guard()()
	}
	oldPath := u.BinPath + ".old"
	if err := copyFile(u.BinPath, oldPath); err != nil {
		return fmt.Errorf("копия прежнего бинарника не сделана, ничего не заменено: %w", err)
	}
	defer os.Remove(oldPath)
	before := u.schema()
	if err := os.Rename(newPath, u.BinPath); err != nil {
		return fmt.Errorf("бинарник не заменён: %w", err)
	}
	if err := u.start(ctx); err != nil {
		return u.rollback(ctx, oldPath, backupPath, before, err)
	}
	fmt.Fprintln(u.Out, "Обновлено, служба отвечает.")
	fmt.Fprintln(u.Out, "Ссылка на админку: sudo -u worker worker admin link (или /admin в боте)")
	return nil
}

// start перезапускает службу и ждёт, пока она ответит.
func (u *updater) start(ctx context.Context) error {
	if err := u.Restart(ctx); err != nil {
		return fmt.Errorf("служба не перезапустилась: %w", err)
	}
	if u.Health == nil {
		return nil
	}
	return u.Health(ctx)
}

// rollback возвращает прежний бинарник и перезапускает службу. Контекст не отменяется, а сигналы на это время
// перехвачены через Guard, поэтому откат идёт до конца, даже если владелец нажал Ctrl+C или оборвался ssh.
func (u *updater) rollback(ctx context.Context, oldPath, backupPath string, before int, cause error) error {
	ctx = context.WithoutCancel(ctx)
	fmt.Fprintf(u.Out, "Новая версия не поднялась: %v\nВозвращаю прежнюю.\n", cause)
	moved := before > 0 && u.Restore != nil && backupPath != "" && u.schema() > before
	if moved && u.Stop != nil {
		if err := u.Stop(ctx); err != nil {
			fmt.Fprintf(u.Out, "Служба не остановилась: %v\n", err)
		}
	}
	if err := os.Rename(oldPath, u.BinPath); err != nil {
		return fmt.Errorf("новая версия не поднялась (%v), а прежний бинарник вернуть не удалось: %w; "+
			"копия лежит в %s", cause, err, oldPath)
	}
	if moved {
		// Новая версия успела поднять схему базы, прежняя бинарник с ней не работает: база возвращается из бэкапа до обновления.
		out, err := u.Restore(ctx, backupPath)
		if out != "" {
			fmt.Fprintln(u.Out, out)
		}
		if err != nil {
			return fmt.Errorf("новая версия не поднялась (%v), прежний бинарник вернул, но схема базы уже новее его, "+
				"а восстановить базу не вышло: %v; остановите службу и выполните: worker restore %s", cause, err, backupPath)
		}
		fmt.Fprintf(u.Out, "Схема базы успела измениться: база восстановлена из бэкапа %s.\n", backupPath)
		fmt.Fprintln(u.Out, "Внимание: записи за время работы новой версии (оплаты, новые абоненты, покупки) в восстановленной базе "+
			"отсутствуют. База новой версии лежит рядом, путь выше. Сверьте оплаты в кассах и в ней, прежде чем её удалять.")
	}
	if err := u.start(ctx); err != nil {
		return fmt.Errorf("новая версия не поднялась (%v), прежнюю вернул, но и она не отвечает: %v; "+
			"смотрите: journalctl -u %s -n 50", cause, err, serviceName)
	}
	return fmt.Errorf("новая версия не поднялась (%v); прежняя версия возвращена и отвечает", cause)
}

// schema отдаёт версию схемы базы, 0 если её не узнать или проверка не подключена.
func (u *updater) schema() int {
	if u.SchemaVersion == nil {
		return 0
	}
	v, err := u.SchemaVersion()
	if err != nil {
		return 0
	}
	return v
}

// latestTag узнаёт тег последнего релиза по перенаправлению /latest. Дальше всё скачивается по этому тегу,
// поэтому выход нового релиза посреди обновления не смешает файлы двух версий. После переименования репо
// GitHub сначала ведёт на /latest нового имени, поэтому идём по перенаправлениям до адреса с тегом.
func (u *updater) latestTag(ctx context.Context) (string, error) {
	const maxHops = 5
	var tag string
	c := *u.Client
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if t := lastSegment(req.URL.Path); versionTag.MatchString(t) {
			tag = t
			return http.ErrUseLastResponse
		}
		if len(via) >= maxHops {
			return http.ErrUseLastResponse
		}
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.BaseURL+"/latest", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("последний релиз: %w", err)
	}
	resp.Body.Close()
	if tag == "" {
		return "", errors.New("не удалось узнать версию последнего релиза, укажите --version v1.2.3")
	}
	return tag, nil
}

func lastSegment(path string) string { return path[strings.LastIndex(path, "/")+1:] }

// signedVersion достаёт из подписанного списка строку "version vX.Y.Z".
func signedVersion(sums []byte) (string, error) {
	for _, line := range bytes.Split(sums, []byte("\n")) {
		if f := strings.Fields(string(line)); len(f) == 2 && f[0] == "version" && versionTag.MatchString(f[1]) {
			return f[1], nil
		}
	}
	return "", errors.New("в подписанном списке нет строки version: релиз собран по старым правилам")
}

// compareVersions сравнивает теги vX.Y.Z: -1, 0, 1.
func compareVersions(a, b string) int {
	pa, pb := strings.Split(a[1:], "."), strings.Split(b[1:], ".")
	for i := range 3 {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// get скачивает небольшой файл целиком, не больше limit байт.
func (u *updater) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	resp, err := u.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("%s: файл больше %d байт", shortName(url), limit)
	}
	return b, nil
}

// download пишет бинарник в новый файл рядом с прежним и возвращает его SHA-256.
func (u *updater) download(ctx context.Context, url, dst string) (string, error) {
	resp, err := u.fetch(ctx, url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	_ = os.Remove(dst)
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxBinary+1))
	if err == nil {
		// Права выставляются на открытом файле, а не по пути: между созданием и chmod путь не подменить.
		err = f.Chmod(0o755)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if n > maxBinary {
		return "", errors.New("бинарник больше допустимого размера")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (u *updater) fetch(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := u.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", shortName(url), err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: сервер релизов ответил %d", shortName(url), resp.StatusCode)
	}
	return resp, nil
}

func shortName(url string) string { return url[strings.LastIndex(url, "/")+1:] }

// sumFor достаёт сумму файла name из списка в формате sha256sum.
func sumFor(sums []byte, name string) (string, error) {
	for _, line := range bytes.Split(sums, []byte("\n")) {
		f := strings.Fields(string(line))
		if len(f) == 2 && f[1] == name && len(f[0]) == 64 {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("в подписанном списке нет %s", name)
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// copyFile копирует бинарник. Права 755 ставятся на открытом файле, как в download: umask процесса (077) их не
// урезает, а копию прежнего бинарника откат возвращает на место, и её запускает служба от пользователя worker.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	_ = os.Remove(dst)
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Chmod(0o755)
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
