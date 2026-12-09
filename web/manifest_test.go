package web

import (
	"os"
	"strings"
	"testing"
)

// Страница кабинета ссылается на манифест и иконку, которые отдаёт сервер, иначе телефон не предложит «На экран Домой».
func TestAppPageLinksManifest(t *testing.T) {
	page, err := os.ReadFile("app/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`rel="manifest" href="/app/manifest.webmanifest"`, `rel="apple-touch-icon" href="/app/icon.png"`} {
		if !strings.Contains(string(page), want) {
			t.Errorf("в app/index.html нет %s", want)
		}
	}
	// theme-color вшивает сервер из палитры: свой в сборке встал бы первым, и браузер взял бы его.
	if strings.Contains(string(page), "theme-color") {
		t.Error("в app/index.html зашит theme-color")
	}
}
