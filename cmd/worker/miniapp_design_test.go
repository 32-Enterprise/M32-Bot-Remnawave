package main

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

// Загруженный архив раздаётся процессом с /design/<sha>/: страница во фрейм с песочницей и источниками своего
// адреса, ссылкой 404 с той же песочницей.
func TestDesignServed(t *testing.T) {
	a := secureApp(t)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{"dist/index.html": "<p>свой</p>", "dist/app.js": "console.log(1)"} {
		w, err := zw.Create(name)
		if err == nil {
			_, err = w.Write([]byte(body))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	d, err := a.core.UploadDesign(context.Background(), a.core.ConsoleActor(), buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	get := func(path, dest string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Sec-Fetch-Dest", dest)
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		return rec
	}
	page := "/design/" + d.SHA + "/index.html"
	rec := get(page, "iframe")
	csp := rec.Header().Get("Content-Security-Policy")
	if rec.Code != 200 || rec.Body.String() != "<p>свой</p>" || !strings.Contains(csp, "script-src https://bot.example.com/design/"+d.SHA+"/ ") ||
		!strings.Contains(csp, "frame-ancestors https://bot.example.com https://web.telegram.org") {
		t.Fatalf("страница во фрейме: %d %q %q", rec.Code, rec.Body, csp)
	}
	if rec := get("/design/"+d.SHA+"/app.js", "script"); rec.Code != 200 || rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("скрипт: %d %v", rec.Code, rec.Header())
	}
	if rec := get(page, "document"); rec.Code != 404 || !strings.HasPrefix(rec.Header().Get("Content-Security-Policy"), "sandbox ") {
		t.Fatalf("страница ссылкой: %d %v", rec.Code, rec.Header())
	}
}
