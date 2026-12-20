package core

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
)

// maxDeviceName это предел своего имени устройства в знаках.
const maxDeviceName = 32

// maxHWIDLen это предел длины идентификатора устройства, который мы принимаем снаружи.
const maxHWIDLen = 128

// RenameDevice задаёт устройству своё имя до 32 знаков. Пустое имя снимает его. Имя хранится у нас, панель
// о нём не знает. Переименовать можно только устройство из списка самого абонента в панели.
func (c *Core) RenameDevice(ctx context.Context, userID int64, hwid, name string) error {
	if err := c.Need(FeatureDevices); err != nil {
		return err
	}
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return err
	}
	name = strings.TrimSpace(strings.Map(dropInvisible, name))
	switch {
	case hwid == "" || len(hwid) > maxHWIDLen:
		return ErrInvalid
	case len([]rune(name)) > maxDeviceName, strings.IndexFunc(name, unicode.IsControl) >= 0:
		return ErrDeviceName
	}
	who, err := c.panelOwner(ctx, userID)
	if err != nil {
		return err
	}
	list, err := c.panel.Devices(ctx, who)
	if errors.Is(err, ErrNotFound) {
		list, err = nil, nil // абонента в панели нет: устройств у него нет
	}
	if err := c.panelErr("devices", err); err != nil {
		return err
	}
	found := false
	for _, d := range list {
		found = found || d.HWID == hwid
	}
	if !found {
		return ErrNotFound
	}
	return c.tx(ctx, func(tx Tx) error {
		if name == "" {
			return tx.DeleteDeviceNames(userID, hwid)
		}
		return tx.SetDeviceName(userID, hwid, name, c.clock.Now())
	})
}

// agentApps это приложения, которые мы называем по user agent. Остальное не показываем: строку задаёт приложение
// само, и выводить её абоненту как есть значит дать посторонний текст.
var agentApps = []struct{ mark, name string }{
	{"happ", "Happ"}, {"v2raytun", "v2RayTun"}, {"hiddify", "Hiddify"}, {"streisand", "Streisand"},
	{"shadowrocket", "Shadowrocket"}, {"v2rayng", "v2rayNG"}, {"v2box", "V2Box"}, {"karing", "Karing"},
	{"sing-box", "sing-box"}, {"nekobox", "NekoBox"}, {"foxray", "FoXray"}, {"flclash", "FlClash"},
	{"clash", "Clash"}, {"throne", "Throne"}, {"incy", "INCY"},
}

// appFromAgent узнаёт приложение по user agent, не узнали: пустая строка.
func appFromAgent(ua string) string {
	ua = strings.ToLower(ua)
	for _, a := range agentApps {
		if strings.Contains(ua, a.mark) {
			return a.name
		}
	}
	return ""
}

// DaysAgo считает, сколько календарных суток (UTC) прошло от seen до now: 0 сегодня, 1 вчера. Нулевое время
// даёт false, время из будущего считается сегодняшним: часы панели могут спешить.
func DaysAgo(now, seen time.Time) (int, bool) {
	if seen.IsZero() {
		return 0, false
	}
	n, s := now.UTC(), seen.UTC()
	d := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC).Sub(time.Date(s.Year(), s.Month(), s.Day(), 0, 0, 0, 0, time.UTC))
	return max(int(d/(24*time.Hour)), 0), true
}

// dropInvisible убирает из имени знаки направления текста и невидимые: ими можно подменить порядок букв
// или сделать два разных имени неотличимыми.
func dropInvisible(r rune) rune {
	switch {
	case r == 0x200E || r == 0x200F, r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069,
		r >= 0x200B && r <= 0x200D, r == 0xFEFF:
		return -1
	}
	return r
}
