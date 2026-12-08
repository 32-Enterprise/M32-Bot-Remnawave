package install

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Caddyfile в установщике и в Caddyfile.tmpl один и тот же.
func TestScriptCaddyMatchesTemplate(t *testing.T) {
	file, err := os.ReadFile("Caddyfile.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	embedded := between(t, scriptText(t), "<<'CADDY'\n", "\nCADDY\n")
	if strings.TrimSpace(embedded) != strings.TrimSpace(string(file)) {
		t.Fatal("Caddyfile в install.sh не совпадает с install/Caddyfile.tmpl")
	}
}

func TestScriptPortBusy(t *testing.T) {
	// Список ss -ltnH: адреса и порты. 8080 и 5432 не считаются портами 80 и 443.
	listing := `ss() { printf '%s\n' "LISTEN 0 511 0.0.0.0:443 0.0.0.0:*" "LISTEN 0 4096 127.0.0.1:8080 0.0.0.0:*" "LISTEN 0 128 [::]:5432 [::]:*"; }`
	if _, err := bash(t, nil, listing+"; port_busy 443"); err != nil {
		t.Error("443 слушается, а занятым не признан")
	}
	if _, err := bash(t, nil, listing+"; port_busy 80"); err == nil {
		t.Error("80 свободен, а признан занятым (спутан с 8080)")
	}
	v6 := `ss() { printf '%s\n' "LISTEN 0 511 [::]:80 [::]:*"; }`
	if _, err := bash(t, nil, v6+"; port_busy 80"); err != nil {
		t.Error("80 на IPv6 не замечен")
	}
}

// Метка вызова install_caddy идёт мимо журнала установки (дескриптор 9 на экран), строки apt идут в журнал.
const stubs = `
exec 9>&1
install_caddy() { echo CADDY-INSTALLED >&9; echo "Setting up caddy (2.10.2) ..."; }
systemctl() { echo "systemctl $*"; }
apt-get() { echo APT-CALLED; }
DOMAIN=bot.example.com
`

// Заняты порты: Caddy не ставится, на экране конфиг nginx с проксированием на 127.0.0.1:8080, файлы не тронуты.
func TestSetupHTTPSBusyPorts(t *testing.T) {
	caddyfile := filepath.Join(t.TempDir(), "Caddyfile")
	out, err := bash(t, nil, stubs+`CADDYFILE=`+caddyfile+`; port_busy() { [ "$1" = 443 ]; }; caddy_present() { return 1; }; setup_https`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{
		"server_name bot.example.com;", "proxy_pass http://127.0.0.1:8080;", "proxy_set_header X-Real-IP", "client_max_body_size 512m;", "nginx -t",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("в подсказке нет %q\n%s", want, out)
		}
	}
	for _, bad := range []string{"CADDY-INSTALLED", "APT-CALLED", "systemctl"} {
		if strings.Contains(out, bad) {
			t.Errorf("при занятых портах выполнено %q\n%s", bad, out)
		}
	}
	if _, err := os.Stat(caddyfile); err == nil {
		t.Error("Caddyfile записан при занятых портах")
	}
}

func TestSetupHTTPSForeignCaddy(t *testing.T) {
	caddyfile := filepath.Join(t.TempDir(), "Caddyfile")
	_ = os.WriteFile(caddyfile, []byte("чужой конфиг\n"), 0o644)
	out, err := bash(t, nil, stubs+`CADDYFILE=`+caddyfile+`; port_busy() { return 1; }; caddy_present() { return 0; }; setup_https`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(out, "CADDY-INSTALLED") || !strings.Contains(out, "уже стоит Caddy") {
		t.Errorf("чужой Caddy должен остаться как есть:\n%s", out)
	}
	if b, _ := os.ReadFile(caddyfile); string(b) != "чужой конфиг\n" {
		t.Error("чужой Caddyfile изменён")
	}
}

func TestSetupHTTPSInstallsCaddy(t *testing.T) {
	caddyfile := filepath.Join(t.TempDir(), "Caddyfile")
	logf := filepath.Join(t.TempDir(), "log")
	out, err := bash(t, nil, stubs+`CADDYFILE=`+caddyfile+`; LOG=`+logf+`; port_busy() { return 1; }; caddy_present() { return 1; }; setup_https; echo "DONE=$HTTPS_DONE"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// Вывод установки Caddy (строки apt) уходит в журнал установки, а не на экран.
	if b, _ := os.ReadFile(logf); !strings.Contains(string(b), "Setting up caddy") || strings.Contains(out, "Setting up caddy") {
		t.Errorf("строки apt не в журнале, а на экране:\n%s\nжурнал: %q", out, b)
	}
	if !strings.Contains(out, "CADDY-INSTALLED") || !strings.Contains(out, "DONE=1") || !strings.Contains(out, "systemctl restart caddy") {
		t.Errorf("Caddy не настроен:\n%s", out)
	}
	b, _ := os.ReadFile(caddyfile)
	if !strings.Contains(string(b), "bot.example.com {") || !strings.Contains(string(b), "reverse_proxy 127.0.0.1:8080") ||
		strings.Contains(string(b), "{{DOMAIN}}") {
		t.Errorf("Caddyfile: %q", b)
	}
}

func TestSetupHTTPSAlreadyConfigured(t *testing.T) {
	caddyfile := filepath.Join(t.TempDir(), "Caddyfile")
	out, err := bash(t, nil, stubs+`CADDYFILE=`+caddyfile+`; port_busy() { return 0; }; caddy_present() { return 0; }
		caddy_config > $CADDYFILE; setup_https; echo "DONE=$HTTPS_DONE"`)
	if err != nil || !strings.Contains(out, "DONE=1") || strings.Contains(out, "server_name") || strings.Contains(out, "CADDY-INSTALLED") {
		t.Fatalf("повторный запуск должен узнать свою настройку: %v\n%s", err, out)
	}
}

// armor заворачивает байты в текстовый вид ключа OpenPGP, как его отдаёт репозиторий Caddy.
func armor(raw []byte) string {
	b64 := base64.StdEncoding.EncodeToString(raw)
	var lines []string
	for len(b64) > 64 {
		lines = append(lines, b64[:64])
		b64 = b64[64:]
	}
	lines = append(lines, b64)
	return "-----BEGIN PGP PUBLIC KEY BLOCK-----\nComment: test\n\n" + strings.Join(lines, "\n") +
		"\n=wl92\n-----END PGP PUBLIC KEY BLOCK-----\n"
}

// Ключ репозитория Caddy переводится в двоичный вид без gpg: на свежем Debian gpg нет, и установка на этом вставала.
func TestDearmorWithoutGpg(t *testing.T) {
	raw := make([]byte, 300)
	for i := range raw {
		raw[i] = byte(i * 7)
	}
	for name, text := range map[string]string{"LF": armor(raw), "CRLF": strings.ReplaceAll(armor(raw), "\n", "\r\n")} {
		dir := t.TempDir()
		in, out := filepath.Join(dir, "key.asc"), filepath.Join(dir, "key.gpg")
		if err := os.WriteFile(in, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if o, err := bash(t, nil, `dearmor <`+in+` >`+out); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, o)
		}
		if got, _ := os.ReadFile(out); !bytes.Equal(got, raw) {
			t.Errorf("%s: ключ после перевода не совпал с исходным", name)
		}
	}
}

// Caddy ставится на сервере без gpg: ключ ложится в keyring двоичным, gpg не зовётся.
func TestInstallCaddyWithoutGpg(t *testing.T) {
	dir := t.TempDir()
	raw := []byte("двоичный ключ репозитория")
	key := filepath.Join(dir, "gpg.key")
	if err := os.WriteFile(key, []byte(armor(raw)), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := bash(t, nil, `CADDY_KEYRING=`+dir+`/caddy.gpg; CADDY_LIST=`+dir+`/caddy.list
gpg() { echo GPG-CALLED; return 127; }
curl() {
  local o="" u=""
  while [ $# -gt 0 ]; do case "$1" in -o) o="$2"; shift ;; https://*) u="$1" ;; esac; shift; done
  case "$u" in *gpg.key) cat `+key+` ;; *) echo "deb https://dl.cloudsmith.io/public/caddy/stable/deb/debian any-version main" >"$o" ;; esac
}
apt_get() { echo "APT $*"; }
install_caddy`)
	if err != nil || strings.Contains(out, "GPG-CALLED") || !strings.Contains(out, "APT install -y -qq caddy") {
		t.Fatalf("Caddy без gpg не поставился: %v\n%s", err, out)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "caddy.gpg")); !bytes.Equal(got, raw) {
		t.Errorf("в keyring не двоичный ключ: %q", got)
	}
}
