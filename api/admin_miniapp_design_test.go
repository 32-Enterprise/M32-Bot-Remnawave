package api

import (
	"archive/zip"
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// zipOf собирает архив из пар «путь, содержимое».
func zipOf(t *testing.T, pairs ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i+1 < len(pairs); i += 2 {
		w, err := zw.Create(pairs[i])
		if err == nil {
			_, err = w.Write([]byte(pairs[i+1]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func asZip(r *http.Request) { r.Header.Set("Content-Type", "application/zip") }

// Архивы своего дизайна в разделе «Mini App»: загрузка телом application/zip с проверкой, список с пределами
// и отметкой активного, «Сделать активным». Отказы с кодом и подсказкой, плохой архив ничего не пишет.
func TestAdminDesignArchives(t *testing.T) {
	e := newAdminEnv(t)
	golden(t, "admin_designs_empty", e.get(e.owner, "/api/admin/miniapp/designs").Body.Bytes())

	good := zipOf(t, "dist/index.html", `<script type="module" src="./app.js"></script>`, "dist/app.js", "console.log(1)")
	rec := e.upload(e.owner, DesignUploadPath, good, asZip)
	if rec.Code != 200 {
		t.Fatalf("загрузка: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_design_uploaded", rec.Body.Bytes())
	var up AdminDesignArchive
	decode(t, rec, &up)

	helper := e.helper(77, core.PermStats)
	cases := []struct {
		name   string
		cookie string
		body   []byte
		change func(*http.Request)
		code   int
		err    string
		detail string
	}{
		{"больше 5 МБ", e.owner, make([]byte, 7<<20), asZip, 413, "E7060", "5 МБ"},
		{"больше 5 МБ без длины", e.owner, make([]byte, 7<<20), func(r *http.Request) { asZip(r); r.ContentLength = -1 }, 413, "E7060", "5 МБ"},
		{"исполняемый файл", e.owner, zipOf(t, "index.html", "<p>", "run.sh", "x"), asZip, 400, "E7062", "«run.sh»"},
		{"сборка Vite с base /", e.owner, zipOf(t, "index.html", `<script src="/assets/a.js"></script>`), asZip, 400, "E7064", "base: './'"},
		{"не zip", e.owner, []byte("hello"), asZip, 400, "E7061", ""},
		{"тип JSON", e.owner, good, func(r *http.Request) { r.Header.Set("Content-Type", "application/json") }, 400, "E1003", "application/zip"},
		{"тип бэкапа", e.owner, good, nil, 403, "E1002", ""},
		{"без X-Worker", e.owner, good, func(r *http.Request) { asZip(r); r.Header.Del("X-Worker") }, 403, "E1002", ""},
		{"помощник", helper, good, asZip, 403, "E6009", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := e.st.Fingerprint()
			rec := e.upload(tc.cookie, DesignUploadPath, tc.body, tc.change)
			var b ErrorBody
			decode(t, rec, &b)
			if rec.Code != tc.code || b.Code != tc.err || !strings.Contains(b.Detail, tc.detail) {
				t.Fatalf("%d %+v", rec.Code, b)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("отказ что-то записал")
			}
		})
	}

	if rec := e.post(e.owner, "/api/admin/miniapp/designs/activate", `{"sha":"`+strings.Repeat("0", 64)+`"}`); rec.Code != 404 {
		t.Fatalf("незнакомый архив: %d %s", rec.Code, rec.Body)
	}
	rec = e.post(e.owner, "/api/admin/miniapp/designs/activate", `{"sha":"`+up.SHA+`"}`)
	if rec.Code != 200 {
		t.Fatalf("включение: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_designs", rec.Body.Bytes())
	var list AdminDesignArchives
	decode(t, rec, &list)
	if len(list.Items) != 1 || !list.Items[0].Active || e.cfg.String("app.design_sha") != up.SHA {
		t.Fatalf("список после включения: %+v", list)
	}
}
