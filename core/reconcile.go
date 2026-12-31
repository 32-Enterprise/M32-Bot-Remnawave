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
// что пустое место: его она не трогает, а у подписки без доступа сбрасывает такой номер (dropStaleRefs). Проход
// идёт долго, и найденная разница перепроверяется по свежей подписке, её тарифу и текущему времени (stillDiffers):
// что поменялось за проход, то не расхождение. Ссылку подписки выдаёт панель: сменённую там (перевыпуск в панели,
// новый домен подписок) сверка записывает в базу, и это не расхождение. Возвращает число расхождений.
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
	var stale []Subscription
	for _, s := range subs {
		u, err := c.store.User(ctx, s.UserID)
		if err != nil {
			return 0, err
		}
		t := tariffIn(tariffs, s.TariffID)
		got, err := c.panel.Get(ctx, c.panelUser(s, u, t, now))
		if err == nil && got.Ref == "" {
			err = errPanelEmpty
		}
		if errors.Is(err, ErrPanelOther) && !s.Live(now) {
			stale = append(stale, s)
			continue
		}
		if errors.Is(err, ErrNotFound) {
			got = PanelResult{}
		} else if err != nil {
			c.log.Warn("сверка: панель не ответила", "sub", s.ID, "err", err)
			continue
		}
		if got.SubURL != "" && got.SubURL != s.SubURL {
			if err := c.takeLink(ctx, s, got.SubURL); err != nil {
				return 0, err
			}
		}
		if !differs(s, got, !u.BannedAt.IsZero(), c.deviceLimitToCheck(s, t, u, now), now) {
			continue
		}
		still, err := c.stillDiffers(ctx, s, t, u, got)
		if err != nil {
			return 0, err
		}
		if still {
			c.log.Warn("сверка: панель расходится с базой", "sub", s.ID,
				"db_expire", s.ExpiresAt, "panel_expire", got.ExpireAt, "panel_enabled", got.Enabled, "panel_devices", got.Devices)
			diff = append(diff, s.ID)
		}
	}
	if err := c.dropStaleRefs(ctx, stale); err != nil {
		return 0, err
	}
	if len(diff) == 0 {
		return 0, nil
	}
	now = c.clock.Now()
	err = c.tx(ctx, func(tx Tx) error {
		for _, id := range diff {
			if err := enqueueBulkSync(tx, id, now); err != nil {
				return err
			}
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.panel_diff",
			Vars: map[string]string{"count": strconv.Itoa(len(diff))}}, now)
	})
	return len(diff), err
}

// dropStaleRefs сбрасывает номер в панели у подписок без доступа, под номером которых там другой пользователь: панель
// восстановили из копии или переехали на новую. С таким номером подписка осталась бы в сверке навсегда, а своему
// пользователю в панели у неё быть не обязательно: продление найдёт абонента по имени или заведёт заново. Ссылка
// остаётся до продления. Подписку, которую за проход продлили или которой сменили номер, не трогает.
func (c *Core) dropStaleRefs(ctx context.Context, stale []Subscription) error {
	if len(stale) == 0 {
		return nil
	}
	var dropped []int64
	err := c.tx(ctx, func(tx Tx) error {
		dropped = dropped[:0]
		now := c.clock.Now()
		for _, s := range stale {
			fresh, err := tx.Sub(s.ID)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if fresh.PanelUUID != s.PanelUUID || fresh.Live(now) {
				continue
			}
			fresh.PanelUUID = ""
			if _, err := tx.SaveSub(fresh); err != nil {
				return err
			}
			dropped = append(dropped, s.ID)
		}
		return nil
	})
	if err == nil && len(dropped) > 0 {
		c.log.Warn("сверка: под номером подписки без доступа в панели другой пользователь, номер сброшен", "subs", dropped)
	}
	return err
}

// stillDiffers перепроверяет разницу с панелью по подписке и тарифу, перечитанным из базы, и текущему времени: за проход
// подписку могли продлить, у неё мог выйти срок, а тариф могли поправить. Подписка или лимиты тарифа поменялись за
// проход: это не расхождение, синхронизацию ставит то, что их поменяло.
func (c *Core) stillDiffers(ctx context.Context, s Subscription, t Tariff, u User, got PanelResult) (bool, error) {
	fresh, err := c.store.SubByUser(ctx, s.UserID)
	if errors.Is(err, ErrNotFound) {
		return false, nil // подписку удалили
	}
	if err != nil {
		return false, err
	}
	tariffs, err := c.store.Tariffs(ctx, false)
	if err != nil {
		return false, err
	}
	ft := tariffIn(tariffs, fresh.TariffID)
	if changedForPanel(s, fresh) || panelLimitsChanged(t, ft) {
		return false, nil
	}
	now := c.clock.Now()
	return differs(fresh, got, !u.BannedAt.IsZero(), c.deviceLimitToCheck(fresh, ft, u, now), now), nil
}

// changedForPanel говорит, что подписка поменялась так, что это видно в панели: номер, статус, тариф, срок, мягкий
// доступ или докупленные устройства.
func changedForPanel(a, b Subscription) bool {
	return a.ID != b.ID || a.PanelUUID != b.PanelUUID || a.Status != b.Status || a.TariffID != b.TariffID ||
		a.Trial != b.Trial || a.Imported != b.Imported || !a.ExpiresAt.Equal(b.ExpiresAt) ||
		!a.GraceUntil.Equal(b.GraceUntil) || a.ExtraDevices != b.ExtraDevices
}

// tariffIn это тариф с номером id из списка, нулевой, если его там нет: у пробной и перенесённой подписки тарифа нет.
func tariffIn(tariffs []Tariff, id int64) Tariff {
	for _, t := range tariffs {
		if t.ID == id {
			return t
		}
	}
	return Tariff{}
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
// (0) и перенесённые из панели подписки сверка не трогает: у них лимит в панели может быть своим. У пробного лимит
// из trial.devices сверяется и при 0: экраны тогда пишут «без лимита», и в панели лимита быть не должно.
func (c *Core) deviceLimitToCheck(s Subscription, t Tariff, u User, now time.Time) int {
	if s.Imported {
		return -1
	}
	if want := c.panelUser(s, u, t, now).Devices; want > 0 || (s.Trial && want == 0) {
		return want
	}
	return -1
}
