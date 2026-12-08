package api

import (
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Адреса с большим телом: каждый есть в таблице админки, предел равен пределу самого обработчика, остальным
// адресам общий.
func TestBodyMax(t *testing.T) {
	var patterns []string
	for _, rt := range AdminRoutes() {
		patterns = append(patterns, rt.Pattern)
	}
	for key := range bigBodies {
		if !slices.Contains(patterns, key) {
			t.Errorf("%q нет в таблице админки", key)
		}
	}
	cases := []struct {
		method, path string
		want         int64
	}{
		{"POST", DesignUploadPath, core.DesignMaxZip},
		{"POST", "/api/admin/migrate/preview", core.MaxBotBackup},
		{"POST", "/api/admin/migrate/apply", core.MaxBotBackup},
		{"POST", "/api/admin/design/photo", maxPhotoBody},
		{"PUT", "/api/admin/migrate/apply", 1 << 20},
		{"POST", "/api/admin/design/photo/reset", 1 << 20},
		{"POST", "/api/app/buy", 1 << 20},
	}
	for _, tc := range cases {
		if got := BodyMax(tc.method, tc.path, 1<<20); got != tc.want {
			t.Errorf("%s %s: %d, ждали %d", tc.method, tc.path, got, tc.want)
		}
	}
}
