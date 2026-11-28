package pay

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gatewaysWithoutFuzz возвращает кассы из корня pay (папки с Verify), у которых нет FuzzVerify в тестах.
func gatewaysWithoutFuzz(root string) ([]string, error) {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "gatewaytest" {
			continue
		}
		files, err := filepath.Glob(filepath.Join(root, d.Name(), "*.go"))
		if err != nil {
			return nil, err
		}
		hasVerify, hasFuzz := false, false
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			text := string(src)
			if strings.HasSuffix(f, "_test.go") {
				hasFuzz = hasFuzz || strings.Contains(text, "func FuzzVerify(")
			} else {
				hasVerify = hasVerify || strings.Contains(text, ") Verify(")
			}
		}
		if hasVerify && !hasFuzz {
			missing = append(missing, d.Name())
		}
	}
	return missing, nil
}

func TestEveryGatewayHasFuzz(t *testing.T) {
	missing, err := gatewaysWithoutFuzz(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Fatalf("у касс нет FuzzVerify: %v", missing)
	}
}

func TestGatewayWithoutFuzzIsFound(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("bare/bare.go", "package bare\nfunc (g *Gateway) Verify() {}\n")
	write("bare/bare_test.go", "package bare\n")
	write("fuzzed/fuzzed.go", "package fuzzed\nfunc (g *Gateway) Verify() {}\n")
	write("fuzzed/fuzzed_test.go", "package fuzzed\nfunc FuzzVerify(f *testing.F) {}\n")
	write("gatewaytest/x.go", "package gatewaytest\n")
	got, err := gatewaysWithoutFuzz(dir)
	if err != nil || len(got) != 1 || got[0] != "bare" {
		t.Fatalf("найдено %v %v, ждали [bare]", got, err)
	}
}
