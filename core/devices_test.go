package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Устройство из панели: платформа, приложение из белого списка, последнее подключение и своё имя.
func TestDevicesDetailsAndNames(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	seen := e.clock.Now().Add(-24 * time.Hour)
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "a", Platform: "Android", Model: "Pixel 8",
		UserAgent: "Happ/2.5.0 (Android 14)", UpdatedAt: seen})
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "b", Platform: "iOS", Model: "iPhone",
		UserAgent: "<script>alert(1)</script> evil/9"})

	list, err := e.c.Devices(ctx, e.user.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("%+v %v", list, err)
	}
	if a := list[0]; a.App != "Happ" || a.Platform != "Android" || !a.UpdatedAt.Equal(seen) || a.Name != "" {
		t.Fatalf("устройство a: %+v", a)
	}
	if b := list[1]; b.App != "" {
		t.Fatalf("неизвестный user agent не должен попасть наружу: %+v", b)
	}

	if err := e.c.RenameDevice(ctx, e.user.ID, "a", "  Телефон мамы "); err != nil {
		t.Fatal(err)
	}
	list, _ = e.c.Devices(ctx, e.user.ID)
	if list[0].Name != "Телефон мамы" || list[1].Name != "" {
		t.Fatalf("имена: %+v", list)
	}
	// Пустое имя снимает имя.
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", "   "); err != nil {
		t.Fatal(err)
	}
	if list, _ = e.c.Devices(ctx, e.user.ID); list[0].Name != "" {
		t.Fatalf("имя не снято: %+v", list[0])
	}
}

func TestRenameDeviceChecks(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.panel.AddDevice(sub.PanelUUID, "a")
	cases := []struct {
		name, hwid, value string
		want              error
	}{
		{"ровно 32 знака", "a", strings.Repeat("я", 32), nil},
		{"33 знака", "a", strings.Repeat("я", 33), core.ErrDeviceName},
		{"управляющий знак", "a", "ма\nма", core.ErrDeviceName},
		{"чужое устройство", "zzz", "Телефон", core.ErrNotFound},
		{"пустой hwid", "", "Телефон", core.ErrInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := e.c.RenameDevice(ctx, e.user.ID, c.hwid, c.value)
			if !errors.Is(err, c.want) && (c.want != nil || err != nil) {
				t.Fatalf("ждали %v, получили %v", c.want, err)
			}
		})
	}
	// Подписки нет: переименовывать нечего.
	other := newEnvUser(t, e, 2002)
	if err := e.c.RenameDevice(ctx, other, "a", "x"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("без подписки: %v", err)
	}
}

// Имя уходит вместе с устройством: удаление одного и сброс всех.
func TestDeviceNamesDropWithDevice(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.panel.AddDevice(sub.PanelUUID, "a")
	e.panel.AddDevice(sub.PanelUUID, "b")
	for _, h := range []string{"a", "b"} {
		if err := e.c.RenameDevice(ctx, e.user.ID, h, "имя "+h); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.c.DeleteDevice(ctx, e.user.ID, "a"); err != nil {
		t.Fatal(err)
	}
	names, _ := e.st.DeviceNames(ctx, e.user.ID)
	if len(names) != 1 || names["b"] == "" {
		t.Fatalf("после удаления a: %v", names)
	}
	if err := e.c.ResetDevices(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if names, _ = e.st.DeviceNames(ctx, e.user.ID); len(names) != 0 {
		t.Fatalf("после сброса: %v", names)
	}
	// Админ сбрасывает устройства: имена тоже уходят.
	e.panel.AddDevice(sub.PanelUUID, "c")
	if err := e.c.RenameDevice(ctx, e.user.ID, "c", "имя"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.AdminResetDevices(ctx, core.AsActor(owner), e.user.ID); err != nil {
		t.Fatal(err)
	}
	if names, _ = e.st.DeviceNames(ctx, e.user.ID); len(names) != 0 {
		t.Fatalf("после сброса админом: %v", names)
	}
}

func TestDaysAgo(t *testing.T) {
	now := time.Date(2026, 3, 10, 0, 30, 0, 0, time.UTC)
	for _, c := range []struct {
		seen time.Time
		want int
		ok   bool
	}{
		{time.Time{}, 0, false},
		{now.Add(-time.Hour), 1, true}, // вчера по календарю, хоть и час назад
		{now.Add(-20 * time.Minute), 0, true},
		{now.Add(-72 * time.Hour), 3, true},
		{now.Add(time.Hour), 0, true}, // часы панели спешат: не «из будущего»
	} {
		if got, ok := core.DaysAgo(now, c.seen); got != c.want || ok != c.ok {
			t.Errorf("%v: %d %v, ждали %d %v", c.seen, got, ok, c.want, c.ok)
		}
	}
}

// Знаки направления текста и невидимые знаки из имени вырезаются, длина считается уже без них.
func TestRenameDeviceStripsInvisible(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.panel.AddDevice(sub.PanelUUID, "a")
	hidden := "\u200e\u200f\u202a\u202b\u202c\u202d\u202e\u2066\u2067\u2068\u2069\u200b\u200c\u200d\ufeff"
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", hidden+"Те"+hidden+"лефон"+hidden); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.c.Devices(ctx, e.user.ID); list[0].Name != "Телефон" {
		t.Fatalf("имя: %q", list[0].Name)
	}
	// Одни невидимые знаки это пустое имя: оно снимает прежнее.
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", hidden); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.c.Devices(ctx, e.user.ID); list[0].Name != "" {
		t.Fatalf("имя не снято: %q", list[0].Name)
	}
	// 32 видимых знака с невидимыми по краям проходят.
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", hidden+strings.Repeat("я", 32)+hidden); err != nil {
		t.Fatalf("32 знака: %v", err)
	}
}
