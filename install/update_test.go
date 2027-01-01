package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/store"
)

// swapServer готовит сервер с установленной «старой» версией и заглушками: install_binary копирует новый файл на
// место старого, systemctl пишет вызовы в файл calls, а служба отвечает, только если на месте бинарник из alive
// (пусто: служба проверяется по-настоящему).
// Команды worker от пользователя службы отвечают по телу runuser.
func swapServer(t *testing.T, alive, runuser string) (script, dir string) {
	t.Helper()
	dir = t.TempDir()
	for name, body := range map[string]string{"worker": "старый", "new": "новый"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	health := ""
	if alive != "" {
		health = `health_ok() { [ "$(cat "$BIN")" = "` + alive + `" ] && [ ! -e ` + dir + `/broken-db ]; }`
	}
	return `BIN=` + dir + `/worker; ENV_FILE=` + dir + `/env; steps 3
install_binary() { cp "$1" "$BIN"; }
systemctl() { echo "$1" >>` + dir + `/calls; }
` + health + `
sleep() { :; }
service_tail() { echo "журнал: $(cat "$BIN")"; }
installed_version() { echo v1.3.0; }
runuser() { ` + runuser + `
}
`, dir
}

const backupOK = `case "$*" in *" backup") echo "Бэкап готов: /b/worker.enc" ;; *) echo "лишняя команда $*"; return 1 ;; esac`

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Новая версия не поднялась (например, откат через смену схемы базы): на место возвращается прежний бинарник, служба
// запускается с ним, а карточка говорит, что бот работает на прежней версии, и показывает журнал новой.
func TestUpdateBinaryKeepsWorkingBinary(t *testing.T) {
	script, dir := swapServer(t, "старый", backupOK)
	out, err := bash(t, nil, script+`replace_binary v1.2.0 `+dir+`/new 1`)
	if err == nil {
		t.Fatalf("неудачная замена выдана за удачную:\n%s", out)
	}
	if got := read(t, dir+"/worker"); got != "старый" {
		t.Errorf("на месте бинарник %q, ждали прежний\n%s", got, out)
	}
	if got := read(t, dir+"/calls"); got != "restart\nstop\nstart\n" {
		t.Errorf("вызовы systemctl: %q", got)
	}
	for _, want := range []string{"v1.2.0 не заработала", "вернул прежнюю версию", "журнал: новый", "/b/worker.enc", "Бот работает на прежней версии"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "ЗАМЕНЁН") || strings.Contains(out, "восстановл") {
		t.Errorf("лишнее в выводе:\n%s", out)
	}
	if _, err := os.Stat(dir + "/worker.old"); err == nil {
		t.Error("копия прежнего бинарника осталась на сервере")
	}
	// Причина в базе: карточка ведёт к разделу про откат вместе с базой.
	script, dir = swapServer(t, "старый", backupOK)
	out, _ = bash(t, nil, script+`service_tail() { echo "миграции: $SCHEMA_NEWER: версия схемы базы 17"; }; replace_binary v1.2.0 `+dir+`/new 1`)
	if !strings.Contains(out, "docs/install.md, раздел «Откат»") {
		t.Errorf("нет пути к откату с базой:\n%s", out)
	}
}

// Новая версия успела сменить схему базы и не поднялась: прежняя такую базу не открывает, поэтому база возвращается
// из бэкапа, сделанного перед заменой, при остановленной службе.
func TestUpdateBinaryRestoresMovedSchema(t *testing.T) {
	script, dir := swapServer(t, "старый", `case "$*" in
  *" restore /b/worker.enc") echo "restore" >>"$CALLS"; rm -f "$BROKEN"; echo "База восстановлена. Прежняя отложена в /d/worker.db.before-restore-1: удалите её." ;;
  *" backup") if [ -e "$BROKEN" ]; then echo "ошибка: база создана более новой версией worker: версия схемы базы 19, эта сборка знает до 17"; return 1; fi
    echo "Бэкап готов: /b/worker.enc" ;;
  *) return 1 ;;
esac`)
	out, err := bash(t, nil, script+`CALLS=`+dir+`/calls; BROKEN=`+dir+`/broken-db
install_binary() { cp "$1" "$BIN"; : >"$BROKEN"; }
replace_binary v1.4.0 `+dir+`/new 0`)
	if err == nil || read(t, dir+"/worker") != "старый" {
		t.Fatalf("прежний бинарник не возвращён: %v\n%s", err, out)
	}
	if got := read(t, dir+"/calls"); got != "restart\nstop\nrestore\nstart\n" {
		t.Errorf("порядок: %q", got)
	}
	for _, want := range []string{"вернул прежнюю версию", "/d/worker.db.before-restore-1", "сверьте оплаты"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
}

// Не отвечает и прежняя: карточка так и говорит, без обещания, что бот работает.
func TestUpdateBinaryNothingWorks(t *testing.T) {
	script, dir := swapServer(t, "никакой", backupOK)
	out, err := bash(t, nil, script+`replace_binary v1.4.0 `+dir+`/new 0`)
	if err == nil || !strings.Contains(out, "она тоже не отвечает") || strings.Contains(out, "Бот работает") ||
		!strings.Contains(out, "журнал: старый") {
		t.Fatalf("%v\n%s", err, out)
	}
	if read(t, dir+"/worker") != "старый" {
		t.Error("прежний бинарник не возвращён")
	}
}

// На сервере стоит сборка старше базы и сделать бэкап не может: замена на новую версию идёт с предупреждением,
// а не упирается в этот бэкап.
func TestUpdateBinaryNotBlockedByNewerSchema(t *testing.T) {
	if !strings.Contains(scriptText(t), store.ErrSchemaNewer.Error()) {
		t.Fatalf("установщик не узнает ошибку %q", store.ErrSchemaNewer)
	}
	script, dir := swapServer(t, "новый", `echo "ошибка: `+store.ErrSchemaNewer.Error()+`: версия схемы базы 17, эта сборка знает до 16"; return 1`)
	out, err := bash(t, nil, script+`replace_binary v1.4.0 `+dir+`/new 0`)
	if err != nil || read(t, dir+"/worker") != "новый" {
		t.Fatalf("новая версия не встала: %v\n%s", err, out)
	}
	if !strings.Contains(out, "без бэкапа") || !strings.Contains(out, "ЗАМЕНЁН") {
		t.Errorf("нет предупреждения или итога:\n%s", out)
	}
	if _, err := os.Stat(dir + "/worker.old"); err == nil {
		t.Error("копия прежнего бинарника осталась на сервере")
	}
}

// Обрыв ssh и Ctrl-C между заменой и проверкой не оставляют сервер с непроверенной версией: откат идёт до конца.
func TestUpdateBinaryIgnoresSignals(t *testing.T) {
	script, dir := swapServer(t, "старый", backupOK)
	out, err := bash(t, nil, script+`trap on_int INT TERM HUP
systemctl() { echo "$1" >>`+dir+`/calls; [ "$1" != restart ] || kill -HUP $$; }
replace_binary v1.2.0 `+dir+`/new 1`)
	if err == nil || strings.Contains(out, "Прервано") || read(t, dir+"/worker") != "старый" {
		t.Fatalf("сигнал оборвал откат: %v\n%s", err, out)
	}
}
