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

// Ключ подарков переживает смену мастер-ключа: ссылка, выданная до `worker rotate`, после него та же.
// Первый запуск берёт прежний ключ, выведенный из SECRET_KEY, поэтому старые ссылки тоже работают.
func TestGiftKeySurvivesRotate(t *testing.T) {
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
		gk, err := storedGiftKey(cfg, key)
		if err != nil {
			t.Fatal(err)
		}
		return gk
	}
	before := load(env.SecretKey)
	if !bytes.Equal(before, giftKey(env.SecretKey)) {
		t.Fatal("первый запуск сменил ключ подарков: старые ссылки умрут")
	}
	if again := load(env.SecretKey); !bytes.Equal(again, before) {
		t.Fatal("ключ подарков меняется между запусками")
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
		t.Fatal("после смены мастер-ключа ключ подарков другой: ссылка подарка не откроется")
	}
}

// Служебный ключ подарков не виден в админке и не меняется её запросом.
func TestGiftKeyHiddenFromAdmin(t *testing.T) {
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
	const owner = 1
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: owner})
	ctx := context.Background()
	list, err := c.SettingList(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		if s.Key == settings.KeyGifts {
			t.Fatal("ключ подарков в списке настроек админки")
		}
	}
	if _, err := c.SetSetting(ctx, owner, settings.KeyGifts, "x"); err == nil {
		t.Fatal("админка меняет ключ подарков")
	}
	if _, err := c.ResetSetting(ctx, owner, settings.KeyGifts); err == nil {
		t.Fatal("админка сбрасывает ключ подарков")
	}
	if _, err := c.RequestSecret(ctx, owner, settings.KeyGifts, "x"); err == nil {
		t.Fatal("ключ подарков меняется через «Да»")
	}
}
