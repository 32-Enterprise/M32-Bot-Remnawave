package install

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const fullAnswers = `# пояснение

BOT_TOKEN=` + goodToken + `
OWNER_TG_ID=42
DOMAIN=bot.EXAMPLE.com
PANEL_URL=https://panel.example.com/
PANEL_TOKEN=goodpanel
ADMIN_PASSWORD=длинный пароль=1
`

// answersRun это настоящий main на заглушках: сервер чистый, сеть подменена как в ask, изменения сервера идут во
// временную папку dir. tty это ответы человека, пусто: терминала нет.
func answersRun(t *testing.T, body string, tty []string, script string) (out, dir string, err error) {
	t.Helper()
	dir = t.TempDir()
	conf := filepath.Join(dir, "worker.conf")
	if err := os.WriteFile(conf, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ttyFile := "/нет/терминала"
	if tty != nil {
		ttyFile = filepath.Join(dir, "tty")
		_ = os.WriteFile(ttyFile, []byte(strings.Join(tty, "\n")+"\n"), 0o600)
	}
	osr := filepath.Join(dir, "os-release")
	_ = os.WriteFile(osr, []byte("ID=debian\nVERSION_ID=\"12\"\n"), 0o600)
	out, err = bash(t, []string{"WORKER_INSTALL_TTY=" + ttyFile, "WORKER_OS_RELEASE=" + osr, "D=" + dir}, networkStubs+`
ETC_DIR=$D/etc ENV_FILE=$D/etc/env DONE_FILE=$D/etc/.done DATA_DIR=$D/lib UNIT_FILE=$D/unit CADDYFILE=$D/Caddyfile BIN=$D/worker
openssl_version() { echo "OpenSSL 3.0.20 1 Sep 2026"; }
id() { if [ "${1:-}" = -u ] && [ $# -eq 1 ]; then echo 0; else command id "$@"; fi; }
check_tools() { :; }; machine() { echo x86_64; }; port_owner() { :; }; caddy_present() { return 1; }; have_sudo() { return 0; }
latest_tag() { echo v1.2.3; }; download_release() { :; }; verify_release() { :; }
install_binary() { echo changed >>$D/changes; printf '#!/bin/sh\necho v1.2.3\n' >"$BIN"; chmod +x "$BIN"; }
setup_user_dirs() { mkdir -p "$ETC_DIR"; }; chown() { :; }; systemctl() { :; }; health_ok() { return 0; }; sleep() { :; }
setup_https() { HTTPS_DONE=1; }
runuser() { case "$*" in *"admin password") cat >$D/password ;; *"admin link") echo https://bot.example.com/admin/g/abc ;; esac; }
`+script)
	return out, dir, err
}

// Полный файл: ни одного вопроса, настройки записаны, пароль задан, секретов на экране нет, а итог напоминает про ключ
// шифрования и файл ответов. Сам файл на месте.
func TestAnswersFull(t *testing.T) {
	out, dir, err := answersRun(t, fullAnswers, nil, `main --answers $D/worker.conf`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	env := read(t, dir+"/etc/env")
	for _, want := range []string{"BOT_TOKEN=" + goodToken + "\n", "OWNER_TG_ID=42\n", "PUBLIC_URL=https://bot.example.com\n",
		"PANEL_URL=https://panel.example.com\n", "PANEL_TOKEN=goodpanel\n"} {
		if !strings.Contains(env, want) {
			t.Errorf("в настройках нет %q", want)
		}
	}
	if strings.Contains(env, "PANEL_COOKIE") || strings.Contains(env, "ADMIN_PASSWORD") {
		t.Error("в настройках лишнее")
	}
	if got := read(t, dir+"/password"); got != "длинный пароль=1\nдлинный пароль=1\n" {
		t.Errorf("команда пароля получила %q", got)
	}
	key := regexp.MustCompile(`SECRET_KEY=(\S+)`).FindStringSubmatch(env)
	if len(key) != 2 {
		t.Fatal("нет SECRET_KEY")
	}
	for _, secret := range []string{goodToken, "goodpanel", "длинный пароль", key[1]} {
		if strings.Contains(out, secret) {
			t.Errorf("секрет на экране\n%s", out)
		}
	}
	for _, want := range []string{"@workerbot", "пароль из файла ответов", "sudo grep SECRET_KEY " + dir + "/etc/env", "sudo rm " + dir + "/worker.conf"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "[1/") || strings.Contains(out, "Нажмите Enter") {
		t.Errorf("задан вопрос:\n%s", out)
	}
	if _, err := os.Stat(dir + "/worker.conf"); err != nil {
		t.Error("файл ответов удалён")
	}

	// Повторный запуск той же командой ничего не меняет, даже если файл уже удалили.
	_ = os.Remove(dir + "/changes")
	out, _, err = answersRun(t, "", nil, `D=`+dir+`; ENV_FILE=$D/etc/env DONE_FILE=$D/etc/.done UNIT_FILE=$D/unit BIN=$D/worker; main --answers /нет/worker.conf`)
	if _, stat := os.Stat(dir + "/changes"); err != nil || stat == nil || !strings.Contains(out, "M32 уже установлен") {
		t.Errorf("повторный запуск: %v\n%s", err, out)
	}
}

// Неверные ответы: установка не начата, названы сразу все ключи с причинами, значений в выводе нет.
func TestAnswersAllBadAtOnce(t *testing.T) {
	out, dir, err := answersRun(t, `BOT_TOKEN=999999999:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA
OWNER_TG_ID=@ivan
DOMAIN=https://bot.example.com
PANEL_URL=https://panel.example.com
PANEL_TOKEN=секретный-токен
PANEL_COOKIE=секрет без знака
ADMIN_PASSWORD=короткий
`, nil, `main --answers $D/worker.conf`)
	if err == nil {
		t.Fatalf("неверные ответы приняты:\n%s", out)
	}
	for _, want := range []string{"BOT_TOKEN: Токен не принят", "OWNER_TG_ID: Telegram ID это число", "DOMAIN: Нужно имя домена",
		"PANEL_COOKIE: Это не ссылка", "ADMIN_PASSWORD: Короче 10", dir + "/worker.conf", "На сервере ничего не изменено"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	for _, secret := range []string{"AAAAAAAA", "секретный", "секрет без", "короткий"} {
		if strings.Contains(out, secret) {
			t.Errorf("значение %q на экране\n%s", secret, out)
		}
	}
	if _, err := os.Stat(dir + "/changes"); err == nil {
		t.Error("сервер изменён")
	}
}

// Отказ панели называет тот ключ, в котором дело.
func TestAnswersPanelKey(t *testing.T) {
	base := strings.NewReplacer("goodpanel", "wrong")
	for name, c := range map[string]struct {
		body string
		want string
		not  string
	}{
		"токен":          {base.Replace(fullAnswers), "PANEL_TOKEN: Панель на месте, но токен не принят", "PANEL_URL:"},
		"адрес":          {strings.Replace(fullAnswers, "panel.example.com/", "other.example.com/?key=s3cret", 1), "PANEL_URL: Панель other.example.com не отвечает", "s3cret"},
		"ворота":         {strings.Replace(fullAnswers, "panel.example.com/", "gated.example.com", 1), "впишите эту ссылку в PANEL_COOKIE", "PANEL_TOKEN:"},
		"http к чужому":  {strings.Replace(fullAnswers, "https://panel", "http://panel", 1), "PANEL_URL: По http ключ панели", "PANEL_TOKEN:"},
		"кука не та":     {strings.Replace(fullAnswers, "panel.example.com/", "gated.example.com", 1) + "PANEL_COOKIE=gate=bad\n", "PANEL_URL: Панель gated.example.com не отвечает", "впишите эту ссылку"},
		"домен не здесь": {strings.Replace(fullAnswers, "bot.EXAMPLE.com", "moved.example.com", 1), "DOMAIN: A-запись moved.example.com смотрит на 198.51.100.9", "PANEL"},
	} {
		out, _, err := answersRun(t, c.body, nil, `main --answers $D/worker.conf`)
		if err == nil || !strings.Contains(out, c.want) || strings.Contains(out, c.not) {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
	}
	out, dir, err := answersRun(t, strings.Replace(fullAnswers, "panel.example.com/", "gated.example.com", 1)+
		"PANEL_COOKIE=https://gated.example.com/auth/login?gate=ok&x=1\n", nil, `main --answers $D/worker.conf`)
	if err != nil || !strings.Contains(read(t, dir+"/etc/env"), "PANEL_COOKIE=gate=ok\n") || strings.Contains(out, "gate=ok") {
		t.Errorf("ссылка входа из файла: %v\n%s", err, out)
	}
}

// Без терминала недостающий ключ это отказ со списком, вместе с неверными. С терминалом спрашивается только он.
func TestAnswersMissing(t *testing.T) {
	const partial = "OWNER_TG_ID=42\nDOMAIN=bot.example.com\nPANEL_URL=https://panel.example.com\nBOT_TOKEN=\nADMIN_PASSWORD=длинный-пароль-1\n"
	out, dir, err := answersRun(t, strings.Replace(partial, "42", "abc", 1), nil, `main --answers $D/worker.conf`)
	if err == nil {
		t.Fatalf("неполный файл принят:\n%s", out)
	}
	for _, want := range []string{"BOT_TOKEN: не заполнен", "PANEL_TOKEN: не заполнен", "OWNER_TG_ID: Telegram ID это число"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if _, err := os.Stat(dir + "/changes"); err == nil {
		t.Error("сервер изменён")
	}

	out, dir, err = answersRun(t, partial, []string{goodToken, "wrong", "goodpanel", ""}, `main --answers $D/worker.conf`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"[1/2] Токен бота", "[2/2] Панель Remnawave", "Ключ шифрования SECRET_KEY", "не хватает BOT_TOKEN PANEL_TOKEN"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	for _, bad := range []string{"Ваш Telegram ID", "Адрес панели: ", "Сохраните ключ шифрования", "Ещё раз"} {
		if strings.Contains(out, bad) {
			t.Errorf("лишнее %q\n%s", bad, out)
		}
	}
	if env := read(t, dir+"/etc/env"); !strings.Contains(env, "PANEL_TOKEN=goodpanel\n") || !strings.Contains(env, "BOT_TOKEN="+goodToken) {
		t.Error("ответы человека не записаны")
	}
}

// Пароль в файле не обязателен: без терминала установка доходит до конца и говорит, как его задать.
func TestAnswersWithoutPassword(t *testing.T) {
	body := regexp.MustCompile(`ADMIN_PASSWORD=.*\n`).ReplaceAllString(fullAnswers, "")
	out, dir, err := answersRun(t, body, nil, `main --answers $D/worker.conf`)
	if err != nil || !strings.Contains(out, "Пароля владельца в файле ответов нет") || !strings.Contains(out, "sudo -u worker worker admin password") {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(dir + "/password"); err == nil {
		t.Error("пароль задан из ничего")
	}
}

// Файл разбирается построчно, не исполняется, а ошибки разбора называют номер строки, но не саму строку.
func TestAnswersParse(t *testing.T) {
	parse := `ANSWERS_FILE=$D/worker.conf; read_answers; for k in "${ANSWERS_NEED[@]}" "${ANSWERS_MAY[@]}"; do echo "$k=[${ANS[$k]:-}]"; done`
	out, dir, err := answersRun(t, "\ufeffBOT_TOKEN = \"кавычки $(touch $D/pwned)\" \r\n\r\n  # OWNER_TG_ID=1\r\nOWNER_TG_ID='7'\r\nDOMAIN=`touch $D/pwned`\r\nPANEL_TOKEN=a=b#c\r\nADMIN_PASSWORD=\"  с краями \"", nil, parse)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"BOT_TOKEN=[кавычки $(touch $D/pwned)]", "OWNER_TG_ID=[7]", "DOMAIN=[`touch $D/pwned`]", "PANEL_TOKEN=[a=b#c]",
		"PANEL_URL=[]", "ADMIN_PASSWORD=[  с краями ]"} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if _, err := os.Stat(dir + "/pwned"); err == nil {
		t.Fatal("файл ответов исполнился")
	}

	out, _, err = answersRun(t, "BOT_TOKEN=1\nPUBLIC_URL=https://x\n\nBOT_TOKEN=2\n123456789:AAHsecret==\nпросто слова\nDOMAIN\n", nil, parse)
	if err == nil {
		t.Fatalf("ошибки разбора приняты:\n%s", out)
	}
	for _, want := range []string{"строка 2: неизвестный ключ PUBLIC_URL", "строка 4: BOT_TOKEN уже есть в строке 1", "строка 5: нужен вид", "строка 6: нужен вид", "строка 7: нужен вид"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "AAHsecret") || strings.Contains(out, "просто слова") {
		t.Errorf("содержимое строки на экране:\n%s", out)
	}
}

// Файл с секретами читали не только вы: предупреждение и права 600. Закрытый файл не трогается, права уже 400.
func TestAnswersFileLocked(t *testing.T) {
	for mode, warned := range map[os.FileMode]bool{0o644: true, 0o640: true, 0o604: true, 0o600: false, 0o400: false} {
		conf := filepath.Join(t.TempDir(), "worker.conf")
		_ = os.WriteFile(conf, []byte("OWNER_TG_ID=1\n"), 0o600)
		_ = os.Chmod(conf, mode)
		out, err := bash(t, nil, `ANSWERS_FILE=`+conf+`; read_answers`)
		if err != nil || strings.Contains(out, "могли читать другие") != warned {
			t.Errorf("%o: %v\n%s", mode, err, out)
		}
		want := mode
		if warned {
			want = 0o600
		}
		if st, _ := os.Stat(conf); st.Mode().Perm() != want {
			t.Errorf("%o: права стали %o, ждали %o", mode, st.Mode().Perm(), want)
		}
	}
}

// Образец печатается без root и без лишних строк, а его ключи это ровно ключи разбора: пустой образец разбирается без
// ошибок, и не хватает в нём только обязательных.
func TestAnswersExample(t *testing.T) {
	out, err := bash(t, []string{"WORKER_OS_RELEASE=/нет"}, `main --answers-example`)
	if err != nil || strings.Contains(out, "\x1b") {
		t.Fatalf("%v\n%s", err, out)
	}
	var keys []string
	for i, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok || val != "" {
			t.Errorf("строка %d образца: %q", i+1, line)
		}
		keys = append(keys, key)
	}
	list, err := bash(t, nil, `echo "${ANSWERS_NEED[*]} ${ANSWERS_MAY[*]}"`)
	if err != nil || !slices.Equal(keys, strings.Fields(list)) {
		t.Fatalf("ключи образца %v, ключи разбора %s (%v)", keys, list, err)
	}
	stop, _, err := answersRun(t, out, nil, `main --answers $D/worker.conf`)
	if err == nil || strings.Contains(stop, "строка ") || strings.Count(stop, "не заполнен") != 5 {
		t.Errorf("пустой образец: %v\n%s", err, stop)
	}
}

// docs/install.md называет все ключи установщика и файла ответов, а раздел «Откат», куда ведёт карточка отката, есть.
func TestDocMatchesScript(t *testing.T) {
	doc := read(t, "../docs/install.md")
	out, err := bash(t, nil, `key_rows; printf '%s\n' "${ANSWERS_NEED[@]}" "${ANSWERS_MAY[@]}"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	keys := regexp.MustCompile(`--[a-z-]+|\b[A-Z]+(_[A-Z]+)+\b|\bDOMAIN\b`).FindAllString(out, -1)
	if len(keys) < 14 {
		t.Fatalf("ключи не разобраны: %v", keys)
	}
	for _, k := range keys {
		if !strings.Contains(doc, "| `"+k) && !strings.Contains(doc, ", `"+k+"` |") {
			t.Errorf("в docs/install.md нет ключа %s", k)
		}
	}
	for _, title := range []string{"Обновление", "Откат", "Удаление", "Если не вышло"} {
		if !strings.Contains(doc, "\n## "+title+"\n") {
			t.Errorf("в docs/install.md нет раздела «%s»", title)
		}
	}
}

func TestAnswersArgs(t *testing.T) {
	for args, want := range map[string]string{
		"--answers":                          "после --answers нужен файл",
		"--answers --no-anim":                "после --answers нужен файл",
		"--update-binary --answers $D/x.txt": "оставьте один ключ",
		"--answers $D/нет.conf":              "нет файла ответов",
	} {
		if out, _, err := answersRun(t, "", nil, "main "+args); err == nil || !strings.Contains(out, want) {
			t.Errorf("%s: %v\n%s", args, err, out)
		}
	}
	// Ни терминала, ни файла: подсказка называет оба выхода.
	if out, _, err := answersRun(t, "", nil, "main"); err == nil || !strings.Contains(out, "--answers") || !strings.Contains(out, "добавьте -t") {
		t.Errorf("без терминала: %v\n%s", err, out)
	}
}

// Прошлая установка оборвалась после записи настроек: та же команда доводит её без терминала, пароль берёт из файла, а
// удалённый файл не мешает.
func TestAnswersResume(t *testing.T) {
	prep := `mkdir -p $D/etc; printf 'BOT_TOKEN=x\nOWNER_TG_ID=42\nPUBLIC_URL=https://bot.example.com\nSECRET_KEY=старый\n' >$D/etc/env
`
	out, dir, err := answersRun(t, fullAnswers, nil, prep+`main --answers $D/worker.conf`)
	if err != nil || !strings.Contains(read(t, dir+"/etc/env"), "SECRET_KEY=старый") || !strings.Contains(read(t, dir+"/password"), "длинный") {
		t.Fatalf("%v\n%s", err, out)
	}
	out, dir, err = answersRun(t, "", nil, prep+`rm $D/worker.conf; main --answers $D/worker.conf`)
	if err != nil || !strings.Contains(out, "M32 РАБОТАЕТ") || strings.Contains(out, "Удалите файл") {
		t.Fatalf("файл удалён: %v\n%s", err, out)
	}
	// Всё было установлено, удалили только бинарник: пароль из старого файла не ставится поверх нынешнего.
	out, dir, err = answersRun(t, fullAnswers, nil, prep+`: >$D/etc/.done; main --answers $D/worker.conf`)
	if _, stat := os.Stat(dir + "/password"); err != nil || stat == nil {
		t.Errorf("пароль сменён при переустановке: %v\n%s", err, out)
	}
}

// Сервер не видит Telegram: это не «токен не принят», причина в сети.
func TestTelegramUnreachable(t *testing.T) {
	out, err := bash(t, nil, `curl() { cat >/dev/null; return 28; }; check_bot_token `+goodToken)
	if err == nil || !strings.Contains(out, "не видит api.telegram.org") || strings.Contains(out, "не принят") {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err = bash(t, nil, `curl() { cat >/dev/null; echo '{"ok":false,"error_code":401}'; }; check_bot_token `+goodToken)
	if err == nil || !strings.Contains(out, "Токен не принят Telegram") {
		t.Fatalf("%v\n%s", err, out)
	}
}
