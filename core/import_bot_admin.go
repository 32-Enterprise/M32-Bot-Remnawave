package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"
)

// BotBackups хранит бэкапы чужих ботов, загруженные из админки, и читает их в набор для переезда. Реализует пакет
// migrate: ядро файлы само не открывает. Имя файла выдаёт Save, чужие имена хранилище не принимает.
type BotBackups interface {
	// Save пишет бэкап во временный файл с правами 0600. Больше предела: ErrBackupTooBig, файла не остаётся.
	Save(r io.Reader) (string, error)
	// Read читает сохранённый бэкап бота source. Файл не разобран: ErrBadBackup с пояснением без значений из файла.
	Read(source MigSource, name string) (MigBundle, error)
	// Remove убирает файл. Файла уже нет: не ошибка.
	Remove(name string) error
	// Names это все файлы хранилища, в том числе брошенные прошлым запуском.
	Names() ([]string, error)
}

// MaxBotBackup это предел файла бэкапа, загруженного из админки: 512 МБ. Файл больше переносится командой
// `worker import bot` на сервере, у неё свой предел.
const MaxBotBackup = 512 << 20

// botFileTTL это сколько бэкап ждёт «Да»: срок заявки и запас на то, что заявка заводится чуть позже отметки.
const botFileTTL = confirmTTL + time.Minute

// botImportPayload это заявка на переезд. Владелец видит её в Telegram целиком: бот, файл и сколько в нём записей.
type botImportPayload struct {
	Source MigSource `json:"source"`
	File   string    `json:"file"`
	Users  int       `json:"users"`
	Subs   int       `json:"subs"`
	Promos int       `json:"promos"`
}

// pendingFiles это бэкапы, которые ждут «Да» владельца: имя файла и когда истекает заявка. Только в памяти:
// после перезапуска ожидание пропадает, файл убирает уборка, и владелец загружает бэкап заново.
type pendingFiles struct {
	mu    sync.Mutex
	files map[string]time.Time
}

func (p *pendingFiles) put(name string, expires time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.files == nil {
		p.files = map[string]time.Time{}
	}
	p.files[name] = expires
}

// take забирает файл заявки: дальше им владеет тот, кто взял. Заявка истекла или файла нет: false.
func (p *pendingFiles) take(name string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	exp, ok := p.files[name]
	delete(p.files, name)
	return ok && !now.After(exp)
}

// keep говорит, что файл ещё ждёт «Да», а истёкшие заявки забывает.
func (p *pendingFiles) keep(name string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	exp, ok := p.files[name]
	if ok && now.After(exp) {
		delete(p.files, name)
		ok = false
	}
	return ok
}

// PreviewBotImport это пробный прогон переезда из админки: бэкап из r пишется во временный файл, читается,
// файл сразу убирается, отчёт как у ImportBot без записи. Только владелец. Пока идёт другой прогон или перенос,
// отказывает ErrImportBusy.
func (c *Core) PreviewBotImport(ctx context.Context, actor Actor, source MigSource, r io.Reader) (BotImportReport, error) {
	if err := c.botImportAllowed(ctx, actor, source, "import.bot.preview"); err != nil {
		return BotImportReport{}, err
	}
	if !c.importMu.TryLock() {
		return BotImportReport{}, ErrImportBusy
	}
	defer c.importMu.Unlock()
	name, b, err := c.saveBackup(source, r)
	if name != "" {
		defer c.dropBackup(name)
	}
	if err != nil {
		return BotImportReport{}, err
	}
	return c.ImportBot(ctx, actor, b, false)
}

// RequestBotImport просит владельца подтвердить переезд кнопкой «Да» в Telegram: переносятся деньги. Бэкап из r
// сохраняется и проверяется сразу, битый файл заявки не даёт. Файл ждёт «Да» до истечения заявки, после «Да»
// переезд идёт по нему в фоне той же функцией, что у команды `worker import bot`, и файл убирается. Итог приходит
// владельцу. Только владелец.
func (c *Core) RequestBotImport(ctx context.Context, actor Actor, source MigSource, r io.Reader) (Pending, error) {
	if err := c.botImportAllowed(ctx, actor, source, "import.bot.request"); err != nil {
		return Pending{}, err
	}
	if !c.importMu.TryLock() {
		return Pending{}, ErrImportBusy
	}
	name, b, err := c.saveBackup(source, r)
	if err != nil {
		c.importMu.Unlock()
		if name != "" {
			c.dropBackup(name)
		}
		return Pending{}, err
	}
	// Файл отмечается ждущим до снятия замка: уборка смотрит на отметки только под замком и его не тронет.
	c.botFiles.put(name, c.clock.Now().Add(botFileTTL))
	c.importMu.Unlock()
	id, err := c.requestAction(ctx, actor, "import_bot", botImportPayload{Source: source, File: name,
		Users: len(b.Users), Subs: len(b.Subs), Promos: len(b.Promos)})
	if err != nil && c.botFiles.take(name, c.clock.Now()) {
		c.dropBackup(name)
	}
	return id, err
}

// botImportAllowed проверяет право, бота и то, что хранилище бэкапов подключено.
func (c *Core) botImportAllowed(ctx context.Context, actor Actor, source MigSource, what string) error {
	if _, err := c.readAs(ctx, actor, PermOwner, what); err != nil {
		return err
	}
	if (source != MigBedolaga && source != MigRemnashop) || c.backups == nil {
		return ErrInvalid
	}
	return nil
}

// saveBackup сохраняет бэкап и читает его. Имя отдаётся и при ошибке чтения: файл убирает тот, кто звал.
func (c *Core) saveBackup(source MigSource, r io.Reader) (string, MigBundle, error) {
	name, err := c.backups.Save(r)
	if err != nil {
		return name, MigBundle{}, err
	}
	b, err := c.backups.Read(source, name)
	if err != nil {
		return name, b, backupErr(err)
	}
	return name, b, nil
}

// backupErr оставляет ошибку ядра как есть (ErrBadBackup с пояснением от хранилища), а любую другую ошибку
// чтения показывает владельцу как битый файл.
func backupErr(err error) error {
	var ce *Error
	if errors.As(err, &ce) {
		return err
	}
	return ErrBadBackup
}

func (c *Core) dropBackup(name string) {
	if err := c.backups.Remove(name); err != nil {
		c.log.Error("бэкап переезда не убран", "err", err)
	}
}

// startBotImport начинает переезд после «Да» владельца по сохранённому файлу. Сразу проверяет, что начать можно:
// пока идёт другой перенос или прогон, отказ ErrImportBusy, файла заявки нет, ErrConfirmGone. Сам переезд (чтение
// бэкапа и перенос порциями) идёт в фоне, держит замок до конца и убирает файл.
func (c *Core) startBotImport(_ context.Context, payload []byte) (longWork, error) {
	var p botImportPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, err
	}
	if c.backups == nil {
		return nil, ErrInvalid
	}
	if !c.importMu.TryLock() {
		return nil, ErrImportBusy
	}
	if !c.botFiles.take(p.File, c.clock.Now()) {
		c.importMu.Unlock()
		return nil, ErrConfirmGone
	}
	return func(ctx context.Context) error {
		defer c.importMu.Unlock()
		defer c.dropBackup(p.File)
		b, err := c.backups.Read(p.Source, p.File)
		if err != nil {
			return backupErr(err)
		}
		_, err = c.ImportBot(ctx, c.ownerActor(), b, true)
		return err
	}, nil
}

// CleanBotImports убирает бэкапы переезда, которые больше не ждут «Да»: заявка истекла или отклонена, файл брошен
// прошлым запуском. Пока идёт прогон или перенос, ничего не трогает и ждёт следующего раза. Отдаёт, сколько убрано.
func (c *Core) CleanBotImports(context.Context) (int, error) {
	if c.backups == nil || !c.importMu.TryLock() {
		return 0, nil
	}
	defer c.importMu.Unlock()
	names, err := c.backups.Names()
	if err != nil {
		return 0, err
	}
	now, n := c.clock.Now(), 0
	for _, name := range names {
		if c.botFiles.keep(name, now) {
			continue
		}
		if err := c.backups.Remove(name); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
