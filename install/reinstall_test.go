package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// installedServer запускает main на сервере, где M32 уже ставили: в папке etc настройки и метка конца установки,
// бинарник и служба на месте или удалены. Проверка сервера, скачивание и проверка релиза заглушены, run_install
// печатает, с каким RESUME его позвали.
func installedServer(t *testing.T, bin, unit bool) string {
	t.Helper()
	etc := t.TempDir()
	osr := filepath.Join(etc, "os-release")
	_ = os.WriteFile(osr, []byte("ID=debian\nVERSION_ID=\"12\"\n"), 0o600)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\nSECRET_KEY=старый\n"), 0o600)
	_ = os.WriteFile(filepath.Join(etc, ".install-done"), nil, 0o600)
	if bin {
		_ = os.WriteFile(filepath.Join(etc, "worker"), []byte("#!/bin/sh\necho v1.2.3\n"), 0o755)
	}
	if unit {
		_ = os.WriteFile(filepath.Join(etc, "worker.service"), []byte("[Unit]\n"), 0o644)
	}
	out, err := bash(t, nil, `OS_RELEASE=`+osr+`; ENV_FILE=`+etc+`/env; DONE_FILE=`+etc+`/.install-done
BIN=`+etc+`/worker; UNIT_FILE=`+etc+`/worker.service; CADDYFILE=`+etc+`/Caddyfile
openssl_version() { echo "OpenSSL 3.0.20 1 Sep 2026"; }
id() { if [ "${1:-}" = -u ] && [ $# -eq 1 ]; then echo 0; else command id "$@"; fi; }
check_tools() { :; }; machine() { echo x86_64; }; hostname() { echo vps-d12; }; nproc() { echo 1; }
server_ips() { :; }; port_owner() { :; }; caddy_present() { return 1; }
latest_tag() { echo v1.2.3; }; download_release() { :; }; verify_release() { :; }
run_install() { echo "RUN_INSTALL $1"; }
main`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return out
}

// Метка конца установки есть, а бинарник или службу удалили, как в разделе «Удаление» docs/install.md: повторный
// запуск ставит их заново с прежними настройками, без вопросов и с прежним SECRET_KEY. Всё на месте: только карточка
// «M32 уже установлен».
func TestMainReinstallsWhenBinaryOrUnitMissing(t *testing.T) {
	for name, c := range map[string]struct{ bin, unit bool }{
		"нет бинарника":          {false, true},
		"нет службы":             {true, false},
		"нет бинарника и службы": {false, false},
	} {
		out := installedServer(t, c.bin, c.unit)
		if !strings.Contains(out, "RUN_INSTALL 1") || strings.Contains(out, "M32 уже установлен") {
			t.Errorf("%s: ждали продолжение установки без вопросов:\n%s", name, out)
		}
		for _, want := range []string{"нет бинарника или службы", "SECRET_KEY не меняется"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: нет %q:\n%s", name, want, out)
			}
		}
	}
	out := installedServer(t, true, true)
	if !strings.Contains(out, "M32 уже установлен") || !strings.Contains(out, "v1.2.3") || strings.Contains(out, "RUN_INSTALL") {
		t.Errorf("всё на месте: ждали только карточку «M32 уже установлен»:\n%s", out)
	}
}

// Установка заново оборвалась на службе: метки конца установки нет, и следующий запуск продолжит с места сбоя,
// как обещает карточка остановки.
func TestRunInstallResumeClearsDoneMarker(t *testing.T) {
	stubs, etc := resumeStubs(t)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\nSECRET_KEY=старый\n"), 0o640)
	_ = os.WriteFile(filepath.Join(etc, ".install-done"), nil, 0o600)
	out, err := bash(t, nil, stubs+`wait_health() { return 1; }; run_install 1 /бинарник`)
	if err == nil || !strings.Contains(out, "продолжит с этого места") {
		t.Fatalf("сбой службы должен останавливать и подсказывать повторный запуск: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(etc, ".install-done")); err == nil {
		t.Error("метка конца установки осталась после сбоя")
	}
}
