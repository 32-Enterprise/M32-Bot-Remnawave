package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/migratetest"
)

const migUUID = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"

// upload шлёт файл бэкапа как его шлёт страница: тело как есть, application/octet-stream и X-Worker.
func (e *adminEnv) upload(cookie, target string, body []byte, change func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", target, bytes.NewReader(body))
	req.RemoteAddr = adminIP
	req.Header.Set("User-Agent", "test")
	req.Header.Set("Cookie", cookie)
	req.Header.Set("X-Worker", "1")
	req.Header.Set("Content-Type", "application/octet-stream")
	if change != nil {
		change(req)
	}
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, req)
	return rec
}

// leftBackups это сколько файлов лежит в каталоге бэкапов переезда.
func (e *adminEnv) leftBackups() int {
	list, err := os.ReadDir(e.backups)
	if err != nil && !os.IsNotExist(err) {
		e.t.Fatal(err)
	}
	return len(list)
}

func (e *adminEnv) migPanel() {
	e.panel.AddListed(core.PanelEntry{Ref: migUUID, Username: "ivan", Status: "ACTIVE", ExpireAt: adminT0.AddDate(1, 0, 0),
		CreatedAt: adminT0, SubURL: "https://sub.example/abc", TrafficBytes: 100 << 30, Devices: 3, Reset: "NO_RESET"})
}

// Владелец загружает бэкап и видит пробный отчёт, файл сразу убран; применение ждёт «Да», после него переезд идёт
// по сохранённому файлу, и файл убирается.
func TestAdminMigratePreviewAndApply(t *testing.T) {
	e := newAdminEnv(t)
	e.migPanel()
	backup := migratetest.Bedolaga(t, migUUID)
	rec := e.upload(e.owner, "/api/admin/migrate/preview?source=bedolaga", backup, nil)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_migrate_preview", rec.Body.Bytes())
	if _, err := e.c.UserByTg(contextBG, 7001); err == nil {
		t.Fatal("пробный прогон завёл абонента")
	}
	if n := e.leftBackups(); n != 0 {
		t.Fatalf("после пробного прогона осталось файлов: %d", n)
	}

	rec = e.upload(e.owner, "/api/admin/migrate/apply?source=bedolaga", backup, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pending":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if _, err := e.c.UserByTg(contextBG, 7001); err == nil {
		t.Fatal("абонент заведён до «Да»")
	}
	if n := e.leftBackups(); n != 1 {
		t.Fatalf("файл заявки: %d", n)
	}
	e.confirmLast(true)
	u, err := e.c.UserByTg(contextBG, 7001)
	if err != nil || u.Balance != 15050 {
		t.Fatalf("после «Да»: %+v %v", u, err)
	}
	if n := e.leftBackups(); n != 0 {
		t.Fatalf("после переезда осталось файлов: %d", n)
	}

	rec = e.upload(e.owner, "/api/admin/migrate/preview?source=remnashop", migratetest.Remnashop(migUUID), nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"remnashop"`) {
		t.Fatalf("remnashop: %d %s", rec.Code, rec.Body)
	}
}

// Отказы: помощник, неверный бот, битый файл, файл больше предела, тело без длины, загрузка не со страницы.
// Ни один не оставляет файла и не заводит абонентов.
func TestAdminMigrateRefused(t *testing.T) {
	e := newAdminEnv(t)
	e.migPanel()
	backup := migratetest.Bedolaga(t, migUUID)
	h := e.helper(91, core.PermUsers, core.PermGrant, core.PermStats)
	cases := []struct {
		name   string
		cookie string
		target string
		body   []byte
		change func(*http.Request)
		status int
		code   string
	}{
		{"помощник: пробный прогон", h, "/api/admin/migrate/preview?source=bedolaga", backup, nil, 403, "E6009"},
		{"помощник: применение", h, "/api/admin/migrate/apply?source=bedolaga", backup, nil, 403, "E6009"},
		{"неверный бот", e.owner, "/api/admin/migrate/preview?source=jolymmiles", backup, nil, 400, "E1003"},
		{"бот не указан", e.owner, "/api/admin/migrate/apply", backup, nil, 400, "E1003"},
		{"битый файл", e.owner, "/api/admin/migrate/preview?source=bedolaga", []byte("\x1f\x8bне архив"), nil, 400, "E1057"},
		{"битый файл: применение", e.owner, "/api/admin/migrate/apply?source=remnashop", []byte("просто текст"), nil, 400, "E1057"},
		{"больше предела", e.owner, "/api/admin/migrate/preview?source=bedolaga", backup,
			func(r *http.Request) { r.ContentLength = core.MaxBotBackup + 1 }, 413, "E1058"},
		{"без длины", e.owner, "/api/admin/migrate/apply?source=bedolaga", backup,
			func(r *http.Request) { r.ContentLength = -1 }, 400, "E1003"},
		{"пустой файл", e.owner, "/api/admin/migrate/preview?source=bedolaga", nil, nil, 400, "E1003"},
		{"без X-Worker", e.owner, "/api/admin/migrate/preview?source=bedolaga", backup,
			func(r *http.Request) { r.Header.Del("X-Worker") }, 403, "E1002"},
		{"форма с чужого сайта", e.owner, "/api/admin/migrate/apply?source=bedolaga", backup,
			func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 403, "E1002"},
	}
	for _, c := range cases {
		rec := e.upload(c.cookie, c.target, c.body, c.change)
		if rec.Code != c.status || errCode(t, rec) != c.code {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
		if n := e.leftBackups(); n != 0 {
			t.Errorf("%s: остался файл", c.name)
		}
	}
	if _, err := e.c.UserByTg(contextBG, 7001); err == nil {
		t.Fatal("отказ завёл абонента")
	}
	// Файл другого вида на прочих адресах админки не принимается: там только JSON.
	if rec := e.upload(e.owner, "/api/admin/import/preview", []byte("{}"), nil); rec.Code != 403 {
		t.Fatalf("файл на адрес JSON: %d", rec.Code)
	}
}

func TestAdminMigrateBrokenDetail(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.upload(e.owner, "/api/admin/migrate/preview?source=remnashop", []byte("COPY public.customer (id) FROM stdin;\n1\n\\.\n"), nil)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "это точно бэкап remnashop") {
		t.Fatalf("пояснение к битому файлу: %d %s", rec.Code, rec.Body)
	}
}
