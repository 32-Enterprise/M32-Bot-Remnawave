package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Заглушки шагов установки: каждый записывает своё имя. Файлы установки лежат во временной папке.
func resumeStubs(t *testing.T) (script, etc string) {
	t.Helper()
	etc = t.TempDir()
	return `
ETC_DIR=` + etc + `; ENV_FILE=` + etc + `/env; DONE_FILE=` + etc + `/.install-done
step() { echo "STEP $1" >>` + etc + `/steps.log; }
open_input() { step open_input; }
ask_all() { step ask_all; BOT_USERNAME=bot; DOMAIN=bot.example.com; }
show_key() { step show_key; }
install_binary() { step install_binary; }
setup_user_dirs() { step setup_user_dirs; }
install_unit() { step install_unit; }
write_env() { step write_env; }
systemctl() { step "systemctl $1"; }
wait_health() { step wait_health; }
setup_https() { step setup_https; HTTPS_DONE=1; }
set_owner_password() { step set_owner_password; }
runuser() { step "runuser $*"; }
tg_get_me() { echo botname; }
read_answer() { ANSWER=n; }
`, etc
}

// steps отдаёт журнал шагов вместе с выводом скрипта.
func steps(etc, out string) string {
	b, _ := os.ReadFile(filepath.Join(etc, "steps.log"))
	return out + string(b)
}

func TestRunInstallFresh(t *testing.T) {
	stubs, etc := resumeStubs(t)
	out, err := bash(t, nil, stubs+`run_install 0 /бинарник`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out = steps(etc, out)
	order := []string{"ask_all", "show_key", "install_binary", "setup_user_dirs", "install_unit", "write_env", "systemctl enable", "wait_health", "setup_https", "set_owner_password",
		"runuser -u worker -- env WORKER_ENV_FILE=" + etc + "/env /usr/local/bin/worker admin link"}
	pos := -1
	for _, step := range order {
		i := strings.Index(out, "STEP "+step)
		if i < pos || i < 0 {
			t.Fatalf("шаг %q не на месте:\n%s", step, out)
		}
		pos = i
	}
	if _, err := os.Stat(filepath.Join(etc, ".install-done")); err != nil {
		t.Error("метка завершения не создана")
	}
}

// Оборвалось после write_env: повторный запуск не спрашивает, не пишет настройки заново и доводит остальное.
func TestRunInstallResume(t *testing.T) {
	stubs, etc := resumeStubs(t)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\nBOT_TOKEN=123456789:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw\nSECRET_KEY=старый\n"), 0o640)
	out, err := bash(t, nil, stubs+`run_install 1 /бинарник; echo "DOMAIN=$DOMAIN"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out = steps(etc, out)
	for _, bad := range []string{"STEP ask_all", "STEP show_key", "STEP write_env", "STEP set_owner_password"} {
		if strings.Contains(out, bad) {
			t.Errorf("при продолжении выполнено %q\n%s", bad, out)
		}
	}
	for _, want := range []string{"STEP install_binary", "STEP install_unit", "STEP systemctl enable", "STEP wait_health", "STEP setup_https",
		"DOMAIN=bot.example.com", "admin link"} {
		if !strings.Contains(out, want) {
			t.Errorf("при продолжении нет %q\n%s", want, out)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(etc, "env")); !strings.Contains(string(b), "SECRET_KEY=старый") {
		t.Error("SECRET_KEY перезаписан")
	}
	if _, err := os.Stat(filepath.Join(etc, ".install-done")); err != nil {
		t.Error("метка завершения не создана")
	}
}

// Служба не поднялась: метки нет, значит, следующий запуск продолжит.
func TestRunInstallFailureLeavesNoMarker(t *testing.T) {
	stubs, etc := resumeStubs(t)
	out, err := bash(t, nil, stubs+`wait_health() { return 1; }; run_install 0 /бинарник`)
	if err == nil || !strings.Contains(out, "продолжит с этого места") {
		t.Fatalf("сбой должен останавливать и подсказывать повторный запуск: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(etc, ".install-done")); err == nil {
		t.Error("метка создана после сбоя")
	}
	if strings.Contains(steps(etc, out), "STEP setup_https") {
		t.Error("https настраивался после сбоя службы")
	}
}

// main: есть env и метка, значит, всё сделано; есть env без метки, значит, продолжение.
func TestMainDecidesResume(t *testing.T) {
	s := scriptText(t)
	for _, want := range []string{`[ -e "$DONE_FILE" ]`, "resume=1", `run_install "$resume"`} {
		if !strings.Contains(s, want) {
			t.Errorf("в main нет %q", want)
		}
	}
}

// Ссылка на админку не напечаталась: установка не падает, установщик подсказывает, как получить ссылку позже.
func TestRunInstallAdminLinkFails(t *testing.T) {
	stubs, etc := resumeStubs(t)
	out, err := bash(t, nil, stubs+`have_sudo() { return 0; }; runuser() { return 1; }; run_install 0 /бинарник`)
	if err != nil || !strings.Contains(out, "покажет команда или /admin в боте") || !strings.Contains(out, "   sudo -u worker worker admin link\n") {
		t.Fatalf("без подсказки про ссылку: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(etc, ".install-done")); err != nil {
		t.Error("метка завершения не создана")
	}
}

// --update-binary: служба после замены не отвечает. Установщик не пишет «заменён», а останавливается с хвостом
// журнала службы. Отвечает: итог как раньше.
func TestUpdateBinaryWaitsForService(t *testing.T) {
	stubs := `install_binary() { :; }; systemctl() { echo "systemctl $*"; }; service_tail() { echo "OWNER_TG_ID: нужен числовой"; }
runuser() { echo "Бэкап готов: /var/lib/worker/backups/worker.enc"; }
check_not_downgrade() { :; }; BIN=` + t.TempDir() + `/worker; cp "$(type -P true)" "$BIN"; steps 3; `
	out, err := bash(t, nil, stubs+`wait_health() { return 1; }; replace_binary v1.2.3 /новый 0`)
	if err == nil || strings.Contains(out, "БИНАРНИК ЗАМЕНЁН") || !strings.Contains(out, "v1.2.3 не заработала") ||
		!strings.Contains(out, "OWNER_TG_ID: нужен числовой") {
		t.Fatalf("служба не поднялась, а установщик не остановился: %v\n%s", err, out)
	}
	out, err = bash(t, nil, stubs+`wait_health() { return 0; }; replace_binary v1.2.3 /новый 0`)
	if err != nil || !strings.Contains(out, "БИНАРНИК ЗАМЕНЁН") || !strings.Contains(out, "systemctl restart worker") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Хвост журнала службы в карточке остановки: из строк JSON берутся сообщение и ошибка целиком, по символам, а не
// первые 90 байт (раньше причина «OWNER_TG_ID: нужен числовой...» отрезалась, а кириллица рвалась посреди буквы).
func TestServiceTailReadable(t *testing.T) {
	out, err := bash(t, nil, `journalctl() { printf '%s\n' 'worker.service: Scheduled restart job, restart counter is at 18.' \
'{"time":"2026-12-08T15:29:02.895898464Z","level":"ERROR","msg":"не удалось прочитать настройки","err":"OWNER_TG_ID: нужен числовой Telegram ID владельца"}' \
'{"time":"2026-12-08T15:29:03Z","level":"INFO","msg":"worker запущен","addr":"127.0.0.1:8080"}'; }
service_tail`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"worker.service: Scheduled restart job",
		"не удалось прочитать настройки: OWNER_TG_ID: нужен числовой Telegram ID владельца", "worker запущен"} {
		if !strings.Contains(out, want) {
			t.Errorf("в хвосте нет %q\n%s", want, out)
		}
	}
	if strings.Contains(out, `"time"`) {
		t.Errorf("в хвосте сырой JSON:\n%s", out)
	}
	out, _ = bash(t, nil, `journalctl() { for i in 1 2 3; do echo "{\"time\":\"$i\",\"msg\":\"worker упал\",\"err\":\"порт занят\"}"; done; }; service_tail`)
	if strings.Count(out, "worker упал: порт занят") != 1 {
		t.Errorf("одна и та же ошибка напечатана несколько раз:\n%s", out)
	}
}

// --update-binary перед заменой делает бэкап базы так же, как worker update: установленный бинарник командой
// backup от пользователя worker. Бэкап не удался: бинарник не тронут. В бинарнике нет команды backup: замена
// с предупреждением.
func TestUpdateBinaryBacksUpFirst(t *testing.T) {
	stubs := `install_binary() { echo "STEP install_binary"; }; systemctl() { echo "STEP systemctl $*"; }; wait_health() { :; }
check_not_downgrade() { :; }; BIN=` + t.TempDir() + `/worker; cp "$(type -P true)" "$BIN"; ENV_FILE=/etc/worker/env; steps 3; exec 9>&1
`
	out, err := bash(t, nil, stubs+`runuser() { echo "STEP runuser $*" >&9; echo "Бэкап готов: /var/lib/worker/backups/worker-2026-12-08.enc"; }
replace_binary v1.2.3 /новый 0`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	backup := strings.Index(out, "STEP runuser -u worker -- env WORKER_ENV_FILE=/etc/worker/env")
	swap := strings.Index(out, "STEP install_binary")
	if backup < 0 || swap < 0 || backup > swap || !strings.Contains(out, " backup") {
		t.Fatalf("бэкап не до замены:\n%s", out)
	}
	if strings.Count(out, "/var/lib/worker/backups/worker-2026-12-08.enc") < 1 || !strings.Contains(out, "БИНАРНИК ЗАМЕНЁН") {
		t.Errorf("не видно, где бэкап:\n%s", out)
	}

	out, err = bash(t, nil, stubs+`runuser() { echo '{"time":"2026-12-08T15:29:02Z","level":"ERROR","msg":"не удалось прочитать настройки","err":"OWNER_TG_ID: нужен числовой Telegram ID владельца"}'; return 1; }
replace_binary v1.2.3 /новый 0`)
	if err == nil || strings.Contains(out, "STEP install_binary") || strings.Contains(out, "STEP systemctl") || strings.Contains(out, "ЗАМЕНЁН") {
		t.Fatalf("бэкап не удался, а бинарник заменён: %v\n%s", err, out)
	}
	for _, want := range []string{"бэкап", "не заменён", "не удалось прочитать настройки: OWNER_TG_ID: нужен числовой Telegram ID владельца"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}

	out, err = bash(t, nil, stubs+`runuser() { echo "ошибка: неизвестная команда, есть: rotate, admin password"; return 1; }
replace_binary v1.2.3 /новый 0`)
	if err != nil || !strings.Contains(out, "STEP install_binary") || !strings.Contains(out, "без бэкапа") {
		t.Fatalf("бинарник без команды backup не заменён или нет предупреждения: %v\n%s", err, out)
	}
}
