package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// secretPatterns это виды строк, которым не место в репозитории: токены, ключи и пароли в настоящем формате.
var secretPatterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"токен бота Telegram", regexp.MustCompile(`\b\d{8,10}:[A-Za-z0-9_-]{35}\b`)},
	{"закрытый ключ PEM", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"секретный ключ Stripe", regexp.MustCompile(`\b[sr]k_live_[0-9A-Za-z]{16,}`)},
	{"секрет вебхука Stripe", regexp.MustCompile(`\bwhsec_[0-9A-Za-z]{24,}`)},
	{"ключ ЮKassa", regexp.MustCompile(`\blive_[0-9A-Za-z_-]{40,}`)},
	{"токен GitHub", regexp.MustCompile(`\b(?:gh[pousr]_[0-9A-Za-z]{36,}|github_pat_[0-9A-Za-z_]{40,})`)},
	{"ключ доступа AWS", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
	{"токен JWT", regexp.MustCompile(`\beyJ[0-9A-Za-z_-]{10,}\.eyJ[0-9A-Za-z_-]{10,}\.[0-9A-Za-z_-]{10,}`)},
	{"SECRET_KEY со значением", regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?SECRET_KEY=["']?[0-9A-Za-z+/=_-]{16,}`)},
	{"токен в BOT_TOKEN или PANEL_TOKEN", regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?(?:BOT|PANEL)_TOKEN=["']?[0-9A-Za-z:._-]{20,}`)},
}

// allowedFakes это заведомо выдуманные значения в тестовых данных: формат настоящий, секрета за ними нет.
// Каждое разрешено явно и точной строкой.
var allowedFakes = []string{
	"999999999:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", // проверка токена: формат верный, Telegram не принял
	"123456789:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw",  // пример токена из документации Telegram
	"123:secret-bot-token",                          // выдуманные значения в тестах окружения
}

const maxScanned = 1 << 20

// secretsIn возвращает виды найденных секретов в тексте файла.
func secretsIn(content string) []string {
	var found []string
	for _, p := range secretPatterns {
		for _, m := range p.re.FindAllString(content, -1) {
			if !isAllowedFake(m) {
				found = append(found, p.name)
				break
			}
		}
	}
	return found
}

func isAllowedFake(match string) bool {
	for _, f := range allowedFakes {
		if strings.Contains(match, f) {
			return true
		}
	}
	return false
}

// scanFiles читает текстовые файлы из root и возвращает «путь: вид секрета». Значения не возвращаются.
func scanFiles(root string, files []string) []string {
	var bad []string
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil || len(data) > maxScanned || strings.ContainsRune(string(data[:min(len(data), 8000)]), 0) {
			continue
		}
		for _, kind := range secretsIn(string(data)) {
			bad = append(bad, f+": "+kind)
		}
	}
	return bad
}

func TestSecretsFindsPlanted(t *testing.T) {
	// Строки собраны по частям: сам этот файл не должен совпасть с шаблонами.
	planted := map[string]string{
		"токен бота Telegram":     "BOT=" + "123456789" + ":" + strings.Repeat("aB3_x", 7),
		"закрытый ключ PEM":       "-----BEGIN " + "RSA PRIVATE KEY-----\nMIIE",
		"секретный ключ Stripe":   "key = sk_" + "live_" + strings.Repeat("a1", 12),
		"секрет вебхука Stripe":   "whsec" + "_" + strings.Repeat("Ab1", 10),
		"токен GitHub":            "ghp" + "_" + strings.Repeat("a1B2", 10),
		"ключ доступа AWS":        "AKIA" + strings.Repeat("A1", 8),
		"SECRET_KEY со значением": "SECRET_" + "KEY=" + strings.Repeat("Ab1+", 8),
	}
	for kind, text := range planted {
		found := secretsIn(text)
		if len(found) == 0 || found[0] != kind {
			t.Errorf("%s: найдено %v", kind, found)
		}
	}
	jwt := "eyJ" + strings.Repeat("a", 12) + ".eyJ" + strings.Repeat("b", 12) + "." + strings.Repeat("c", 12)
	if got := secretsIn("PANEL_" + "TOKEN=" + jwt); len(got) != 2 {
		t.Errorf("JWT в PANEL_TOKEN: %v", got)
	}
}

func TestSecretsIgnoresPlaceholders(t *testing.T) {
	clean := []string{
		"BOT_TOKEN=\nSECRET_KEY=\nPANEL_TOKEN=\n",
		"SECRET_KEY=$(openssl rand -base64 32)",
		"BOT_TOKEN=${TOKEN}",
		"ключ sk_live_... или sk_test_...",
		"whsec_test",
		"123:secret-bot-token",
	}
	for _, text := range clean {
		if found := secretsIn(text); len(found) != 0 {
			t.Errorf("%q: ложное срабатывание %v", text, found)
		}
	}
	if found := secretsIn(allowedFakes[0]); len(found) != 0 {
		t.Errorf("разрешённая фикстура найдена: %v", found)
	}
}

func TestSecretsScanReportsPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	token := "123456789" + ":" + strings.Repeat("aB3_x", 7)
	if err := os.WriteFile(filepath.Join(dir, "testdata", "bot.json"), []byte(`{"token":"`+token+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("ничего"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := scanFiles(dir, []string{"testdata/bot.json", "ok.txt"})
	if len(bad) != 1 || !strings.HasPrefix(bad[0], "testdata/bot.json: ") || strings.Contains(bad[0], token) {
		t.Fatalf("%v", bad)
	}
}

func TestRepoHasNoSecrets(t *testing.T) {
	if bad := scanFiles("..", tracked(t)); len(bad) > 0 {
		t.Fatalf("в репозитории похоже на секреты:\n%s", strings.Join(bad, "\n"))
	}
}
