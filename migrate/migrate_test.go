package migrate

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/bedolaga"
	"github.com/32-Enterprise/worker/migrate/pgdump"
)

func file(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "backup")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRead(t *testing.T) {
	bedolagaJSON := file(t, `{"data": {"users": [{"id": 1, "telegram_id": 10, "balance_kopeks": 250}]}}`)
	got, err := Read("bedolaga", bedolagaJSON, Limits{})
	if err != nil || got.Source != core.MigBedolaga || len(got.Users) != 1 || got.Users[0].Balance != 250 {
		t.Fatalf("bedolaga: %+v %v", got, err)
	}
	dump := file(t, "COPY public.users (id, telegram_id, points) FROM stdin;\n1\t10\t5\n\\.\n")
	got, err = Read("remnashop", dump, Limits{})
	if err != nil || got.Source != core.MigRemnashop || len(got.Users) != 1 || !got.Users[0].NoBalance {
		t.Fatalf("remnashop: %+v %v", got, err)
	}
	if _, err := Read("remnashop", dump, Limits{Dump: pgdump.Limits{Bytes: 10}}); !errors.Is(err, pgdump.ErrTooBig) {
		t.Fatalf("предел дампа: %v", err)
	}
	other := file(t, "COPY public.customer (id, telegram_id) FROM stdin;\n1\t10\n\\.\n")
	if _, err := Read("bedolaga", other, Limits{}); !errors.Is(err, bedolaga.ErrNoUsers) {
		t.Fatalf("дамп другого бота: %v", err)
	}
	if _, err := Read("remnashop", filepath.Join(t.TempDir(), "нет"), Limits{}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("нет файла: %v", err)
	}
	if _, err := Read("jolymmiles", dump, Limits{}); !errors.Is(err, ErrSource) {
		t.Fatalf("неизвестный бот: %v", err)
	}
}

// Файл больше предела не читается вовсе, ноль в пределе значит 2 ГБ.
func TestReadFileLimit(t *testing.T) {
	dump := file(t, "COPY public.users (id, telegram_id) FROM stdin;\n1\t10\n\\.\n")
	if _, err := Read("remnashop", dump, Limits{File: 10}); !errors.Is(err, ErrFileTooBig) {
		t.Fatalf("предел файла: %v", err)
	}
	if _, err := Read("bedolaga", dump, Limits{File: 10}); !errors.Is(err, ErrFileTooBig) {
		t.Fatalf("предел файла Bedolaga: %v", err)
	}
	if got, err := Read("remnashop", dump, Limits{}); err != nil || len(got.Users) != 1 {
		t.Fatalf("без предела: %+v %v", got, err)
	}
	if DefaultFile != 2<<30 {
		t.Fatal(DefaultFile)
	}
}
