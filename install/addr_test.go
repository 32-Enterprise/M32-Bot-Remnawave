package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// curlLog: curl пишет адрес запроса в файл и отвечает кодом code.
func curlLog(dir, code string) string {
	return `curl() { echo "${*: -1}" >>` + dir + `/curl.log; printf '` + code + `'; }; sleep() { :; }
`
}

// Адрес службы берётся из HTTP_ADDR настроек, как у самой службы. Слушает на всех адресах: стучимся в 127.0.0.1.
func TestServiceAddr(t *testing.T) {
	dir := t.TempDir()
	for body, want := range map[string]string{
		"HTTP_ADDR=127.0.0.1:9090\n":                          "127.0.0.1:9090",
		"HTTP_ADDR=10.0.0.5:8080\n":                           "10.0.0.5:8080",
		"HTTP_ADDR=\"10.0.0.5:8080\" \n":                      "10.0.0.5:8080",
		"HTTP_ADDR=:8081\n":                                   "127.0.0.1:8081",
		"HTTP_ADDR=0.0.0.0:8081\r\n":                          "127.0.0.1:8081",
		"HTTP_ADDR=[::]:8081\n":                               "127.0.0.1:8081",
		"HTTP_ADDR=[::1]:8081\n":                              "[::1]:8081",
		"HTTP_ADDR=127.0.0.1:1\nHTTP_ADDR=127.0.0.1:9090\n":   "127.0.0.1:9090",
		"#HTTP_ADDR=127.0.0.1:9090\nPUBLIC_URL=https://x.y\n": "127.0.0.1:8080",
	} {
		_ = os.WriteFile(filepath.Join(dir, "env"), []byte(body), 0o600)
		out, err := bash(t, nil, `ENV_FILE=`+dir+`/env; service_addr`)
		if err != nil || out != want {
			t.Errorf("%q: адрес %q (%v), ждали %q", body, out, err, want)
		}
	}
	if out, err := bash(t, nil, `ENV_FILE=/нет/env; service_addr`); err != nil || out != "127.0.0.1:8080" {
		t.Errorf("без файла настроек: %q (%v)", out, err)
	}
}

// Замена бинарника и повторная установка проверяют службу по её адресу из настроек, а не по 127.0.0.1:8080.
func TestHealthUsesEnvAddr(t *testing.T) {
	const want = "http://127.0.0.1:9090/healthz"
	script, dir := swapServer(t, "", backupOK)
	_ = os.WriteFile(filepath.Join(dir, "env"), []byte("HTTP_ADDR=127.0.0.1:9090\n"), 0o600)
	out, err := bash(t, nil, script+curlLog(dir, "200")+`replace_binary v1.4.0 `+dir+`/new 0`)
	if err != nil || !strings.Contains(read(t, dir+"/curl.log"), want) || strings.Contains(read(t, dir+"/curl.log"), "8080") {
		t.Errorf("замена бинарника стучится не туда: %v\n%s", err, out)
	}

	stubs, etc := resumeStubs(t)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\nHTTP_ADDR=127.0.0.1:9090\n"), 0o600)
	out, err = bash(t, nil, stubs+curlLog(etc, "200")+`wait_health() { health_ok; }; port_owner() { :; }; run_install 1 /бинарник`)
	if err != nil || !strings.Contains(read(t, etc+"/curl.log"), want) {
		t.Errorf("повторная установка стучится не туда: %v\n%s", err, out)
	}
}

// Живой службой считается только ответ 200: чужая программа с редиректом на вход за неё не сойдёт.
func TestHealthNeeds200(t *testing.T) {
	for code, ok := range map[string]bool{"200": true, "302": false, "404": false, "000": false} {
		if _, err := bash(t, nil, `curl() { printf `+code+`; }; health_ok`); (err == nil) != ok {
			t.Errorf("код %s: ждали %v, err=%v", code, ok, err)
		}
	}
}

// 8080 занят другой программой: новая установка сама берёт следующий свободный порт, говорит об этом и пишет его
// в настройки.
func TestFreshInstallTakesFreePort(t *testing.T) {
	stubs, etc := resumeStubs(t)
	busy := `port_owner() { case "$1" in 8080) echo nginx ;; 8081) echo занят ;; esac; }
write_env() { echo "HTTP_ADDR=$HTTP_ADDR" >"$ENV_FILE"; }
`
	out, err := bash(t, nil, stubs+busy+`run_install 0 /бинарник; service_addr`)
	if err != nil || !strings.HasSuffix(out, "127.0.0.1:8082") {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"порт 8080 уже занят (nginx)", "8082"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if got := read(t, etc+"/env"); got != "HTTP_ADDR=127.0.0.1:8082\n" {
		t.Errorf("в настройках %q", got)
	}

	stubs, _ = resumeStubs(t)
	out, err = bash(t, nil, stubs+`port_owner() { :; }; run_install 0 /бинарник; service_addr`)
	if err != nil || strings.Contains(out, "занят") || !strings.HasSuffix(out, "127.0.0.1:8080") {
		t.Errorf("8080 свободен: %v\n%s", err, out)
	}

	stubs, etc = resumeStubs(t)
	out, err = bash(t, nil, stubs+`port_owner() { echo java; }; run_install 0 /бинарник`)
	if err == nil || !strings.Contains(out, "На сервере ничего не изменено") || strings.Contains(steps(etc, out), "install_binary") {
		t.Errorf("свободных портов нет, а установка пошла: %v\n%s", err, out)
	}
}

// Повторная установка: адрес из настроек занял кто-то другой. Остановка называет программу и что поправить. Порт
// держит сама служба: это не помеха.
func TestResumeStopsOnBusyPort(t *testing.T) {
	stubs, etc := resumeStubs(t)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\nHTTP_ADDR=127.0.0.1:8081\n"), 0o600)
	out, err := bash(t, nil, stubs+`port_owner() { [ "$1" != 8081 ] || echo nginx; }; run_install 1 /бинарник`)
	if err == nil || strings.Contains(steps(etc, out), "install_binary") {
		t.Fatalf("порт занят, а установка пошла: %v\n%s", err, out)
	}
	for _, want := range []string{"порт 8081", "nginx", "HTTP_ADDR=127.0.0.1:", etc + "/env"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if out, err := bash(t, nil, stubs+`port_owner() { echo worker; }; run_install 1 /бинарник`); err != nil {
		t.Errorf("порт своей службы принят за чужой: %v\n%s", err, out)
	}
}

// Caddy, конфиг nginx и узнавание своего Caddy идут по адресу службы.
func TestProxyUsesServiceAddr(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "env"), []byte("HTTP_ADDR=127.0.0.1:8081\n"), 0o600)
	out, err := bash(t, nil, `ENV_FILE=`+dir+`/env; CADDYFILE=`+dir+`/Caddyfile; DOMAIN=bot.example.com
caddy_config | tee "$CADDYFILE"; nginx_config; own_caddy && echo НАШ; setup_https`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"reverse_proxy 127.0.0.1:8081 {", "proxy_pass http://127.0.0.1:8081;", "НАШ", "Caddy уже настроен"} {
		if !strings.Contains(out, want) {
			t.Errorf("нет %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "8080") {
		t.Errorf("остался зашитый адрес:\n%s", out)
	}
}

// Настройки на месте, служба уже работает (повторный запуск после правки HTTP_ADDR): её надо перезапустить, enable
// --now работающую службу не трогает.
func TestRunInstallRestartsService(t *testing.T) {
	stubs, etc := resumeStubs(t)
	_ = os.WriteFile(filepath.Join(etc, "env"), []byte("PUBLIC_URL=https://bot.example.com\n"), 0o600)
	out, err := bash(t, nil, stubs+`port_owner() { :; }; run_install 1 /бинарник`)
	if out = steps(etc, out); err != nil || !strings.Contains(out, "STEP systemctl enable") || !strings.Contains(out, "STEP systemctl restart") {
		t.Fatalf("%v\n%s", err, out)
	}
}
