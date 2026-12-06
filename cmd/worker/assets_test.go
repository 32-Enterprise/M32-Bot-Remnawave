package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Файлы админки в /assets/ закрыты тем же списком адресов и теми же воротами, что и сама админка; файлы кабинета открыты.
func TestAdminAssetsFollowAllowList(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	list := "203.0.113.0/24"
	open := true
	gate := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !open {
				http.NotFound(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	h := adminAssets(func() string { return list }, gate, ok)
	get := func(path, remote string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.RemoteAddr = remote
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	if c := get("/assets/admin-YKdZkKuA.js", "198.51.100.7:1"); c != 404 {
		t.Errorf("файл админки с чужого адреса: %d", c)
	}
	if c := get("/assets/admin-DSJyixAO.css", "198.51.100.7:1"); c != 404 {
		t.Errorf("стиль админки с чужого адреса: %d", c)
	}
	if c := get("/assets/admin-YKdZkKuA.js", "203.0.113.5:1"); c != 200 {
		t.Errorf("файл админки с разрешённого адреса: %d", c)
	}
	if c := get("/assets/app-BpnPGeLS.js", "198.51.100.7:1"); c != 200 {
		t.Errorf("файл кабинета: %d", c)
	}
	list = ""
	if c := get("/assets/admin-YKdZkKuA.js", "198.51.100.7:1"); c != 200 {
		t.Errorf("пустой список пускает всех: %d", c)
	}
	open = false
	if c := get("/assets/admin-YKdZkKuA.js", "198.51.100.7:1"); c != 404 {
		t.Errorf("файл админки без куки ворот: %d", c)
	}
	if c := get("/assets/app-BpnPGeLS.js", "198.51.100.7:1"); c != 200 {
		t.Errorf("файл кабинета без куки ворот: %d", c)
	}
}
