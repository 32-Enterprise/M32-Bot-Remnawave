package store

import (
	"errors"
	"path/filepath"
	"testing"
)

// База, поднятая более новой сборкой, этой сборкой не открывается: понятная ошибка вместо работы на чужой схеме.
func TestOpenRefusesNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.W.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); !errors.Is(err, ErrSchemaNewer) {
		t.Fatalf("база новее сборки: %v", err)
	}
	if v, err := UserVersion(path); err != nil || v != 999 {
		t.Fatalf("UserVersion: %d %v", v, err)
	}
}

func TestUserVersionOfCurrentDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	files, _ := migrationFiles(migrationsFS)
	if v, err := UserVersion(path); err != nil || v != files[len(files)-1].num {
		t.Fatalf("версия %d %v, ждали %d", v, err, files[len(files)-1].num)
	}
	if _, err := UserVersion(filepath.Join(t.TempDir(), "нет.db")); err == nil {
		t.Fatal("нет файла, а ошибки нет")
	}
}
