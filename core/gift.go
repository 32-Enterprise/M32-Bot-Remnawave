package core

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/bini69-oi/worker/settings"
)

func init() {
	settings.SetCheck("gifts.ttl_days", func(v string) error {
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 365 {
			return errors.New("дней от 1 до 365")
		}
		return nil
	})
}

// Код подарка это 128 случайных бит в base32: 26 знаков из латиницы и цифр 2-7. В базе лежит только его SHA-256,
// сам код есть у покупателя в ссылке и больше нигде.
var giftCodeEnc = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

const giftCodeBytes = 16

func newGiftCode() (string, error) {
	b := make([]byte, giftCodeBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return giftCodeEnc.EncodeToString(b), nil
}

func giftHash(code string) []byte {
	h := sha256.Sum256([]byte(code))
	return h[:]
}

// giftTTL это срок жизни нового подарка. Настройка вне пределов даёт 30 дней.
func (c *Core) giftTTL() time.Duration {
	n := c.cfg.Int("gifts.ttl_days")
	if n < 1 || n > 365 {
		n = 30
	}
	return time.Duration(n) * day
}

// GiftOutcome это итог покупки подарка. Code есть только у только что купленного подарка: показать его второй раз
// нечем, в базе его нет. Short не nil: денег не хватило, ничего не куплено. Replayed: этот ключ уже покупал,
// списания нет, а ссылку показывали раньше.
type GiftOutcome struct {
	Gift     Gift
	Code     string
	Replayed bool
	Short    *Shortfall
}

// BuyGift покупает подарок с баланса по ключу повтора: цена тарифа на сегодня списывается, подарок записывается
// и отдаётся его код. Не хватает денег: ничего не списано, отдаётся недостача, пополнить можно на разницу.
// Пока подарок не забрали, он ничего не продлевает и реферальный бонус не начисляется.
func (c *Core) BuyGift(ctx context.Context, userID, tariffID int64, days int, key string) (GiftOutcome, error) {
	if err := CheckRequestKey(key); err != nil {
		return GiftOutcome{}, err
	}
	if !c.cfg.Bool("gifts.enabled") {
		return GiftOutcome{}, ErrGiftOff
	}
	if err := c.serving(ctx, userID); err != nil {
		return GiftOutcome{}, err
	}
	code, err := newGiftCode()
	if err != nil {
		return GiftOutcome{}, err
	}
	var out GiftOutcome
	err = c.tx(ctx, func(tx Tx) error {
		out = GiftOutcome{}
		now := c.clock.Now()
		if err := seen(tx, userID, "gift", key); err != nil {
			return err
		}
		buyer, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		t, err := tx.Tariff(tariffID)
		if err != nil {
			return err
		}
		if !t.Active {
			return ErrTariffHidden
		}
		p, ok := t.period(days)
		if !ok {
			return ErrNoPeriod
		}
		if buyer.Balance < p.Price {
			out.Short = &Shortfall{Price: p.Price, Balance: buyer.Balance, Missing: p.Price - buyer.Balance}
			return noteShort(tx, userID, "g"+itoa(tariffID), days, now)
		}
		g := Gift{BuyerID: userID, TariffID: tariffID, Days: days, Price: p.Price, CodeHash: giftHash(code),
			CreatedAt: now, ExpiresAt: now.Add(c.giftTTL())}
		if g.ID, err = tx.CreateGift(g); err != nil {
			return err
		}
		if p.Price > 0 {
			if _, err := move(tx, now, LedgerEntry{UserID: userID, Amount: -p.Price, Reason: ReasonBuy,
				RefType: "gift", RefID: g.ID, Comment: t.Name}); err != nil {
				return needMoney(tx, userID, p.Price, err)
			}
		}
		out.Gift, out.Code = g, code
		return claim(tx, userID, "gift", key, now)
	})
	if errors.Is(err, errReplayed) {
		return GiftOutcome{Replayed: true}, nil
	}
	if err != nil {
		return GiftOutcome{}, err
	}
	return out, nil
}

// noteShort отмечает недостачу при покупке: по таким отметкам сводка считает покупки, которые сорвались.
// Одна отметка на абонента, выбор и день, чтобы повторные нажатия не раздували число.
func noteShort(tx Tx, userID int64, what string, days int, now time.Time) error {
	_, err := tx.AddNotice(userID, "buy_short", fmt.Sprintf("%s:%d:%s", what, days, now.UTC().Format("20060102")), now)
	return err
}

// MyGifts отдаёт подарки покупателя, новые первыми. Кода в них нет.
func (c *Core) MyGifts(ctx context.Context, userID int64) ([]Gift, error) {
	return c.store.GiftsByBuyer(ctx, userID, 50)
}

// refundBatch это сколько подарков возвращается за один прогон: остальные уйдут в следующем, задача идёт раз в минуту.
const refundBatch = 200

// RefundDueGifts возвращает покупателям цену подарков, которые не забрали к сроку. Подарок помечается возвращённым
// и деньги возвращаются в одной транзакции, поэтому ссылка мертва ровно тогда, когда деньги вернулись.
// Отдаёт, сколько подарков возвращено. Повторный прогон ничего не возвращает.
func (c *Core) RefundDueGifts(ctx context.Context) (int, error) {
	n := 0
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		due, err := tx.DueGifts(now, refundBatch)
		if err != nil {
			return err
		}
		for _, g := range due {
			ok, err := tx.RefundGiftRow(g.ID, now)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			if g.Price > 0 {
				if _, err := move(tx, now, LedgerEntry{UserID: g.BuyerID, Amount: g.Price, Reason: ReasonRefund,
					RefType: "gift_refund", RefID: g.ID, Comment: "подарок не забрали"}); err != nil && !errors.Is(err, ErrDuplicate) {
					return err
				}
				if err := enqueueNotify(tx, NotifyTask{UserID: g.BuyerID, Key: "notify.gift_refunded",
					Vars: map[string]string{"amount": itoa(g.Price)}}, now); err != nil {
					return err
				}
			}
			n++
		}
		return nil
	})
	return n, err
}

// GiftQuote считает цену подарка для экрана подтверждения: сколько стоит, сколько есть и сколько не хватает.
// Ничего не списывает. Недостача отмечается для сводки так же, как при покупке подписки.
func (c *Core) GiftQuote(ctx context.Context, userID, tariffID int64, days int) (Shortfall, error) {
	if !c.cfg.Bool("gifts.enabled") {
		return Shortfall{}, ErrGiftOff
	}
	var q Shortfall
	err := c.tx(ctx, func(tx Tx) error {
		buyer, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		t, err := tx.Tariff(tariffID)
		if err != nil {
			return err
		}
		if !t.Active {
			return ErrTariffHidden
		}
		p, ok := t.period(days)
		if !ok {
			return ErrNoPeriod
		}
		q = Shortfall{Price: p.Price, Balance: buyer.Balance, Missing: max(p.Price-buyer.Balance, 0)}
		if q.Missing == 0 {
			return nil
		}
		return noteShort(tx, userID, "g"+itoa(tariffID), days, c.clock.Now())
	})
	return q, err
}

// GiftTTLDays отдаёт, сколько дней живёт новый подарок: для текста «не заберут, деньги вернутся».
func (c *Core) GiftTTLDays() int { return int(c.giftTTL() / day) }
