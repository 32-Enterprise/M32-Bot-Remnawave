package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// Reconcile сверяет базу с панелью. Если абонент в панели расходится с базой (кто-то поправил его руками),
// ставится задача вернуть панель к базе, а админ получает одно сообщение о расхождениях. Абонента, которого
// в панели нет (удалили руками, панель восстановили из старой копии), сверка видит выключенным: у живой подписки
// это расхождение, и синхронизация создаёт его заново. Другой пользователь под номером абонента для сверки то же,
// что пустое место: его она не трогает.
// Возвращает число расхождений.
func (c *Core) Reconcile(ctx context.Context) (int, error) {
	subs, err := c.store.SubsInPanel(ctx)
	if err != nil {
		return 0, err
	}
	now := c.clock.Now()
	tariffs, err := c.store.Tariffs(ctx, false)
	if err != nil {
		return 0, err
	}
	var diff []int64
	for _, s := range subs {
		u, err := c.store.User(ctx, s.UserID)
		if err != nil {
			return 0, err
		}
		var t Tariff
		for _, cand := range tariffs {
			if cand.ID == s.TariffID {
				t = cand
			}
		}
		got, err := c.panel.Get(ctx, c.panelUser(s, u, t, now))
		if errors.Is(err, ErrNotFound) {
			got = PanelResult{}
		} else if err != nil {
			c.log.Warn("сверка: панель не ответила", "sub", s.ID, "err", err)
			continue
		}
		if differs(s, got, !u.BannedAt.IsZero(), c.deviceLimitToCheck(s, t, u, now), now) {
			c.log.Warn("сверка: панель расходится с базой", "sub", s.ID,
				"db_expire", s.ExpiresAt, "panel_expire", got.ExpireAt, "panel_enabled", got.Enabled, "panel_devices", got.Devices)
			diff = append(diff, s.ID)
		}
	}
	if len(diff) == 0 {
		return 0, nil
	}
	err = c.tx(ctx, func(tx Tx) error {
		for _, id := range diff {
			if err := enqueueSync(tx, id, now); err != nil {
				return err
			}
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.panel_diff",
			Vars: map[string]string{"count": strconv.Itoa(len(diff))}}, now)
	})
	return len(diff), err
}

// differs говорит, что панель не совпадает с базой. Забаненный абонент в панели выключен.
// Срок и лимит устройств сравниваются только у живой подписки: у отключённой панель может сдвигать срок
// из прошлого вперёд.
func differs(s Subscription, got PanelResult, banned bool, wantDevices int, now time.Time) bool {
	// wantDevices < 0 значит «лимит не сверяем».
	want := s.Live(now) && !banned
	if got.Enabled != want {
		return true
	}
	if !want {
		return false
	}
	if wantDevices >= 0 && got.Devices != wantDevices {
		return true
	}
	d := got.ExpireAt.Sub(s.EndsAt())
	return d > time.Minute || d < -time.Minute
}

// deviceLimitToCheck это лимит устройств, который сверка ждёт в панели. Минус один: не сверять. Безлимитные тарифы
// (0) и перенесённые из панели подписки сверка не трогает: у них лимит в панели может быть своим.
func (c *Core) deviceLimitToCheck(s Subscription, t Tariff, u User, now time.Time) int {
	if s.Imported {
		return -1
	}
	if want := c.panelUser(s, u, t, now).Devices; want > 0 {
		return want
	}
	return -1
}
