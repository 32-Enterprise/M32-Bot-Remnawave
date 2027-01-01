package install

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// inTerminal делает вид, что вывод идёт в терминал с цветом: так установщик включает цвет и анимацию.
const inTerminal = `is_tty() { return 0; }; unset NO_COLOR; TERM=xterm-256color; COLORTERM=; ANIM=1; ui_init
`

const esc = "\x1b["

// Без терминала вывод чистый: ни кодов цвета, ни крутилок.
func TestUIPlainWithoutTerminal(t *testing.T) {
	out, err := bash(t, nil, `card "Сервер"; crow имя m32; cend; ok готово; warn осторожно; bad плохо; hint подсказка
steps 2; step "Релиз"; banner "M32 РАБОТАЕТ"; f() { :; }; task "делаю|сделано" f`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(out, esc) || strings.Contains(out, "\r") {
		t.Fatalf("в чистом выводе коды терминала:\n%q", out)
	}
	for _, want := range []string{"╭─ Сервер", "│ имя", "✓ готово", "! осторожно", "✗ плохо", "1/2  Релиз", "[ M32 РАБОТАЕТ ]", "✓ сделано"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
}

// В терминале цвет есть; NO_COLOR, TERM=dumb и --no-anim его убирают.
func TestUIColorSwitches(t *testing.T) {
	out, err := bash(t, nil, inTerminal+`ok цвет`)
	if err != nil || !strings.Contains(out, esc) {
		t.Fatalf("в терминале нет цвета: %v\n%q", err, out)
	}
	for name, script := range map[string]string{
		"NO_COLOR":  `NO_COLOR=1; ui_init; ok без`,
		"TERM=dumb": `TERM=dumb; ui_init; ok без`,
		"--no-anim": `main --no-anim --help`,
	} {
		out, err := bash(t, nil, inTerminal+script)
		if err != nil {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		if strings.Contains(out, esc) {
			t.Errorf("%s: остался цвет:\n%q", name, out)
		}
	}
}

// Справка называет все ключи и в терминале идёт с заставкой M32.
func TestHelp(t *testing.T) {
	out, err := bash(t, nil, inTerminal+`main --help`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"--answers ФАЙЛ", "--answers-example", "--version v1.2.3", "--update-binary", "--allow-downgrade", "--no-anim", "M32-Bot-Remnawave", "███╗"} {
		if !strings.Contains(out, want) {
			t.Errorf("в справке нет %q", want)
		}
	}
}

// В терминале длинная строка переносится по словам под ширину, в чистом выводе остаётся одной строкой.
func TestUIWrap(t *testing.T) {
	long := strings.Repeat("слово ", 20)
	out, err := bash(t, []string{"COLUMNS=40"}, inTerminal+`ok "`+long+`"; card К; cnote "`+long+`"; cend`)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out, "\n") {
		if n := len([]rune(stripANSI(line))); n > 40 {
			t.Errorf("строка шире 40: %d %q", n, stripANSI(line))
		}
	}
	plain, _ := bash(t, []string{"COLUMNS=40"}, `ok "`+long+`"`)
	if strings.Count(strings.TrimSpace(plain), "\n") != 0 {
		t.Errorf("в чистом выводе строка разрезана:\n%s", plain)
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Секрет в терминале виден точками, Backspace стирает символ, на экране нет самого ответа.
func TestSecretMaskedInTerminal(t *testing.T) {
	out, err := ask(t, []string{"ab\x7fcd"}, inTerminal+`read_answer "Токен: " secret; echo "GOT=$ANSWER"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "GOT=acd") {
		t.Errorf("Backspace не стёр символ:\n%q", out)
	}
	if strings.Count(out, "•") != 4 || strings.Contains(out, "ab") {
		t.Errorf("ввод не спрятан за точками:\n%q", out)
	}
}

// Ввод в терминале оборвался посреди секрета: остановка, а не пустой ответ.
func TestSecretEOFInTerminal(t *testing.T) {
	tty := filepath.Join(t.TempDir(), "tty")
	_ = os.WriteFile(tty, []byte("abc"), 0o600)
	out, err := bash(t, []string{"WORKER_INSTALL_TTY=" + tty}, inTerminal+`open_input; read_answer "Токен: " secret; echo "GOT=$ANSWER"`)
	if err == nil || !strings.Contains(out, "ввод оборвался") || strings.Contains(out, "GOT=") {
		t.Fatalf("обрыв ввода принят: %v\n%s", err, out)
	}
}

// Вопросы нумерованы, а после ответа видно, что проверено: имя бота, адрес домена, версия панели.
func TestAskAllShowsWhatWasChecked(t *testing.T) {
	out, err := ask(t, []string{goodToken, "42", "bot.example.com", "https://panel.example.com", "goodpanel"},
		`panel_status() { printf '200\n2.3.1\n'; }; ask_all`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"[1/4] Токен бота", "[4/4] Панель Remnawave", "@workerbot",
		"bot.example.com смотрит на этот сервер (203.0.113.5)", "Remnawave 2.3.1 отвечает, токен принят"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
}

// Панель ответила, а токен не принят: адрес верный, спрашивается только токен.
func TestAskPanelReasksOnlyToken(t *testing.T) {
	out, err := ask(t, []string{goodToken, "42", "bot.example.com", "https://panel.example.com", "wrong", "goodpanel"},
		`ask_all; echo "RESULT $PANEL_URL"`)
	if err != nil || !strings.Contains(out, "RESULT https://panel.example.com") {
		t.Fatalf("после неверного токена спрошен не токен: %v\n%s", err, out)
	}
}

// Панель не ответила, а ссылки входа нет (Enter): адрес и токен спрашиваются заново.
func TestAskPanelEmptyGateAsksAddressAgain(t *testing.T) {
	out, err := ask(t, []string{goodToken, "42", "bot.example.com",
		"https://gated.example.com", "goodpanel", "", // ворот нет: адрес заново
		"https://panel.example.com", "goodpanel"}, `ask_all; echo "RESULT $PANEL_URL|$PANEL_COOKIE"`)
	if err != nil || !strings.Contains(out, "RESULT https://panel.example.com|") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Версия панели берётся из ответа, а что-то кроме версии на экран не попадает.
func TestPanelStatusVersion(t *testing.T) {
	cases := map[string]string{
		`{"response":{"version":"2.3.1","build":{"version":"x"}}}`: "200\n2.3.1\n",
		`{"response":{"version": "3.0.0-rc.1"}}`:                   "200\n3.0.0-rc.1\n",
		`{"response":{"version":"<b>1"}}`:                          "200\n\n",
		`не json`:                                                  "200\n\n",
	}
	for body, want := range cases {
		out, err := bash(t, nil, `curl() { cat >/dev/null; printf '%s\n200' '`+body+`'; }; panel_status https://p tok`)
		if err != nil || out != want {
			t.Errorf("%s: %q (%v), ждали %q", body, out, err, want)
		}
	}
}

// Имя бота из ответа Telegram печатается, только если похоже на имя бота.
func TestTgGetMeName(t *testing.T) {
	out, err := bash(t, nil, `curl() { cat >/dev/null; printf '{"ok":true,"result":{"username":"m32_bot"}}'; }; tg_get_me tok`)
	if err != nil || out != "m32_bot" {
		t.Errorf("имя %q (%v)", out, err)
	}
	if out, err := bash(t, nil, `curl() { cat >/dev/null; printf '{"ok":true,"result":{"username":"bad name"}}'; }; tg_get_me tok`); err == nil {
		t.Errorf("странное имя принято: %q", out)
	}
}

func TestPortOwner(t *testing.T) {
	listing := `ss() { printf '%s\n' 'LISTEN 0 511 0.0.0.0:443 0.0.0.0:* users:(("nginx",pid=10,fd=6))' 'LISTEN 0 511 [::]:8080 [::]:*'; }; `
	for port, want := range map[string]string{"443": "nginx", "80": "", "8080": "занят"} {
		out, err := bash(t, nil, listing+"port_owner "+port)
		if err != nil || out != want {
			t.Errorf("порт %s: %q (%v), ждали %q", port, out, err, want)
		}
	}
}

// task ставит переменные в этой же оболочке и возвращает код команды.
func TestTask(t *testing.T) {
	out, err := bash(t, nil, `f() { X=1; }; task "делаю|сделано" f; echo "X=$X"; g() { return 3; }; task "ещё" g || echo "RC=$?"`)
	if err != nil || !strings.Contains(out, "X=1") || !strings.Contains(out, "✓ сделано") || !strings.Contains(out, "RC=3") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Остановка: карточка с тем, что случилось и что сделать; до установки сервер не тронут, после неё повтор продолжит.
func TestDieCard(t *testing.T) {
	out, err := bash(t, nil, `die "что случилось" "что сделать" "строка журнала"`)
	if err == nil {
		t.Fatal("die не остановил")
	}
	for _, want := range []string{"✗  Остановился", "что случилось", "› что сделать", "строка журнала", "На сервере ничего не изменено"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	out, _ = bash(t, nil, `STAGE=install; die "служба не ответила"`)
	if !strings.Contains(out, "продолжит с этого места") {
		t.Errorf("после начала установки нет подсказки про повтор:\n%s", out)
	}
}

// Команда упала без своей проверки: установка не обрывается молча, карточка называет шаг и код.
func TestUnexpectedFailureCard(t *testing.T) {
	out, err := bash(t, nil, `trap on_exit EXIT; STEP_NAME="Установка"; false`)
	if err == nil || !strings.Contains(out, "Шаг «Установка» прервался с кодом 1") {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, _ := bash(t, nil, `trap on_exit EXIT; die "своя причина"`); strings.Count(out, "Остановился") != 1 {
		t.Errorf("после die вторая карточка:\n%s", out)
	}
}

// Итог говорит ровно, что делать дальше и в каком порядке: бот, админка, чем войти, первая настройка. Ссылки стоят
// своей строкой целиком, чтобы их скопировать.
func TestFinale(t *testing.T) {
	env := filepath.Join(t.TempDir(), "env")
	_ = os.WriteFile(env, []byte("OWNER_TG_ID=42\n"), 0o600)
	vars := `have_sudo() { return 0; }; ENV_FILE=` + env + `; BOT_USERNAME=m32_bot; DOMAIN=bot.example.com
ADMIN_URL=https://bot.example.com/admin/g/` + strings.Repeat("a", 60) + `
`
	out, err := bash(t, []string{"COLUMNS=60"}, inTerminal+vars+`HTTPS_DONE=1; PASSWORD_FROM=now; finale`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out = stripANSI(out)
	pos := -1
	for _, want := range []string{"M32 РАБОТАЕТ", "Что дальше", "1. Откройте своего бота", "  │    https://t.me/m32_bot\n", "2. Откройте админку",
		"  │    https://bot.example.com/admin/g/" + strings.Repeat("a", 60) + "\n", "3. Войдите: Telegram ID 42 и пароль, который вы сейчас",
		"4. Пройдите первую настройку", "Пригодится", "https://bot.example.com/app", "sudo worker update", "docs/install.md"} {
		i := strings.Index(out, want)
		if i < pos || i < 0 {
			t.Fatalf("нет %q или не на своём месте\n%s", want, out)
		}
		pos = i
	}
	for _, bad := range []string{"Настройте https", "Удалите файл", "Сохраните ключ", "Пароля нет"} {
		if strings.Contains(out, bad) {
			t.Errorf("лишнее %q\n%s", bad, out)
		}
	}

	// Без https первым делом он, без пароля сказано, как его задать, без ссылки показана команда.
	out, _ = bash(t, nil, vars+`HTTPS_DONE=0; ADMIN_URL=""; finale`)
	for _, want := range []string{"ОСТАЛСЯ HTTPS", "1. Настройте https", "sudo -u worker worker admin link", "Пароля нет или забыли его",
		"   sudo -u worker worker admin password"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
}

// Продукт для владельца везде M32: в строках установщика и в описании службы нет другого имени. Имя службы
// и бинарника worker не меняется.
func TestOneProductName(t *testing.T) {
	unitFile, err := os.ReadFile("worker.service")
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"install.sh": scriptText(t), "worker.service": string(unitFile)} {
		if strings.Contains(text, "Worker") {
			t.Errorf("в %s есть «Worker»: владелец видит M32", name)
		}
	}
	if got := unit(t)["Description"]; len(got) != 1 || !strings.HasPrefix(got[0], "M32: ") {
		t.Errorf("описание службы %q", got)
	}
}

// Ссылка на админку из worker admin link попадает в итог.
func TestRunInstallShowsAdminLink(t *testing.T) {
	stubs, _ := resumeStubs(t)
	out, err := bash(t, nil, stubs+`runuser() { case "$*" in *"admin link"*) printf 'Ссылка на админку:\nhttps://bot.example.com/admin/g/s3cr3t\n' ;; esac; }
run_install 0 /бинарник`)
	if err != nil || !strings.Contains(out, "  │    https://bot.example.com/admin/g/s3cr3t\n") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Паспорт сервера: что занято на 80 и 443 и стоит ли уже M32.
func TestPassport(t *testing.T) {
	out, err := bash(t, nil, `SRV_HOST=m32; SRV_OS="Ubuntu 24.04"; SRV_ARCH=x86_64; SRV_CPU=2; SRV_RAM=1.9; SRV_DISK=30
SRV_IP=203.0.113.5; SRV_P80=""; SRV_P443=nginx; DONE_FILE=/нет; ENV_FILE=/нет; passport`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"m32 · Ubuntu 24.04", "ядер 2", "203.0.113.5", "80: свободен, 443: nginx", "не установлен"} {
		if !strings.Contains(out, want) {
			t.Errorf("в паспорте нет %q\n%s", want, out)
		}
	}
}

// Остановка внутри долгого дела: в терминале крутилка стёрта и курсор возвращён, в журнал дела коды терминала
// не попадают (раньше курсор оставался спрятанным, а в карточке была пустая строка журнала).
func TestDieInsideTaskRestoresCursor(t *testing.T) {
	logf := filepath.Join(t.TempDir(), "log")
	out, err := bash(t, nil, inTerminal+`LOG=`+logf+`; exec 7>&2; DIE_FD=7; exec 8>&1; OUT_FD=8
f() { echo "строка дела"; die "сломалось"; }
task "делаю|сделано" f`)
	if err == nil {
		t.Fatal("die не остановил")
	}
	hide, show := strings.LastIndex(out, esc+"?25l"), strings.LastIndex(out, esc+"?25h")
	if show < hide {
		t.Errorf("курсор остался спрятанным:\n%q", out)
	}
	if b, _ := os.ReadFile(logf); strings.Contains(string(b), "\x1b") {
		t.Errorf("в журнал дела попали коды терминала: %q", b)
	}
	if !strings.Contains(out, "строка дела") {
		t.Errorf("в карточке нет хвоста журнала:\n%s", out)
	}
}

// Команды в подсказках работают и там, где sudo нет (свежий Debian, вход root): без sudo root запускает сам,
// от пользователя worker через runuser. Где sudo есть, подсказки прежние.
func TestHintsWithoutSudo(t *testing.T) {
	vars := `BOT_USERNAME=m32_bot; DOMAIN=bot.example.com; ADMIN_URL=; HTTPS_DONE=1; `
	out, err := bash(t, nil, vars+`have_sudo() { return 1; }; finale; already_installed; usage`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(out, "sudo") {
		t.Errorf("без sudo в подсказках sudo:\n%s", out)
	}
	for _, want := range []string{"worker update", "runuser -u worker -- worker admin link", "runuser -u worker -- worker backup",
		"| bash -s -- --version v1.2.3"} {
		if !strings.Contains(out, want) {
			t.Errorf("без sudo нет %q\n%s", want, out)
		}
	}
	out, _ = bash(t, nil, vars+`have_sudo() { return 0; }; finale; already_installed`)
	for _, want := range []string{"sudo worker update", "sudo -u worker worker admin link", "sudo -u worker worker backup"} {
		if !strings.Contains(out, want) {
			t.Errorf("с sudo нет %q\n%s", want, out)
		}
	}
}

// Ctrl-C посреди вопроса: ловушка срабатывает внутри IFS= read, IFS там пустой. Карточка «Прервано» всё равно
// переносится по словам (раньше выходила одной длинной строкой).
func TestWrapWithEmptyIFS(t *testing.T) {
	long := strings.Repeat("слово ", 20)
	out, err := bash(t, []string{"COLUMNS=40"}, inTerminal+`IFS=; ok "`+long+`"; card К; cnote "`+long+`"; cend`)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(out, "\n") {
		if n := len([]rune(stripANSI(line))); n > 40 {
			t.Errorf("при пустом IFS строка шире 40: %d %q", n, stripANSI(line))
		}
	}
}

// rerun запускает main в терминале шириной 80 на сервере, где M32 уже установлен: паспорт, шаг 1 и карточка
// «M32 уже установлен». Система как в проверке на свежем Debian 12.
func rerun(t *testing.T, extra string) string {
	t.Helper()
	etc := t.TempDir()
	osr := filepath.Join(etc, "os-release")
	_ = os.WriteFile(osr, []byte("PRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\nID=debian\nVERSION_ID=\"12\"\n"), 0o600)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\n"), 0o600)
	_ = os.WriteFile(filepath.Join(etc, ".install-done"), nil, 0o600)
	_ = os.WriteFile(filepath.Join(etc, "worker"), []byte("#!/bin/sh\n"), 0o755)
	_ = os.WriteFile(filepath.Join(etc, "worker.service"), nil, 0o600)
	out, err := bash(t, []string{"COLUMNS=80"}, inTerminal+`OS_RELEASE=`+osr+`; ENV_FILE=`+etc+`/env; DONE_FILE=`+etc+`/.install-done
BIN=`+etc+`/worker; UNIT_FILE=`+etc+`/worker.service; CADDYFILE=`+etc+`/Caddyfile; sleep() { :; }
openssl_version() { echo "OpenSSL 3.0.20 1 Sep 2026 (Library: OpenSSL 3.0.20 1 Sep 2026)"; }
id() { if [ "${1:-}" = -u ] && [ $# -eq 1 ]; then echo 0; else command id "$@"; fi; }
check_tools() { :; }; machine() { echo x86_64; }; hostname() { echo vps-d12; }; nproc() { echo 1; }
server_ips() { echo 203.0.113.5; }; port_owner() { :; }; caddy_present() { return 1; }
installed_version() { echo v0.1.7; }; have_sudo() { return 1; }
`+extra+`
main`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return stripANSI(out)
}

// Строка итога проверки сервера на Debian 12 помещается в одну строку при ширине 80: раньше хвост «подпись релиза
// проверю» переносил на следующую строку одно слово.
func TestServerCheckLineFits(t *testing.T) {
	out := rerun(t, "")
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		if !strings.Contains(l, "✓ Debian GNU/Linux 12 (bookworm) · amd64 · OpenSSL 3.0.20") {
			continue
		}
		if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
			t.Fatalf("строка проверки сервера перенеслась: %q", lines[i+1])
		}
		return
	}
	t.Fatalf("нет строки проверки сервера:\n%s", out)
}

// Повторный запуск: 80 и 443 слушает Caddy, которого поставил прошлый запуск (в Caddyfile прокси на службу).
// Паспорт называет его нашим и не красит предупреждением. Чужой Caddy и nginx по-прежнему предупреждение.
func TestPassportOwnCaddy(t *testing.T) {
	dir := t.TempDir()
	own := filepath.Join(dir, "own")
	foreign := filepath.Join(dir, "foreign")
	_ = os.WriteFile(own, []byte("bot.example.com {\n\treverse_proxy 127.0.0.1:8080 {\n\t}\n}\n"), 0o600)
	_ = os.WriteFile(foreign, []byte("site.example.com {\n\tfile_server\n}\n"), 0o600)
	warnColor := esc + "38;2;230;162;51m"
	portsLine := func(caddyfile, p80, p443 string) string {
		t.Helper()
		out, err := bash(t, nil, inTerminal+`COLORTERM=truecolor; ui_init; SRV_HOST=m32; SRV_CPU=2; SRV_IP=203.0.113.5; DONE_FILE=/нет; ENV_FILE=/нет; CADDYFILE=`+caddyfile+`
SRV_P80=`+p80+`; SRV_P443=`+p443+`; passport`)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "порты") {
				return l
			}
		}
		t.Fatalf("в паспорте нет строки портов:\n%s", out)
		return ""
	}
	l := portsLine(own, "caddy", "caddy")
	if !strings.Contains(stripANSI(l), "80 и 443  caddy (наш)") && !strings.Contains(stripANSI(l), "80 и 443: caddy (наш)") {
		t.Errorf("свой Caddy не назван нашим: %q", stripANSI(l))
	}
	if strings.Contains(l, warnColor) {
		t.Errorf("свой Caddy покрашен предупреждением: %q", l)
	}
	for name, c := range map[string][3]string{
		"чужой Caddy": {foreign, "caddy", "caddy"},
		"nginx":       {own, "nginx", "nginx"},
		"только 443":  {own, "", "nginx"},
	} {
		l := portsLine(c[0], c[1], c[2])
		if !strings.Contains(l, warnColor) || strings.Contains(l, "наш") {
			t.Errorf("%s: нет предупреждения: %q", name, stripANSI(l))
		}
	}
}

// Совет «Исправьте причину и запустите ту же команду снова» только там, где он подходит. После Ctrl-C причины нет:
// карточка зовёт запустить ту же команду. Ошибка в ключах показывает ключи, а подсказка, которая сама называет
// другую команду (sudo, --allow-downgrade), не спорит с советом повторить ту же.
func TestStopAdviceFits(t *testing.T) {
	const fixCause = "Исправьте причину"
	cases := []struct {
		name, script string
		want         []string
		same         bool // совет «Исправьте причину и запустите ту же команду снова» к месту
	}{
		{"Ctrl-C до установки", `on_int`, []string{"Прервано", "На сервере ничего не изменено", "Запустите ту же команду"}, false},
		{"Ctrl-C в установке", `STAGE=install; on_int`, []string{"Запустите ту же команду, чтобы продолжить", "вопросы не повторятся"}, false},
		{"неизвестный ключ", `main --foo`, []string{"неизвестный ключ --foo", "--update-binary", "--allow-downgrade", "--no-anim", "На сервере ничего не изменено"}, false},
		{"--version без версии", `main --version`, []string{"после --version нужна версия", "--version v1.2.3"}, false},
		{"версия не так", `main --version 1.2`, []string{"версия задаётся как v1.2.3"}, false},
		{"не root", `id() { echo 1000; }; require_root`, []string{"Нужны права root", "sudo bash"}, false},
		{"откат версии", `installed_version() { echo v1.2.0; }; check_not_downgrade v1.1.0 0`, []string{"--allow-downgrade"}, false},
		{"сеть", `die "не скачался файл" "Проверьте, что сервер видит github.com, и запустите снова"`, []string{"На сервере ничего не изменено"}, true},
	}
	for _, c := range cases {
		out, err := bash(t, []string{"WORKER_OS_RELEASE=/нет"}, c.script)
		if err == nil {
			t.Errorf("%s: не остановился:\n%s", c.name, out)
		}
		for _, want := range c.want {
			if !strings.Contains(out, want) {
				t.Errorf("%s: нет %q\n%s", c.name, want, out)
			}
		}
		if got := strings.Contains(out, fixCause); got != c.same {
			t.Errorf("%s: совет «%s» есть=%v, ждали %v\n%s", c.name, fixCause, got, c.same, out)
		}
	}
}

// cardLines: строки карточек (с рейкой │) без кодов цвета.
func cardLines(out string) []string {
	var lines []string
	for _, l := range strings.Split(stripANSI(out), "\n") {
		if strings.HasPrefix(l, "  │") {
			lines = append(lines, l)
		}
	}
	return lines
}

// Перенесённые строки в карточке идут с отступом: строка журнала в карточке остановки продолжается на два пробела
// глубже своего начала, подсказка «› ...» продолжается под текстом, а не под стрелкой.
func TestWrapKeepsIndent(t *testing.T) {
	logf := filepath.Join(t.TempDir(), "log")
	_ = os.WriteFile(logf, []byte("E: Не удалось получить список пакетов Caddy, временная ошибка в имени сервера\n"), 0o600)
	out, _ := bash(t, []string{"COLUMNS=40"}, inTerminal+`TASK_LOG=1; LOG=`+logf+`
die "не скачался список пакетов" "Проверьте, что сервер видит dl.cloudsmith.io, и запустите снова"`)
	lines := cardLines(out)
	var hintAt, logAt int
	for i, l := range lines {
		if n := len([]rune(l)); n > 38 {
			t.Errorf("строка шире карточки: %d %q", n, l)
		}
		if strings.Contains(l, "› Проверьте") {
			hintAt = i
		}
		if strings.Contains(l, "E: Не удалось") {
			logAt = i
		}
	}
	if hintAt == 0 || logAt == 0 {
		t.Fatalf("нет подсказки или строки журнала:\n%s", stripANSI(out))
	}
	if !strings.HasPrefix(lines[logAt], "  │   E: Не удалось") || !strings.HasPrefix(lines[logAt+1], "  │     ") {
		t.Errorf("строка журнала перенеслась без отступа:\n%s\n%s", lines[logAt], lines[logAt+1])
	}
	if !strings.HasPrefix(lines[hintAt+1], "  │   ") || strings.HasPrefix(lines[hintAt+1], "  │    ") {
		t.Errorf("подсказка продолжается не под текстом: %q", lines[hintAt+1])
	}
}

// Карточка про nginx: команда certbot своей строкой с отступом и при длинном домене переносится внутри карточки.
func TestProxyHintFits(t *testing.T) {
	for _, cols := range []int{80, 40} {
		out, err := bash(t, []string{"COLUMNS=" + strconv.Itoa(cols)}, inTerminal+`DOMAIN=147-90-107-125.sslip.io
print_proxy_hint "Порт 80 или 443 уже занят: скорее всего, панелью или nginx."`)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		lines := cardLines(out)
		found := false
		for i, l := range lines {
			if n := len([]rune(l)); n > cols-2 {
				t.Errorf("%d колонок: строка шире карточки: %d %q", cols, n, l)
			}
			if strings.HasPrefix(l, "  │   certbot --nginx") {
				found = true
				if cols == 40 && !strings.HasPrefix(lines[i+1], "  │     147-90-107-125.sslip.io") {
					t.Errorf("certbot перенёсся без отступа: %q", lines[i+1])
				}
			}
		}
		if !found {
			t.Errorf("%d колонок: certbot не своей строкой с отступом:\n%s", cols, stripANSI(out))
		}
	}
}

// Справка при ширине 50: строки ключей переносятся под колонку описания и не вылезают за карточку, команда установки
// стоит одной строкой вне карточки, чтобы её можно было скопировать целиком.
func TestHelpFitsNarrow(t *testing.T) {
	out, err := bash(t, []string{"COLUMNS=50"}, inTerminal+`have_sudo() { return 0; }; main --help`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	lines := cardLines(out)
	for i, l := range lines {
		if n := len([]rune(l)); n > 48 {
			t.Errorf("строка шире карточки: %d %q", n, l)
		}
		if strings.Contains(l, "--allow-downgrade") && !strings.HasPrefix(lines[i+1], "  │ "+strings.Repeat(" ", 20)) {
			t.Errorf("описание ключа перенеслось не под колонку: %q", lines[i+1])
		}
	}
	cmd := "curl -fsSL https://raw.githubusercontent.com/32-Enterprise/M32-Bot-Remnawave/main/install/install.sh | sudo bash"
	if !strings.Contains(stripANSI(out), "  "+cmd+"\n") {
		t.Errorf("нет команды установки одной строкой:\n%s", stripANSI(out))
	}
}

// Без анимации (--no-anim, NO_COLOR, вывод не в терминал) вывод долгого дела, например строки dpkg от apt, уходит
// в журнал установки, как и в терминале, а на экране только что делаю и что сделано. Остановка внутри дела
// показывает хвост этого журнала.
func TestTaskPlainKeepsOutputInLog(t *testing.T) {
	logf := filepath.Join(t.TempDir(), "log")
	out, err := bash(t, nil, `LOG=`+logf+`; f() { echo "Selecting previously unselected package caddy."; echo "Setting up caddy (2.10.2) ..." >&2; }
task "ставлю Caddy|Caddy поставлен" f`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(out, "Selecting") || strings.Contains(out, "Setting up") || !strings.Contains(out, "✓ Caddy поставлен") {
		t.Errorf("вывод дела попал на экран:\n%s", out)
	}
	if b, _ := os.ReadFile(logf); !strings.Contains(string(b), "Selecting") || !strings.Contains(string(b), "Setting up") {
		t.Errorf("вывода дела нет в журнале: %q", b)
	}
	out, _ = bash(t, nil, `LOG=`+logf+`; exec 7>&2; DIE_FD=7; f() { echo "E: Unable to locate package caddy"; die "apt не поставил Caddy"; }
task "ставлю Caddy|Caddy поставлен" f`)
	if !strings.Contains(out, "последние строки журнала") || !strings.Contains(out, "E: Unable to locate package caddy") {
		t.Errorf("в карточке остановки нет хвоста журнала:\n%s", out)
	}
}
