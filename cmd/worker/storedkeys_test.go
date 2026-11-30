package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
)

// Ключи подарков и писем переживают смену мастер-ключа: ссылка подарка, ссылка отписки и код из письма, выданные
// до `worker rotate`, после него те же. Первый запуск берёт прежний ключ, выведенный из SECRET_KEY, поэтому старые
// ссылки тоже работают.
func TestStoredKeysSurviveRotate(t *testing.T) {
	cases := []struct {
		name   string
		stored func(*settings.Settings, []byte) ([]byte, error)
		derive func([]byte) []byte
	}{
		{"подарки", storedGiftKey, giftKey},
		{"письма", storedMailKey, mailKey},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := Env{DBPath: filepath.Join(t.TempDir(), "w.db"), SecretKey: settings.NewKey()}
			load := func(key []byte) []byte {
				t.Helper()
				db, err := store.Open(env.DBPath)
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				cfg, err := settings.New(store.NewSettingsStore(db), key, time.Now)
				if err != nil {
					t.Fatal(err)
				}
				k, err := tc.stored(cfg, key)
				if err != nil {
					t.Fatal(err)
				}
				return k
			}
			before := load(env.SecretKey)
			if !bytes.Equal(before, tc.derive(env.SecretKey)) {
				t.Fatal("первый запуск сменил ключ: старые ссылки умрут")
			}
			if again := load(env.SecretKey); !bytes.Equal(again, before) {
				t.Fatal("ключ меняется между запусками")
			}

			var out bytes.Buffer
			if err := command(env, []string{"rotate"}, nil, &out); err != nil {
				t.Fatal(err)
			}
			line := out.String()[strings.Index(out.String(), "SECRET_KEY=")+len("SECRET_KEY="):]
			newKey, err := base64.StdEncoding.DecodeString(strings.TrimSpace(line))
			if err != nil {
				t.Fatal(err)
			}
			_ = os.Remove(keyFile(env.DBPath))
			if after := load(newKey); !bytes.Equal(after, before) {
				t.Fatal("после смены мастер-ключа ключ другой: выданная ссылка не откроется")
			}
		})
	}
}

// Служебные ключи подарков и писем не видны в админке и не меняются её запросом.
func TestStoredKeysHiddenFromAdmin(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg, err := settings.New(store.NewSettingsStore(db), settings.NewKey(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storedGiftKey(cfg, settings.NewKey()); err != nil {
		t.Fatal(err)
	}
	if _, err := storedMailKey(cfg, settings.NewKey()); err != nil {
		t.Fatal(err)
	}
	const owner = 1
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: owner})
	ctx := context.Background()
	list, err := c.SettingList(ctx, c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{settings.KeyGifts, settings.KeyMail} {
		for _, s := range list {
			if s.Key == key {
				t.Fatalf("служебный ключ %s в списке настроек админки", key)
			}
		}
		if _, err := c.SetSetting(ctx, c.ConsoleActor(), key, "x"); err == nil {
			t.Fatalf("админка меняет %s", key)
		}
		if _, err := c.ResetSetting(ctx, c.ConsoleActor(), key); err == nil {
			t.Fatalf("админка сбрасывает %s", key)
		}
		if _, err := c.RequestSecret(ctx, c.ConsoleActor(), key, "x"); err == nil {
			t.Fatalf("%s меняется через «Да»", key)
		}
	}
}
