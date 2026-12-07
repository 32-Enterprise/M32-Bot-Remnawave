package web

import (
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func page() fstest.MapFS {
	fs := built()
	fs["app/index.html"] = &fstest.MapFile{Data: []byte("<html><head><title>к</title></head><body>кабинет</body></html>")}
	fs["admin/index.html"] = &fstest.MapFile{Data: []byte("<html><head></head><body>админка</body></html>")}
	return fs
}

func goodTheme() Theme {
	return Theme{
		Light: []Var{{"bg", "#f3f0ea"}, {"accent-text", "#ffffff"}},
		Dark:  []Var{{"bg", "#121413"}, {"accent-text", "#0b1f17"}},
	}
}

// Палитра вшивается в страницу кабинета и админки стилем перед </head>, CSP пускает ровно этот стиль по хэшу.
func TestThemeInjected(t *testing.T) {
	h := newHandler(page(), goodTheme)
	css := ":root{--bg:#f3f0ea;--accent-text:#ffffff}" +
		":root[data-theme='dark']{--bg:#121413;--accent-text:#0b1f17}" +
		"@media (prefers-color-scheme: dark){:root:not([data-theme]){--bg:#121413;--accent-text:#0b1f17}}"
	sum := sha256.Sum256([]byte(css))
	hash := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	for path, base := range map[string]string{"/app/": appCSP, "/admin/": adminCSP} {
		rec := get(h, "GET", path)
		body := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(body, "<style>"+css+"</style></head>") {
			t.Fatalf("%s: стиль не вшит: %d %s", path, rec.Code, body)
		}
		if got := rec.Header().Get("Content-Security-Policy"); got != base+"; style-src 'self' "+hash {
			t.Errorf("%s: CSP %q", path, got)
		}
	}
	// Файлы сборки не трогаются, HEAD отвечает без тела.
	if rec := get(h, "GET", "/assets/app-DkQ3xYzA.css"); rec.Body.String() != "body{}" {
		t.Errorf("файл сборки изменён: %q", rec.Body)
	}
	if rec := get(h, "HEAD", "/app/"); rec.Code != 200 || rec.Body.Len() != 0 {
		t.Errorf("HEAD: %d %q", rec.Code, rec.Body)
	}
}

// Вшивается только проверенное: имя переменной из [a-z0-9-], значение строго #rrggbb. Одно чужое значение
// отменяет всю вставку, страница и CSP остаются прежними.
func TestThemeRejectsUnsafe(t *testing.T) {
	cases := []struct {
		name string
		v    Var
	}{
		{"закрытие стиля", Var{"bg", "#fff</style><script>alert(1)</script>"}},
		{"имя цвета", Var{"bg", "red"}},
		{"короткий hex", Var{"bg", "#fff"}},
		{"большие буквы", Var{"bg", "#FFFFFF"}},
		{"точка с запятой в имени", Var{"bg;color:red", "#ffffff"}},
		{"пустое имя", Var{"", "#ffffff"}},
		{"длинное имя", Var{strings.Repeat("a", 40), "#ffffff"}},
		{"перевод строки", Var{"bg", "#ffffff\n"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			th := goodTheme()
			th.Dark = append(th.Dark, tc.v)
			rec := get(newHandler(page(), func() Theme { return th }), "GET", "/app/")
			if strings.Contains(rec.Body.String(), "<style") || rec.Header().Get("Content-Security-Policy") != appCSP {
				t.Errorf("вшито непроверенное: %s %q", rec.Body, rec.Header().Get("Content-Security-Policy"))
			}
			if !strings.Contains(rec.Body.String(), "кабинет") {
				t.Errorf("страница не отдана: %s", rec.Body)
			}
		})
	}
	// Пустая палитра и страница без </head> тоже без вставки.
	empty := get(newHandler(page(), func() Theme { return Theme{} }), "GET", "/app/")
	noHead := get(newHandler(built(), goodTheme), "GET", "/app/")
	for _, rec := range []string{empty.Body.String(), noHead.Body.String()} {
		if strings.Contains(rec, "<style") {
			t.Errorf("вставка без палитры или без </head>: %s", rec)
		}
	}
}

// Разбор палитры перед вставкой на любом входе: либо отказ, либо стиль без знаков, которыми можно выйти из
// <style> или из значения CSS.
func FuzzThemeStyle(f *testing.F) {
	f.Add("bg", "#f3f0ea")
	f.Add("bg", "#fff</style>")
	f.Add("a-b", "#0a0b0c")
	f.Fuzz(func(t *testing.T, name, hex string) {
		css, ok := themeStyle(Theme{Light: []Var{{name, hex}}, Dark: []Var{{name, hex}}})
		if !ok {
			return
		}
		if strings.ContainsAny(css, "<>\"\\\n\r&") || !strings.Contains(css, "--"+name+":"+hex) {
			t.Fatalf("%q %q: %q", name, hex, css)
		}
	})
}

// Кабинет получает настройку полного экрана Mini App метатегом: скрипт читает её до запроса /api/app/me.
// Метатег не зависит от палитры, админке он не нужен.
func TestFullscreenMeta(t *testing.T) {
	for _, on := range []bool{true, false} {
		th := goodTheme()
		th.Fullscreen = on
		want := `<meta name="worker-fullscreen" content="` + strconv.FormatBool(on) + `">`
		rec := get(newHandler(page(), func() Theme { return th }), "GET", "/app/")
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("полный экран %v: метатега нет: %s", on, rec.Body)
		}
		if rec := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/"); strings.Contains(rec.Body.String(), "worker-fullscreen") {
			t.Errorf("метатег в админке: %s", rec.Body)
		}
	}
	rec := get(newHandler(page(), func() Theme { return Theme{} }), "GET", "/app/")
	if !strings.Contains(rec.Body.String(), `<meta name="worker-fullscreen" content="false"></head>`) {
		t.Errorf("без палитры метатега нет: %s", rec.Body)
	}
}

// Вид кабинета приходит метатегом рядом с полным экраном: скрипт ставит его на корень до первой отрисовки.
// В метатег идёт только имя из строчных латинских букв, иначе метатега нет и кабинет берёт вид по умолчанию.
func TestStyleMeta(t *testing.T) {
	cases := []struct{ style, want string }{
		{"wallet", `<meta name="worker-style" content="wallet">`},
		{"aura", `<meta name="worker-style" content="aura">`},
		{`card"><script>`, ""},
		{"Card", ""},
		{"", ""},
		{strings.Repeat("a", 40), ""},
	}
	for _, tc := range cases {
		th := goodTheme()
		th.Style = tc.style
		body := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
		if tc.want != "" && !strings.Contains(body, tc.want) {
			t.Errorf("%q: метатега нет: %s", tc.style, body)
		}
		if tc.want == "" && strings.Contains(body, "worker-style") {
			t.Errorf("%q: вшито непроверенное: %s", tc.style, body)
		}
		if admin := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Body.String(); strings.Contains(admin, "worker-style") {
			t.Errorf("метатег вида в админке: %s", admin)
		}
	}
}
