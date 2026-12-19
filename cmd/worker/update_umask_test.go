//go:build unix

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// umask077 ставит процессу umask 077, как main на сервере, и возвращает прежний после теста. Umask общий для всего
// процесса, поэтому тесты с ним идут без t.Parallel.
func umask077(t *testing.T) {
	t.Helper()
	old := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(old) })
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Mode().Perm()
}

// Копия бинарника получает права 755 и под umask 077 процесса.
func TestCopyFileModeUnderUmask077(t *testing.T) {
	src := filepath.Join(t.TempDir(), "worker")
	if err := os.WriteFile(src, []byte(oldBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(src, 0o755); err != nil {
		t.Fatal(err)
	}
	umask077(t)
	dst := src + ".old"
	if err := copyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	if got := perm(t, dst); got != 0o755 {
		t.Errorf("права копии %o, ждали 755", got)
	}
	if content(t, dst) != oldBin {
		t.Error("копия отличается от исходного файла")
	}
}

// Откат под umask 077 процесса возвращает прежний бинарник с правами 755: служба от worker его запускает.
func TestUpdateRollbackKeepsExecModeUnderUmask077(t *testing.T) {
	rel := newReleases(t, "сломанная версия")
	e := newUpdater(t, rel)
	// На сервере бинарник ставится с правами 755 (install -m 0755).
	if err := os.Chmod(e.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	umask077(t)
	e.u.Health = func(context.Context) error {
		if content(t, e.bin) == "сломанная версия" {
			return errors.New("/healthz не ответил")
		}
		return nil
	}
	err := e.u.Run(t.Context(), "")
	if err == nil || !strings.Contains(err.Error(), "прежняя версия возвращена") {
		t.Fatalf("итог: %v", err)
	}
	if content(t, e.bin) != oldBin {
		t.Fatal("прежний бинарник не возвращён")
	}
	if got := perm(t, e.bin); got != 0o755 {
		t.Errorf("права бинарника после отката %o, ждали 755", got)
	}
}
