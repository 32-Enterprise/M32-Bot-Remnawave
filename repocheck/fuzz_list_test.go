package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Разбор чужого ввода, у которого обязан быть fuzz-тест: пакет и имя теста. Кассы проверяет тест пакета pay.
var requiredFuzz = []struct{ dir, name string }{
	{"tgsign", "FuzzVerifyInitData"},
	{"tg", "FuzzWebhookUpdate"},
	{"panel", "FuzzVerifyWebhook"},
	{"panel", "FuzzParseEvent"},
	{"api", "FuzzDecode"},
	{"bot", "FuzzParseData"},
	{"bot", "FuzzStartArg"},
	{"apps", "FuzzParse"},
	{"core", "FuzzNormalizeEmail"},
	{"core", "FuzzParseUnsubToken"},
	{"core", "FuzzParseSearch"},
	{"core", "FuzzDesignArchive"},
	{"migrate/pgdump", "FuzzParse"},
	{"migrate/bedolaga", "FuzzEach"},
	{"migrate/field", "FuzzSquads"},
	{"migrate/bedolaga", "FuzzReadJSON"},
}

func hasFuzz(dir, name string) bool {
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	for _, f := range files {
		if raw, err := os.ReadFile(f); err == nil && strings.Contains(string(raw), "func "+name+"(") {
			return true
		}
	}
	return false
}

func TestRequiredFuzzTestsExist(t *testing.T) {
	for _, r := range requiredFuzz {
		if !hasFuzz(filepath.Join("..", r.dir), r.name) {
			t.Errorf("в %s нет %s", r.dir, r.name)
		}
	}
}

func TestMissingFuzzIsFound(t *testing.T) {
	if hasFuzz(t.TempDir(), "FuzzNothing") {
		t.Fatal("нашли то, чего нет")
	}
}
