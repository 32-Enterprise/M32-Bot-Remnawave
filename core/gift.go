package core

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

func init() {
	settings.SetCheck("gifts.ttl_days", func(v string) *settings.Hint {
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 365 {
			return settings.Bad("дней от 1 до 365")
		}
		return nil
	})
}

// Код подарка это 128 случайных бит в base32: 26 знаков из латиницы и цифр 2-7. В базе лежит только его SHA-256,
// сам код есть у покупателя в ссылке и больше нигде.
var giftCodeEnc = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

const giftCodeBytes = 16

// giftCodeFor выводит код подарка из секрета сервера, покупателя и ключа повтора: повтор покупки и «показать ссылку
// ещё раз» получают тот же код. В базе лежит хэш кода и ключ, а без секрета сервера ключ код не открывает.
func (c *Core) giftCodeFor(userID int64, key string) string {
	m := hmac.New(sha256.New, c.giftKey)
	m.Write([]byte("gift|" + itoa(userID) + "|" + key))
	return giftCodeEnc.EncodeToString(m.Sum(nil)[:giftCodeBytes])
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

// BuyGift покупает подарок с баланса по ключу повтора. price это цена срока, которую абонент видел на экране
// (GiftQuote или список тарифов): другая цена в транзакции даёт ErrPriceChanged, ничего не списано, как у покупки
// тарифа. Цена совпала: она списывается, подарок записывается и отдаётся его код. Не хватает денег: ничего
// не списано, отдаётся недостача, пополнить можно на разницу.
// Повтор с тем же ключом отдаёт тот же подарок и тот же код, пока подарок не забран. Пока подарок не забрали, он ничего не продлевает и реферальный бонус не начисляется.
func (c *Core) BuyGift(ctx context.Context, userID, tariffID int64, days int, price int64, key string) (GiftOutcome, error) {
	if err := CheckRequestKey(key); err != nil {
		return GiftOutcome{}, err
	}
	if price <= 0 {
		return GiftOutcome{}, ErrInvalid
	}
	if !c.cfg.Bool("gifts.enabled") {
		return GiftOutcome{}, ErrGiftOff
	}
	code := c.giftCodeFor(userID, key)
	var out GiftOutcome
	err := c.asUser(ctx, userID, userAct{kind: "gift", legal: true, active: true}, key, func(tx Tx, buyer User, now time.Time) (bool, error) {
		out = GiftOutcome{}
		t, err := tx.Tariff(tariffID)
		if err != nil {
			return false, err
		}
		if !t.Active {
			return false, ErrTariffHidden
		}
		p, ok := t.period(days)
		if !ok {
			return false, ErrNoPeriod
		}
		if p.Price <= 0 {
			return false, ErrInvalid
		}
		if p.Price != price {
			return false, ErrPriceChanged
		}
		if buyer.Balance < p.Price {
			out.Short = &Shortfall{Price: p.Price, Balance: buyer.Balance, Missing: p.Price - buyer.Balance}
			return false, noteShort(tx, userID, "g"+itoa(tariffID), days, now)
		}
		g := Gift{BuyerID: userID, TariffID: tariffID, Days: days, Price: p.Price, CodeHash: giftHash(code), ReqKey: key,
			CreatedAt: now, ExpiresAt: now.Add(c.giftTTL())}
		if g.ID, err = tx.CreateGift(g); err != nil {
			return false, err
		}
		if _, err := debit(tx, now, entry{UserID: userID, Amount: p.Price, Reason: ReasonBuy,
			Ref: RefGift, RefID: g.ID, Comment: t.Name}); err != nil {
			return false, needMoney(tx, userID, p.Price, err)
		}
		out.Gift, out.Code = g, code
		return true, nil
	})
	if errors.Is(err, errReplayed) {
		return c.replayGift(ctx, code)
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
				if _, err := credit(tx, now, entry{UserID: g.BuyerID, Amount: g.Price, Reason: ReasonRefund,
					Ref: RefGiftRefund, RefID: g.ID, Comment: "подарок не забрали"}); err != nil && !errors.Is(err, ErrDuplicate) {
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
// Ничего не списывает и не записывает.
func (c *Core) GiftQuote(ctx context.Context, userID, tariffID int64, days int) (Shortfall, error) {
	if !c.cfg.Bool("gifts.enabled") {
		return Shortfall{}, ErrGiftOff
	}
	var q Shortfall
	err := c.store.Tx(ctx, func(tx Tx) error {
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
		if p.Price <= 0 {
			return ErrInvalid
		}
		q = Shortfall{Price: p.Price, Balance: buyer.Balance, Missing: max(p.Price-buyer.Balance, 0)}
		return nil
	})
	return q, err
}

// GiftTTLDays отдаёт, сколько дней живёт новый подарок: для текста «не заберут, деньги вернутся».
func (c *Core) GiftTTLDays() int { return int(c.giftTTL() / day) }

// replayGift отдаёт подарок, купленный по этому ключу раньше. Код возвращается, пока подарок ждёт получателя.
func (c *Core) replayGift(ctx context.Context, code string) (GiftOutcome, error) {
	out := GiftOutcome{Replayed: true}
	err := c.store.Tx(ctx, func(tx Tx) error {
		g, err := tx.GiftByHash(giftHash(code))
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		out.Gift = g
		if g.Status(c.clock.Now()) == "open" {
			out.Code = code
		}
		return nil
	})
	return out, err
}

// ownGift отдаёт подарок покупателя. Чужой или несуществующий подарок одинаково ErrNotFound.
func ownGift(tx Tx, userID, giftID int64) (Gift, error) {
	g, err := tx.GiftByID(giftID)
	if err != nil {
		return g, err
	}
	if g.BuyerID != userID {
		return g, ErrNotFound
	}
	return g, nil
}

// giftOpenErr говорит покупателю, почему подарок уже не ждёт получателя: получен; вернулся, и цена целиком на балансе
// (срок вышел или покупатель отменил его сам); закрыт возвратом платежа покупателя. Закрытый так подарок возвращает
// на баланс только то, что сверх возвращённого платежа (closeGifts), поэтому меньше своей цены.
func giftOpenErr(tx Tx, g Gift) error {
	switch {
	case g.ClaimedBy != 0:
		return ErrGiftClaimed
	case g.RefundedAt.IsZero():
		return nil
	}
	back, err := tx.AmountByRef(RefGiftRefund, g.ID)
	if err != nil {
		return err
	}
	if back < g.Price {
		return ErrGiftClosed
	}
	return ErrGiftBack
}

// GiftCode отдаёт код подарка, который ждёт получателя, чтобы покупатель мог показать ссылку заново.
func (c *Core) GiftCode(ctx context.Context, userID, giftID int64) (string, Gift, error) {
	var g Gift
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if g, err = ownGift(tx, userID, giftID); err != nil {
			return err
		}
		if err := giftOpenErr(tx, g); err != nil {
			return err
		}
		if !c.clock.Now().Before(g.ExpiresAt) || g.ReqKey == "" {
			return ErrGiftGone
		}
		return nil
	})
	if err != nil {
		return "", g, err
	}
	return c.giftCodeFor(userID, g.ReqKey), g, nil
}

// CancelGift возвращает покупателю цену подарка, который ещё не забрали: ссылка перестаёт работать.
// Подарок помечается возвращённым и деньги возвращаются одной транзакцией, повтор денег не двигает.
func (c *Core) CancelGift(ctx context.Context, userID, giftID int64) (Gift, error) {
	var g Gift
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		if g, err = ownGift(tx, userID, giftID); err != nil {
			return err
		}
		if err := giftOpenErr(tx, g); err != nil {
			return err
		}
		now := c.clock.Now()
		if ok, err := tx.RefundGiftRow(g.ID, now); err != nil {
			return err
		} else if !ok {
			return ErrGiftClaimed
		}
		g.RefundedAt = now
		_, err = credit(tx, now, entry{UserID: userID, Amount: g.Price, Reason: ReasonRefund,
			Ref: RefGiftRefund, RefID: g.ID, Comment: "подарок возвращён покупателем"})
		return err
	})
	return g, err
}
