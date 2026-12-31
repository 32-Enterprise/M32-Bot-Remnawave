package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// resetPeriods это способы сброса трафика, которые понимает Remnawave.
var resetPeriods = map[string]bool{"NO_RESET": true, "DAY": true, "WEEK": true, "MONTH": true}

// minPeriodPrice это самая низкая цена срока, копейки: 1 ₽. Бесплатное даёт пробный период и промокод, а не нулевая цена.
const minPeriodPrice = 100

// maxPeriodDays это самый длинный срок тарифа, десять лет. Предел один для админки, бота и кабинета: срок, который
// есть у тарифа, продаётся везде одинаково.
const maxPeriodDays = 3650

// validTariff проверяет тариф перед сохранением.
func validTariff(t *Tariff) error {
	t.Name = strings.TrimSpace(t.Name)
	if t.Reset == "" {
		t.Reset = "NO_RESET"
	}
	if t.Name == "" || t.TrafficBytes < 0 || t.Devices < 0 || !resetPeriods[t.Reset] || len(t.Periods) == 0 {
		return ErrInvalid
	}
	seen := map[int]bool{}
	for _, p := range t.Periods {
		if p.Days < 1 || p.Days > maxPeriodDays {
			return ErrTariffDays
		}
		if p.Price < minPeriodPrice || seen[p.Days] {
			return ErrInvalid
		}
		seen[p.Days] = true
	}
	return nil
}

// TariffSave это итог сохранения тарифа. Pending: помощнику изменили цену или срок, это ждёт «Да» владельца
// (заявка ConfirmID до ExpiresAt), тариф пока прежний.
type TariffSave struct {
	Tariff    Tariff
	Pending   bool
	ConfirmID int64
	ExpiresAt time.Time
}

// SaveTariff создаёт тариф или меняет его, как SaveTariffAs, но изменение, которое ждёт «Да» владельца,
// отдаёт ошибкой ErrConfirmPending: молча оно не применяется и не теряется.
func (c *Core) SaveTariff(ctx context.Context, actor Actor, t Tariff) (Tariff, error) {
	res, err := c.SaveTariffAs(ctx, actor, t)
	if err == nil && res.Pending {
		err = ErrConfirmPending
	}
	return res.Tariff, err
}

// SaveTariffAs создаёт тариф (ID == 0) или меняет его от имени админа с правом «тарифы».
// Уже проданные подписки не меняются: их цена заморожена. Владелец меняет сразу. Любая правка помощника
// (цены, сквады, трафик, устройства, видимость, новый тариф) идёт через «Да» владельца: тариф определяет, что получает
// абонент и сколько платит. Заявка помнит, каким тариф был при запросе, и после «Да» отказывает, если он успел измениться.
func (c *Core) SaveTariffAs(ctx context.Context, actor Actor, t Tariff) (TariffSave, error) {
	if err := validTariff(&t); err != nil {
		return TariffSave{Tariff: t}, err
	}
	a, err := c.readAs(ctx, actor, PermTariffs, "tariff.save")
	if err != nil {
		return TariffSave{Tariff: t}, err
	}
	if !a.Owner {
		req := tariffRequest{Tariff: t}
		if t.ID != 0 {
			old, err := c.Tariff(ctx, t.ID)
			if err != nil {
				return TariffSave{Tariff: t}, err
			}
			req.Base = tariffPrint(old)
		}
		wait, err := c.requestAction(ctx, actor, "tariff_save", req)
		if err != nil {
			return TariffSave{Tariff: t}, err
		}
		return TariffSave{Tariff: t, Pending: true, ConfirmID: wait.ID, ExpiresAt: wait.ExpiresAt}, nil
	}
	changed, err := c.pricesChange(ctx, t)
	if err != nil {
		return TariffSave{Tariff: t}, err
	}
	saved, err := c.saveTariff(ctx, actor, t)
	if err == nil && changed && ipOf(ctx) != "" {
		err = c.tx(ctx, func(tx Tx) error {
			return c.ownerWeb(ctx, tx, Admin{TgID: actor.tg, Owner: true}, "tariff.prices", saved.Name+" ("+itoa(saved.ID)+")", c.clock.Now())
		})
	}
	return TariffSave{Tariff: saved}, err
}

// pricesChange говорит, меняет ли тариф цены: новый тариф, новый срок или другая цена срока.
func (c *Core) pricesChange(ctx context.Context, t Tariff) (bool, error) {
	if t.ID == 0 {
		return true, nil
	}
	old, err := c.Tariff(ctx, t.ID)
	if err != nil {
		return false, err
	}
	for _, p := range t.Periods {
		prev, ok := old.period(p.Days)
		if !ok || prev.Price != p.Price {
			return true, nil
		}
	}
	return false, nil
}

// tariffRequest это заявка на правку тарифа: что предложено и каким был тариф при запросе (отпечаток).
type tariffRequest struct {
	Tariff Tariff `json:"tariff"`
	Base   string `json:"base,omitempty"`
}

// tariffPrint это отпечаток состояния тарифа: любое изменение полей меняет его.
func tariffPrint(t Tariff) string {
	t.CreatedAt = time.Time{}
	raw, _ := json.Marshal(t)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// onTariffApproved сохраняет тариф после «Да» владельца. В журнале действие владельца: он его подтвердил.
// Если тариф изменился после запроса, правка не применяется: владелец подтвердил её на другом состоянии.
func (c *Core) onTariffApproved(ctx context.Context, payload []byte) error {
	var req tariffRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return err
	}
	t := req.Tariff
	if err := validTariff(&t); err != nil {
		return err
	}
	if t.ID != 0 {
		cur, err := c.Tariff(ctx, t.ID)
		if err != nil {
			return err
		}
		if tariffPrint(cur) != req.Base {
			return ErrConfirmGone
		}
	}
	_, err := c.saveTariff(ctx, c.ownerActor(), t)
	return err
}

// saveTariff сохраняет тариф. Правка трафика, устройств или сквадов ставит синхронизацию панели живым подпискам
// тарифа: их лимиты берутся из тарифа, бот и кабинет показывают новые сразу, и панель их догоняет. Срок и цена
// проданных подписок остаются прежними.
func (c *Core) saveTariff(ctx context.Context, actor Actor, t Tariff) (Tariff, error) {
	if t.ID == 0 {
		t.CreatedAt = c.clock.Now()
	}
	err := c.asAdmin(ctx, actor, PermTariffs, "tariff.save", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		var old Tariff
		if t.ID != 0 {
			var err error
			if old, err = tx.Tariff(t.ID); err != nil {
				return "", nil, err
			}
		}
		id, err := tx.SaveTariff(t)
		t.ID = id
		if err != nil {
			return "", nil, err
		}
		if old.ID != 0 && panelLimitsChanged(old, t) {
			if err := syncTariffSubs(tx, t.ID, now); err != nil {
				return "", nil, err
			}
		}
		prices := make([]string, len(t.Periods))
		for i, p := range t.Periods {
			prices[i] = strconv.Itoa(p.Days) + ":" + itoa(p.Price)
		}
		return itoa(t.ID), map[string]string{"name": t.Name, "active": strconv.FormatBool(t.Active),
			"prices": strings.Join(prices, ",")}, nil
	})
	return t, err
}

// panelLimitsChanged говорит, что правка тарифа меняет то, что стоит у абонента в панели: трафик и его сброс,
// устройства, сквады.
func panelLimitsChanged(old, t Tariff) bool {
	return old.TrafficBytes != t.TrafficBytes || old.Reset != t.Reset || old.Devices != t.Devices || !slices.Equal(old.Squads, t.Squads)
}

// syncTariffSubs ставит синхронизацию панели каждой живой подписке тарифа, кроме пробных и перенесённых из панели:
// у них лимиты не из тарифа.
func syncTariffSubs(tx Tx, tariffID int64, now time.Time) error {
	subs, err := tx.ActiveSubsOfTariff(tariffID)
	if err != nil {
		return err
	}
	for _, s := range subs {
		if s.Trial || s.Imported {
			continue
		}
		if err := enqueueBulkSync(tx, s.ID, now); err != nil {
			return err
		}
	}
	return nil
}

// Tariffs отдаёт тарифы, которые продаются: только активные, в порядке админа. Из них выбирают подарок и тариф
// после платного пробного; для покупки себе есть TariffsFor.
func (c *Core) Tariffs(ctx context.Context) ([]Tariff, error) {
	return c.store.Tariffs(ctx, true)
}

// TariffsFor отдаёт тарифы, которые абонент может купить себе, в порядке админа: продаваемые и тариф его подписки,
// если тот скрыт (скрытый тариф продлевает только тот, у кого он уже есть). По этому списку идут «Купить» и «Продлить».
func (c *Core) TariffsFor(ctx context.Context, userID int64) ([]Tariff, error) {
	sub, err := c.store.SubByUser(ctx, userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	has := err == nil
	all, err := c.store.Tariffs(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]Tariff, 0, len(all))
	for _, t := range all {
		if t.Active || (has && sub.ownTariff(t.ID)) {
			out = append(out, t)
		}
	}
	return out, nil
}

// AllTariffs отдаёт все тарифы, включая скрытые. Это для админки, нужно право «тарифы».
func (c *Core) AllTariffs(ctx context.Context, actor Actor) ([]Tariff, error) {
	if _, err := c.readAs(ctx, actor, PermTariffs, "tariff.list"); err != nil {
		return nil, err
	}
	return c.store.Tariffs(ctx, false)
}

// period ищет срок тарифа.
func (t Tariff) period(days int) (Period, bool) {
	for _, p := range t.Periods {
		if p.Days == days {
			return p, true
		}
	}
	return Period{}, false
}
