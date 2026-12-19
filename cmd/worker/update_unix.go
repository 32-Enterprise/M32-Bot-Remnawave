//go:build unix

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
)

// asOwner настраивает запуск бэкапа. Не root: процесс идёт от текущего пользователя. Root: только от владельца папки
// с базой, иначе файлы бэкапа и базы стали бы root-овыми и служба их потеряла бы. Папка root-а или относительный
// путь базы: отказ.
func asOwner(dbPath string) (*syscall.SysProcAttr, error) {
	return ownerAttr(os.Geteuid(), dbPath, dirOwner)
}

// dirOwner отдаёт владельца и группу папки.
func dirOwner(dir string) (uint32, uint32, error) {
	st, err := os.Stat(dir)
	if err != nil {
		return 0, 0, err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, errors.New("владелец папки не определён")
	}
	return sys.Uid, sys.Gid, nil
}

// checkRestoreUser отказывает restore от root, когда папка базы принадлежит пользователю службы: база из бэкапа
// и замок стали бы root-овыми, и служба их не открыла бы.
func checkRestoreUser(dbPath, backupPath string) error {
	return restoreUserProblem(os.Geteuid(), dbPath, backupPath, dirOwner)
}

// restoreUserProblem это правило checkRestoreUser с подставляемой проверкой владельца, чтобы проверять его без root.
// Не root: restore идёт от текущего пользователя. Root и папка root: база и так принадлежит root.
func restoreUserProblem(euid int, dbPath, backupPath string, owner func(dir string) (uid, gid uint32, err error)) error {
	if euid != 0 {
		return nil
	}
	dir := filepath.Dir(dbPath)
	uid, _, err := owner(dir)
	if err != nil {
		return err
	}
	if uid == 0 {
		return nil
	}
	return fmt.Errorf("папка базы %s принадлежит пользователю службы, а restore запущен от root: база стала бы root-овой, "+
		"и служба её не открыла бы. Выполните от пользователя службы: %s", dir, restoreHint(backupPath))
}

// ownerAttr это asOwner с подставляемой проверкой владельца, чтобы проверять правила без root.
func ownerAttr(euid int, dbPath string, owner func(dir string) (uid, gid uint32, err error)) (*syscall.SysProcAttr, error) {
	if euid != 0 {
		return nil, nil
	}
	if !filepath.IsAbs(dbPath) {
		return nil, errors.New("путь к базе (DB_PATH) относительный, а update запущен от root: бэкап создал бы файлы root в папке службы. Задайте абсолютный DB_PATH")
	}
	dir := filepath.Dir(dbPath)
	uid, gid, err := owner(dir)
	if err != nil {
		return nil, err
	}
	if uid == 0 {
		return nil, fmt.Errorf("папка базы %s принадлежит root: бэкап от root создал бы файлы root в папке службы. "+
			"Папка должна принадлежать пользователю службы (chown worker:worker)", dir)
	}
	return &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}, nil
}

// checkBinDir отказывает, если папку с бинарником может изменить не root: кто может писать в папку, тот подменит
// новый бинарник между проверкой суммы и заменой, а потом его запустит root.
func checkBinDir(dir string) error {
	st, err := os.Stat(dir)
	if err != nil {
		return err
	}
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("владелец папки не определён")
	}
	return binDirProblem(dir, st.Mode(), sys.Uid)
}

// binDirProblem это правило checkBinDir без обращения к диску.
func binDirProblem(dir string, mode os.FileMode, uid uint32) error {
	switch {
	case uid != 0:
		return fmt.Errorf("папка %s принадлежит не root: бинарник, которым управляет root, нельзя держать там, куда пишут другие. "+
			"Положите worker в /usr/local/bin (владелец root)", dir)
	case mode.Perm()&0o022 != 0:
		return fmt.Errorf("в папку %s могут писать не только root (права %o): обновление отменено. Выполните chmod go-w %s", dir, mode.Perm(), dir)
	}
	return nil
}

// guardSignals перехватывает сигналы, которые иначе убили бы процесс посреди замены бинарника: Ctrl+C, обрыв ssh,
// SIGTERM и SIGPIPE (запись в закрытый терминал). Возвращает функцию, которая возвращает обычное поведение.
// Перехват действует только на сам update, дочерние systemctl и restore защищает ownGroup.
func guardSignals() func() {
	ch := make(chan os.Signal, 8)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGPIPE)
	return func() { signal.Stop(ch) }
}

// ownGroup запускает дочернюю команду в своей группе процессов. Ctrl+C в терминале и обрыв ssh приходят всей группе
// update, и systemctl или restore в ней умерли бы посреди замены или отката. В своей группе они доходят до конца.
func ownGroup(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}
