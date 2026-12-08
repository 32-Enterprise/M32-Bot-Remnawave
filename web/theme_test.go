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

// Свой дизайн приходит кабинету двумя метатегами: источник и адрес страницы для фрейма. Адрес архива только путь
// /design/<sha>/index.html, адрес хостинга только https без кавычек и угловых скобок; неподходящий не вшивается
// совсем, и кабинет рисует встроенный вид. Админке метатеги не нужны.
func TestDesignMeta(t *testing.T) {
	sha := strings.Repeat("ab", 32)
	archive := `<meta name="worker-design-source" content="archive"><meta name="worker-design-url" content="/design/` + sha + `/index.html">`
	cases := []struct {
		name string
		d    DesignSource
		want string
	}{
		{"архив", DesignSource{"archive", "/design/" + sha + "/index.html"}, archive},
		{"хостинг", DesignSource{"url", "https://design.example.org/a/?v=1&x=2"},
			`<meta name="worker-design-source" content="url"><meta name="worker-design-url" content="https://design.example.org/a/?v=1&amp;x=2">`},
		{"нет дизайна", DesignSource{}, ""},
		{"архив чужим путём", DesignSource{"archive", "https://evil.example/x"}, ""},
		{"архив без страницы", DesignSource{"archive", "/design/" + sha + "/"}, ""},
		{"хостинг http", DesignSource{"url", "http://design.example.org/"}, ""},
		{"хостинг без хоста", DesignSource{"url", "https:///x"}, ""},
		{"хостинг с кавычкой", DesignSource{"url", `https://design.example.org/"><script>`}, ""},
		{"хостинг с логином", DesignSource{"url", "https://a:b@design.example.org/"}, ""},
		{"чужой источник", DesignSource{"zip", "/design/" + sha + "/index.html"}, ""},
	}
	for _, tc := range cases {
		th := goodTheme()
		th.Design = tc.d
		body := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
		if tc.want != "" && !strings.Contains(body, tc.want) {
			t.Errorf("%s: метатегов нет: %s", tc.name, body)
		}
		if tc.want == "" && strings.Contains(body, "worker-design") {
			t.Errorf("%s: вшито непроверенное: %s", tc.name, body)
		}
		if admin := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Body.String(); strings.Contains(admin, "worker-design") {
			t.Errorf("метатег дизайна в админке: %s", admin)
		}
	}
}

// CSP кабинета пускает во фрейм только свой дизайн: архив только с /design/ своего адреса, свой хостинг ровно его
// источник. Без своего дизайна frame-src нет, как раньше; админке он не ставится.
func TestDesignFrame(t *testing.T) {
	sha := strings.Repeat("ab", 32)
	archive := DesignSource{"archive", "/design/" + sha + "/index.html"}
	cases := []struct {
		name   string
		d      DesignSource
		origin string
		want   string
	}{
		{"архив", archive, "https://bot.example.com", "frame-src https://bot.example.com/design/"},
		{"архив без адреса сервиса", archive, "", "frame-src 'self'"},
		{"архив с адресом не той формы", archive, "https://bot.example.com;x", "frame-src 'self'"},
		{"хостинг", DesignSource{"url", "https://design.example.org/a/b?x=1"}, "https://bot.example.com", "frame-src https://design.example.org"},
		{"хостинг с портом", DesignSource{"url", "https://Design.Example.org:8443/"}, "", "frame-src https://Design.Example.org:8443"},
		{"хостинг с точкой с запятой", DesignSource{"url", "https://design.example.org;script-src/"}, "https://bot.example.com", ""},
		{"нет дизайна", DesignSource{}, "https://bot.example.com", ""},
	}
	for _, tc := range cases {
		th := goodTheme()
		th.Design, th.Origin = tc.d, tc.origin
		csp := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Header().Get("Content-Security-Policy")
		if !strings.HasPrefix(csp, appCSP+"; ") {
			t.Errorf("%s: CSP кабинета потеряна: %q", tc.name, csp)
		}
		if tc.want != "" && !strings.Contains(csp, "; "+tc.want+";") {
			t.Errorf("%s: ждали %q в %q", tc.name, tc.want, csp)
		}
		if tc.want == "" && strings.Contains(csp, "frame-src") {
			t.Errorf("%s: лишний frame-src: %q", tc.name, csp)
		}
		if admin := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Header().Get("Content-Security-Policy"); strings.Contains(admin, "frame-src") {
			t.Errorf("%s: frame-src в админке: %q", tc.name, admin)
		}
	}
}

// Админка пускает во фрейм превью свои архивы и ровно источник своего хостинга из app.design_url, при любом виде
// кабинета: владелец смотрит хостинг до включения «Своего». Адрес не той формы в CSP не попадает.
func TestAdminDesignFrame(t *testing.T) {
	cases := []struct {
		name, hosting, want string
	}{
		{"хостинг", "https://design.example.org/a/b?x=1", "; frame-src 'self' https://design.example.org"},
		{"хостинг с портом", "https://Design.Example.org:8443/", "; frame-src 'self' https://Design.Example.org:8443"},
		{"нет адреса", "", ""},
		{"http", "http://design.example.org/", ""},
		{"точка с запятой", "https://design.example.org;script-src/", ""},
		{"пробел", "https://design.example.org/ x", ""},
		{"логин", "https://a:b@design.example.org/", ""},
	}
	for _, tc := range cases {
		th := goodTheme()
		th.Hosting = tc.hosting
		csp := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Header().Get("Content-Security-Policy")
		if !strings.HasPrefix(csp, adminCSP) {
			t.Errorf("%s: CSP админки потеряна: %q", tc.name, csp)
		}
		got := strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(csp, adminCSP), "; style-src", 2)[0], ";")
		if got != tc.want {
			t.Errorf("%s: frame-src %q, ждали %q (%q)", tc.name, got, tc.want, csp)
		}
		if app := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Header().Get("Content-Security-Policy"); strings.Contains(app, "frame-src") {
			t.Errorf("%s: хостинг без вида «Свой» попал в CSP кабинета: %q", tc.name, app)
		}
	}
}
