package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// resetPeriods это способы сброса трафика, которые понимает Remnawave.
var resetPeriods = map[string]bool{"NO_RESET": true, "DAY": true, "WEEK": true, "MONTH": true}

// minPeriodPrice это самая низкая цена срока, копейки: 1 ₽. Бесплатное даёт пробный период и промокод, а не нулевая цена.
const minPeriodPrice = 100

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
		if p.Days <= 0 || p.Price < minPeriodPrice || seen[p.Days] {
			return ErrInvalid
		}
		seen[p.Days] = true
	}
	return nil
}

// TariffSave это итог сохранения тарифа. Pending: помощнику изменили цену или срок, это ждёт «Да» владельца
// (ConfirmID), тариф пока прежний.
type TariffSave struct {
	Tariff    Tariff
	Pending   bool
	ConfirmID int64
}

// SaveTariff создаёт тариф или меняет его, как SaveTariffAs, но изменение, которое ждёт «Да» владельца,
// отдаёт ошибкой ErrConfirmPending: молча оно не применяется и не теряется.
func (c *Core) SaveTariff(ctx context.Context, actorTg int64, t Tariff) (Tariff, error) {
	res, err := c.SaveTariffAs(ctx, actorTg, t)
	if err == nil && res.Pending {
		err = ErrConfirmPending
	}
	return res.Tariff, err
}

// SaveTariffAs создаёт тариф (ID == 0) или меняет его от имени админа с правом «тарифы».
// Уже проданные подписки не меняются: их цена заморожена. Владелец меняет сразу. Любая правка помощника
// (цены, сквады, трафик, устройства, видимость, новый тариф) идёт через «Да» владельца: тариф определяет, что получает
// абонент и сколько платит. Заявка помнит, каким тариф был при запросе, и после «Да» отказывает, если он успел измениться.
func (c *Core) SaveTariffAs(ctx context.Context, actorTg int64, t Tariff) (TariffSave, error) {
	if err := validTariff(&t); err != nil {
		return TariffSave{Tariff: t}, err
	}
	if !c.isOwner(actorTg) {
		denied := false
		err := c.store.Tx(ctx, func(tx Tx) error {
			_, err := c.can(ctx, tx, actorTg, PermTariffs)
			denied = errors.Is(err, ErrForbidden)
			return err
		})
		if denied {
			c.deny(ctx, actorTg, "tariff.save")
		}
		if err != nil {
			return TariffSave{Tariff: t}, err
		}
		req := tariffRequest{Tariff: t}
		if t.ID != 0 {
			old, err := c.Tariff(ctx, t.ID)
			if err != nil {
				return TariffSave{Tariff: t}, err
			}
			req.Base = tariffPrint(old)
		}
		id, err := c.RequestAction(ctx, actorTg, "tariff_save", req)
		return TariffSave{Tariff: t, Pending: err == nil, ConfirmID: id}, err
	}
	changed, err := c.pricesChange(ctx, t)
	if err != nil {
		return TariffSave{Tariff: t}, err
	}
	saved, err := c.saveTariff(ctx, actorTg, t)
	if err == nil && changed && ipOf(ctx) != "" {
		err = c.tx(ctx, func(tx Tx) error {
			return c.ownerWeb(ctx, tx, Admin{TgID: actorTg, Owner: true}, "tariff.prices", saved.Name+" ("+itoa(saved.ID)+")", c.clock.Now())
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
	_, err := c.saveTariff(ctx, c.owner, t)
	return err
}

func (c *Core) saveTariff(ctx context.Context, actorTg int64, t Tariff) (Tariff, error) {
	if t.ID == 0 {
		t.CreatedAt = c.clock.Now()
	}
	err := c.asAdmin(ctx, actorTg, PermTariffs, "tariff.save", func(tx Tx, _ Admin, _ time.Time) (string, map[string]string, error) {
		id, err := tx.SaveTariff(t)
		t.ID = id
		if err != nil {
			return "", nil, err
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

// Tariffs отдаёт тарифы для покупки: только активные, в порядке админа.
func (c *Core) Tariffs(ctx context.Context) ([]Tariff, error) {
	return c.store.Tariffs(ctx, true)
}

// AllTariffs отдаёт все тарифы, включая скрытые. Это для админки, нужно право «тарифы».
func (c *Core) AllTariffs(ctx context.Context, actorTg int64) ([]Tariff, error) {
	var out []Tariff
	err := c.store.Tx(ctx, func(tx Tx) error {
		_, err := c.can(ctx, tx, actorTg, PermTariffs)
		return err
	})
	if errors.Is(err, ErrForbidden) {
		c.deny(ctx, actorTg, "tariff.list")
	}
	if err != nil {
		return nil, err
	}
	out, err = c.store.Tariffs(ctx, false)
	return out, err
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
