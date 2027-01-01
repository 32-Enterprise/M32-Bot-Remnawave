package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	usesRe   = regexp.MustCompile(`(?m)^\s*-?\s*uses:\s*(\S+)`)
	pinnedRe = regexp.MustCompile(`@[0-9a-f]{40}$`)
)

// unpinnedActions возвращает действия из workflow, не закреплённые по хэшу коммита.
func unpinnedActions(text string) []string {
	var bad []string
	for _, m := range usesRe.FindAllStringSubmatch(text, -1) {
		if !strings.HasPrefix(m[1], "./") && !pinnedRe.MatchString(m[1]) {
			bad = append(bad, m[1])
		}
	}
	return bad
}

func TestUnpinnedActionIsFound(t *testing.T) {
	text := "steps:\n  - uses: actions/checkout@v4\n  - uses: actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff # v5\n"
	if got := unpinnedActions(text); len(got) != 1 || got[0] != "actions/checkout@v4" {
		t.Fatalf("найдено %v", got)
	}
}

func TestWorkflowActionsPinnedByHash(t *testing.T) {
	files, err := filepath.Glob("../.github/workflows/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("workflow не найдены: %v", err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if bad := unpinnedActions(string(raw)); len(bad) > 0 {
			t.Errorf("%s: действия не по хэшу коммита: %v", filepath.Base(f), bad)
		}
	}
}

func TestWorkflowsHaveNoSecretsOrWritePermissions(t *testing.T) {
	for _, name := range []string{"fuzz.yml", "vulncheck.yml", "install.yml"} {
		raw, err := os.ReadFile("../.github/workflows/" + name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		text := string(raw)
		if strings.Contains(text, "secrets.") {
			t.Errorf("%s: использует секреты", name)
		}
		if !strings.Contains(text, "contents: read") || strings.Contains(text, ": write") {
			t.Errorf("%s: права должны быть только на чтение", name)
		}
	}
}
