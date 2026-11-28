package repocheck

import (
	"os"
	"strings"
	"testing"
)

func TestSecurityPolicyLinkedFromReadme(t *testing.T) {
	policy, err := os.ReadFile("../SECURITY.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Security Advisories", "рабочих дней"} {
		if !strings.Contains(string(policy), want) {
			t.Errorf("в SECURITY.md нет %q", want)
		}
	}
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "(SECURITY.md)") {
		t.Error("README не ссылается на SECURITY.md")
	}
}
