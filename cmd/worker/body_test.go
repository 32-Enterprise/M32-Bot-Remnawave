package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/core"
)

// Тело запроса до 1 МБ, архиву своего дизайна до 5 МБ и только на его адрес и метод: дальше предела не читается.
func TestBodyLimit(t *testing.T) {
	h := bodyLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			http.Error(w, "big", http.StatusRequestEntityTooLarge)
			return
		}
		_, _ = w.Write([]byte(strconv.FormatInt(n, 10)))
	}))
	cases := []struct {
		name, method, path string
		size               int
		ok                 bool
	}{
		{"обычный запрос в пределе", "POST", "/api/app/buy", maxBody, true},
		{"обычный запрос больше", "POST", "/api/app/buy", maxBody + 1, false},
		{"архив 3 МБ", "POST", api.DesignUploadPath, 3 << 20, true},
		{"архив в пределе", "POST", api.DesignUploadPath, core.DesignMaxZip, true},
		{"архив больше", "POST", api.DesignUploadPath, core.DesignMaxZip + 1, false},
		{"другой метод на адрес архива", "PUT", api.DesignUploadPath, 3 << 20, false},
		{"соседний адрес", "POST", api.DesignUploadPath + "/activate", 3 << 20, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewReader(make([]byte, tc.size)))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if ok := rec.Code == http.StatusOK && rec.Body.String() == strconv.Itoa(tc.size); ok != tc.ok {
				t.Fatalf("%d %q", rec.Code, rec.Body)
			}
		})
	}
}
