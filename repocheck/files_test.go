package repocheck

import (
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"
)

// tracked отдаёт пути файлов, которые отслеживает git. Без git проверка пропускается: она нужна в CI и у разработчика.
func tracked(t *testing.T) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = ".."
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("git ls-files недоступен: %v", err)
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files
}

// Пути, которым нечего делать в публичном репозитории: рабочие заметки владельца и служебные файлы.
var (
	skipDirs  = []string{"openspec", ".claude", "scripts/attack"}
	skipFiles = []string{
		"AGENTS.md", "CLAUDE.md",
		"docs/roadmap.md", "docs/features.md", "docs/development.md", "docs/decisions.md", "docs/bot-check.md", "docs/security.md",
	}
)

// notForRepo возвращает те из путей, которые не должны отслеживаться.
func notForRepo(files []string) []string {
	var bad []string
	for _, f := range files {
		switch {
		case slices.Contains(skipFiles, f):
		case strings.Contains(path.Base(f), "release-check"):
		case underAny(f, skipDirs):
		default:
			continue
		}
		bad = append(bad, f)
	}
	return bad
}

func underAny(f string, dirs []string) bool {
	for _, d := range dirs {
		if f == d || strings.HasPrefix(f, d+"/") || strings.HasPrefix(f, d+".") {
			return true
		}
	}
	return false
}

func TestNotForRepoFindsPlanted(t *testing.T) {
	planted := []string{
		"openspec/changes/x/tasks.md", ".claude/settings.json", "AGENTS.md", "CLAUDE.md",
		"docs/roadmap.md", "docs/features.md", "docs/development.md", "docs/decisions.md", "docs/bot-check.md",
		"docs/security.md", "scripts/attack/main.go", "scripts/attack.sh", "docs/release-check.md", "release-check.md",
	}
	fine := []string{"README.md", "SECURITY.md", "docs/install.md", "docs/add-gateway.md", "core/core.go", "release/release.go"}
	got := notForRepo(append(slices.Clone(planted), fine...))
	if !slices.Equal(got, planted) {
		t.Fatalf("найдено %v, ждали %v", got, planted)
	}
}

func TestRepoHasOnlyPublicFiles(t *testing.T) {
	if bad := notForRepo(tracked(t)); len(bad) > 0 {
		t.Fatalf("в репозитории лишние файлы: %v", bad)
	}
}
