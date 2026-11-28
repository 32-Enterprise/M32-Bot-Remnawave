package apps

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// Стиль страницы-ответа разрешён собственной политикой по хэшу: ни inline-стиля вне политики, ни 'unsafe-inline'.
func TestPageStyleAllowedByOwnCSP(t *testing.T) {
	rec := httptest.NewRecorder()
	page(rec, 404, "Ссылка устарела <b>")
	csp := rec.Header().Get("Content-Security-Policy")
	body := rec.Body.String()
	if strings.Contains(csp, "unsafe-inline") || !strings.Contains(csp, "default-src 'none'") {
		t.Fatalf("политика: %q", csp)
	}
	if strings.Contains(body, ` style="`) {
		t.Fatalf("в теле стиль в атрибуте, политика его не разрешит: %s", body)
	}
	m := regexp.MustCompile(`<style>(.*?)</style>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("в теле нет <style>: %s", body)
	}
	sum := sha256.Sum256([]byte(m[1]))
	if want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"; !strings.Contains(csp, want) {
		t.Fatalf("в политике нет хэша стиля %s: %q", want, csp)
	}
	if strings.Contains(body, "<b>") {
		t.Fatal("текст не экранирован")
	}
}
