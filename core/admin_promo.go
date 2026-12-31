package core

import (
	"context"
	"errors"
	"time"
)

// Promos отдаёт промокоды с числом активаций страницами по PageSize, новые первыми, с версией для формы правки.
// Нужно право promo.
func (c *Core) Promos(ctx context.Context, actor Actor, cursor int64) (Page[Promo], error) {
	var page Page[Promo]
	if _, err := c.readAs(ctx, actor, PermPromo, "promo.list"); err != nil {
		return page, err
	}
	list, err := c.store.PromoList(ctx, cursor, PageSize+1)
	if err != nil {
		return page, err
	}
	for i := range list {
		list[i].Version = promoPrint(list[i])
	}
	page.Items = list
	if len(list) > PageSize {
		page.Items = list[:PageSize]
		page.Next = page.Items[PageSize-1].ID
	}
	return page, nil
}

// SetPromoActive включает или выключает промокод. Нужно право promo (для денежного ещё grant). Чтение и запись
// идут одной транзакцией. Выключенный код не работает, число активаций остаётся. Отдаёт код с новой версией.
func (c *Core) SetPromoActive(ctx context.Context, actor Actor, id int64, active bool) (Promo, error) {
	var out Promo
	err := c.asAdmin(ctx, actor, PermPromo, "promo.save", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		p, err := tx.PromoByID(id)
		if err != nil {
			return "", nil, err
		}
		p.Active = active
		out = p
		if !active {
			// Выключить код может любой админ с правом promo: проверки на создание сюда не относятся.
			if _, err := tx.SavePromo(p); err != nil {
				return "", nil, err
			}
			return p.Code, map[string]string{"kind": string(p.Kind), "active": "false"}, nil
		}
		return c.savePromoTx(ctx, tx, a, &out, now)
	})
	if err != nil {
		return out, err
	}
	out.Version = promoPrint(out)
	return out, nil
}

// PanelSquad это сквад панели: группа серверов, которую выдаёт тариф.
type PanelSquad struct {
	UUID    string
	Name    string
	Members int
}

// SquadLister это панель, которая умеет отдать список сквадов. Это отдельный интерфейс, а не часть Panel:
// остальные сценарии ядра сквады не читают.
type SquadLister interface {
	Squads(ctx context.Context) ([]PanelSquad, error)
}

// PanelSquads отдаёт сквады панели для выбора в тарифе. Нужно право tariffs. Панель не ответила или не знает
// адреса сквадов (404): ErrPanelDown, страница тарифов при этом работает и без списка. Панель без этой
// возможности отдаёт пустой список.
func (c *Core) PanelSquads(ctx context.Context, actor Actor) ([]PanelSquad, error) {
	if _, err := c.readAs(ctx, actor, PermTariffs, "tariff.squads"); err != nil {
		return nil, err
	}
	l, ok := c.panel.(SquadLister)
	if !ok {
		return nil, nil
	}
	list, err := l.Squads(ctx)
	if errors.Is(err, ErrNotFound) { // «не найдено» тут про сам список, а не про абонента: список панель не даст
		c.log.Warn("панель не отдала сквады", "err", err)
		return nil, ErrPanelDown
	}
	return list, c.panelErr("squads", err)
}
