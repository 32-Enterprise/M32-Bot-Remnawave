package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	testOrigin = "https://bot.example.com"
	testSHA    = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

// testSite это сервер с архивом testSHA, SDK из sdk и прочими адресами, которые отвечают 418.
func testSite(sdk fstest.MapFS) http.Handler {
	files := map[string]DesignFile{
		"index.html":       {Data: []byte("<!doctype html><p>свой</p>"), Type: "text/html; charset=utf-8"},
		"assets/app.js":    {Data: []byte("console.log(1)"), Type: "text/javascript; charset=utf-8"},
		"fonts/a.woff2":    {Data: []byte("wOF2"), Type: "font/woff2"},
		"img/logo.svg":     {Data: []byte("<svg/>"), Type: "image/svg+xml"},
		"pages/index.html": {Data: []byte("<p>вложенная</p>"), Type: "text/html; charset=utf-8"},
		"pages/About.HTML": {Data: []byte("<p>о нас</p>"), Type: "text/html; charset=utf-8"},
		"img/Logo.SVG":     {Data: []byte("<svg/>"), Type: "image/svg+xml"},
	}
	design := func(_ context.Context, sha, name string) (DesignFile, bool) {
		if sha != testSHA {
			return DesignFile{}, false
		}
		f, ok := files[name]
		return f, ok
	}
	other := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	return withDesign(design, sdk, testOrigin, other)
}

func designReq(h http.Handler, method, path, dest string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if dest != "" {
		req.Header.Set("Sec-Fetch-Dest", dest)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Каждый ответ под /design/, в том числе 404 и отказ метода, несёт заголовки песочницы: CSP с sandbox и полным
// адресом архива вместо 'self', frame-ancestors своего домена и Telegram Web, CORS без учётных данных, без
// X-Frame-Options. HTML отдаётся только во фрейм или без Sec-Fetch-Dest, файлы с вечным кэшем.
func TestDesignHeaders(t *testing.T) {
	h := testSite(fstest.MapFS{})
	dir := "/design/" + testSHA + "/"
	html, js := "text/html; charset=utf-8", "text/javascript; charset=utf-8"
	cases := []struct {
		name, method, path, dest string
		code                     int
		typ, cache               string
		sources                  bool // в CSP есть источники архива
	}{
		{"страница во фрейме", "GET", dir + "index.html", "iframe", 200, html, forever, true},
		{"адрес папки во фрейме", "GET", dir, "iframe", 200, html, forever, true},
		{"вложенная папка", "GET", dir + "pages/", "iframe", 200, html, forever, true},
		{"страница без Sec-Fetch-Dest", "GET", dir + "index.html", "", 200, html, forever, true},
		{"страница ссылкой", "GET", dir + "index.html", "document", 404, "", "no-store", true},
		{"страница во вложенном окне", "GET", dir, "frame", 404, "", "no-store", true},
		{"страница скриптом", "GET", dir + "index.html", "script", 404, "", "no-store", true},
		{"модуль", "GET", dir + "assets/app.js", "script", 200, js, forever, true},
		{"скрипт ссылкой", "GET", dir + "assets/app.js", "document", 200, js, forever, true},
		{"шрифт", "GET", dir + "fonts/a.woff2", "font", 200, "font/woff2", forever, true},
		{"svg картинкой", "GET", dir + "img/logo.svg", "image", 200, "image/svg+xml", forever, true},
		{"svg ссылкой", "GET", dir + "img/logo.svg", "document", 404, "", "no-store", true},
		{"страница ссылкой, заглавное расширение", "GET", dir + "pages/About.HTML", "document", 404, "", "no-store", true},
		{"страница во фрейме, заглавное расширение", "GET", dir + "pages/About.HTML", "iframe", 200, html, forever, true},
		{"svg ссылкой, заглавное расширение", "GET", dir + "img/Logo.SVG", "document", 404, "", "no-store", true},
		{"svg картинкой, заглавное расширение", "GET", dir + "img/Logo.SVG", "image", 200, "image/svg+xml", forever, true},
		{"HEAD", "HEAD", dir + "assets/app.js", "", 200, js, forever, true},
		{"нет файла", "GET", dir + "nope.js", "script", 404, "", "no-store", true},
		{"регистр пути", "GET", dir + "ASSETS/app.js", "", 404, "", "no-store", true},
		{"выход наверх", "GET", dir + "assets/../index.html", "iframe", 404, "", "no-store", true},
		{"точка в пути", "GET", dir + "./index.html", "iframe", 404, "", "no-store", true},
		{"двойная черта", "GET", dir + "/index.html", "iframe", 404, "", "no-store", true},
		{"обратная косая", "GET", dir + `assets\app.js`, "", 404, "", "no-store", true},
		{"без черты после sha", "GET", "/design/" + testSHA, "iframe", 404, "", "no-store", true},
		{"чужой sha", "GET", "/design/" + strings.Repeat("f", 64) + "/index.html", "iframe", 404, "", "no-store", false},
		{"sha не той формы", "GET", "/design/ABC/index.html", "iframe", 404, "", "no-store", false},
		{"префикс с чертой", "GET", "/design/", "", 404, "", "no-store", false},
		{"префикс без черты", "GET", "/design", "", 404, "", "no-store", false},
		{"запись", "POST", dir + "index.html", "", 405, "", "no-store", true},
		{"OPTIONS", "OPTIONS", dir + "assets/app.js", "", 405, "", "no-store", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := designReq(h, tc.method, tc.path, tc.dest)
			hd := rec.Header()
			if rec.Code != tc.code {
				t.Fatalf("код %d, ждали %d", rec.Code, tc.code)
			}
			if tc.typ != "" && hd.Get("Content-Type") != tc.typ {
				t.Errorf("Content-Type %q", hd.Get("Content-Type"))
			}
			if hd.Get("Cache-Control") != tc.cache {
				t.Errorf("Cache-Control %q, ждали %q", hd.Get("Cache-Control"), tc.cache)
			}
			checkSandbox(t, hd)
			csp, base := hd.Get("Content-Security-Policy"), testOrigin+dir
			if strings.Contains(csp, base) != tc.sources {
				t.Errorf("источники архива в CSP: %q", csp)
			}
			if tc.sources && !strings.Contains(csp, "script-src "+base+" ") {
				t.Errorf("скрипты не с адреса архива: %q", csp)
			}
		})
	}
}

// checkSandbox проверяет заголовки песочницы, общие для всех ответов /design/ и /design-sdk/.
func checkSandbox(t *testing.T, hd http.Header) {
	t.Helper()
	csp := hd.Get("Content-Security-Policy")
	if !strings.HasPrefix(csp, "sandbox allow-scripts allow-forms;") {
		t.Errorf("CSP не начинается с sandbox: %q", csp)
	}
	for _, want := range []string{"default-src 'none'", "form-action 'none'", "base-uri 'none'", "frame-src 'none'",
		"frame-ancestors " + testOrigin + " https://web.telegram.org"} {
		if !strings.Contains(csp, want) {
			t.Errorf("в CSP нет %q: %q", want, csp)
		}
	}
	for _, bad := range []string{"'self'", "allow-same-origin", "allow-popups", "allow-top-navigation", "allow-modals", "/api/", "/app/"} {
		if strings.Contains(csp, bad) {
			t.Errorf("в CSP лишнее %q: %q", bad, csp)
		}
	}
	if hd.Get("Access-Control-Allow-Origin") != "*" || hd.Get("Access-Control-Allow-Credentials") != "" {
		t.Errorf("CORS: %q %q", hd.Get("Access-Control-Allow-Origin"), hd.Get("Access-Control-Allow-Credentials"))
	}
	if hd.Get("X-Frame-Options") != "" || hd.Get("X-Content-Type-Options") != "nosniff" || hd.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("XFO %q, nosniff %q, Referrer-Policy %q", hd.Get("X-Frame-Options"), hd.Get("X-Content-Type-Options"), hd.Get("Referrer-Policy"))
	}
	if hd.Get("Cross-Origin-Resource-Policy") != "" {
		t.Error("CORP закрыл бы файлы от песочницы")
	}
}

// SDK своего дизайна раздаётся из сборки фронта с теми же заголовками песочницы. Нет файла или сборки SDK: 404
// с ними же. Остальные адреса идут дальше без заголовков песочницы.
func TestDesignSDK(t *testing.T) {
	h := testSite(fstest.MapFS{"worker-design.js": {Data: []byte("export {}")}, "worker-design.d.ts": {Data: []byte("export {}")},
		".hidden.js": {Data: []byte("x")}, "sub/x.js": {Data: []byte("x")}, "notes.md": {Data: []byte("x")}})
	cases := []struct {
		path  string
		code  int
		typ   string
		cache string
	}{
		{"/design-sdk/worker-design.js", 200, "text/javascript; charset=utf-8", "no-cache"},
		{"/design-sdk/worker-design.d.ts", 200, "text/plain; charset=utf-8", "no-cache"},
		{"/design-sdk/worker-design.iife.js", 404, "", "no-store"},
		{"/design-sdk/.hidden.js", 404, "", "no-store"},
		{"/design-sdk/sub/x.js", 404, "", "no-store"},
		{"/design-sdk/../x.js", 404, "", "no-store"},
		{"/design-sdk/notes.md", 404, "", "no-store"},
		{"/design-sdk/", 404, "", "no-store"},
		{"/design-sdk", 404, "", "no-store"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rec := designReq(h, "GET", tc.path, "script")
			hd := rec.Header()
			if rec.Code != tc.code || (tc.typ != "" && hd.Get("Content-Type") != tc.typ) || hd.Get("Cache-Control") != tc.cache {
				t.Fatalf("%d %q %q", rec.Code, hd.Get("Content-Type"), hd.Get("Cache-Control"))
			}
			checkSandbox(t, hd)
		})
	}
	if rec := designReq(testSite(fstest.MapFS{}), "GET", "/design-sdk/worker-design.js", "script"); rec.Code != 404 {
		t.Fatalf("без сборки SDK: %d", rec.Code)
	}
	for _, p := range []string{"/designer", "/design-sdkx", "/app/", "/"} {
		if rec := designReq(h, "GET", p, ""); rec.Code != http.StatusTeapot || rec.Header().Get("Content-Security-Policy") != "" {
			t.Errorf("%s: %d %v", p, rec.Code, rec.Header())
		}
	}
	rec := designReq(WithDesign(func(context.Context, string, string) (DesignFile, bool) { return DesignFile{}, false }, testOrigin,
		http.NotFoundHandler()), "GET", "/design-sdk/worker-design.js", "script")
	if rec.Code != 404 && rec.Code != 200 {
		t.Fatalf("SDK из вшитой сборки: %d", rec.Code)
	}
	checkSandbox(t, rec.Header())
}
