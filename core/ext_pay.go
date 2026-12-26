package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
	"unicode/utf8"
)

// Общий баланс: деньги абонента лежат в боте, а свой сайт владельца показывает их и списывает за покупки у себя.
// Каждое действие сайта несёт ref, номер платежа на сайте. Отметки о ref вечные (не req_, их CleanCabinet стирает
// через сутки): сайт вправе повторить запрос и через неделю, второго списания не будет.
const (
	extPayMark  = "ext_pay"      // ref уже списан, абонент 0: ref один на весь сайт
	extPaySum   = "ext_pay_sum"  // чей это ref и на какую сумму, у абонента
	extVoidMark = "ext_pay_void" // ref отменён, абонент 0: списать по нему больше нельзя
	// maxExtPay это потолок одного списания, копейки: 100 подписок на год с запасом. Больше бывает только ошибкой сайта.
	maxExtPay      = 100_000_000
	maxExtPayTitle = 120
)

var (
	// ErrExtRef это ref, который уже списал другого абонента или другую сумму.
	ErrExtRef = errors.New("этот номер платежа сайта уже занят")
	// ErrExtVoid это ref, который сайт сам отменил.
	ErrExtVoid = errors.New("этот платёж сайт уже отменил")
)

// ExtCharge это списание с баланса бота за покупку на сайте. Amount в копейках, Title видит владелец в истории.
type ExtCharge struct {
	TgID   int64
	Amount int64
	Ref    string
	Title  string
}

func (p ExtCharge) check() error {
	if p.TgID <= 0 || p.Amount <= 0 || p.Amount > maxExtPay || p.Ref == "" || len(p.Ref) > maxExtRef ||
		!utf8.ValidString(p.Ref) || !utf8.ValidString(p.Title) || utf8.RuneCountInString(p.Title) > maxExtPayTitle {
		return ErrInvalid
	}
	return nil
}

// key это ref в виде ключа отметки и истории: длина и алфавит у сайта свои.
func (p ExtCharge) key() string {
	sum := sha256.Sum256([]byte(p.Ref))
	return "ext_" + hex.EncodeToString(sum[:20])
}

func (p ExtCharge) sumKey() string { return p.key() + ":" + itoa(p.Amount) }

// ExtBalance отдаёт баланс абонента для показа на сайте, копейки. Абонента в боте нет: ErrNotFound. Пускать
// сюда, в ExtPay и в ExtPayVoid можно только после ExtAuth.
func (c *Core) ExtBalance(ctx context.Context, tgID int64) (int64, error) {
	if tgID <= 0 {
		return 0, ErrInvalid
	}
	u, err := c.store.UserByTg(ctx, tgID)
	if err != nil {
		return 0, err
	}
	return u.Balance, nil
}

// ExtPay списывает с баланса покупку на сайте и отдаёт остаток. Повтор с тем же ref ничего не списывает и отдаёт
// остаток. Денег мало: ErrNotEnoughMoney, ничего не запомнено, после пополнения тот же ref пройдёт. Ref отменён:
// ErrExtVoid. Ref другого абонента или другой суммы: ErrExtRef.
func (c *Core) ExtPay(ctx context.Context, p ExtCharge) (int64, error) {
	if err := p.check(); err != nil {
		return 0, err
	}
	var left int64
	paid := false
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := tx.UserByTg(p.TgID)
		if err != nil {
			return err
		}
		done, err := extPaid(tx, u.ID, p)
		if err != nil {
			return err
		}
		if void, err := tx.HasNotice(0, extVoidMark, p.key()); err != nil {
			return err
		} else if void {
			return ErrExtVoid
		}
		left = u.Balance
		if done {
			return nil
		}
		if !u.BannedAt.IsZero() {
			return ErrBanned
		}
		if _, err := debit(tx, now, entry{UserID: u.ID, Amount: p.Amount, Reason: ReasonBuy, Ref: RefSite,
			Key: p.key(), Comment: p.Title}); err != nil {
			return err
		}
		if _, err := tx.AddNotice(0, extPayMark, p.key(), now); err != nil {
			return err
		}
		if _, err := tx.AddNotice(u.ID, extPaySum, p.sumKey(), now); err != nil {
			return err
		}
		left, paid = u.Balance-p.Amount, true
		return nil
	})
	if err != nil {
		return 0, err
	}
	if paid {
		c.log.Info("сайт списал с баланса", "tg", p.TgID, "amount", p.Amount, "ref", p.Ref)
	}
	return left, nil
}

// ExtPayVoid отменяет списание сайта и отдаёт остаток: деньги были списаны, они возвращаются на баланс один раз,
// а не были, ref закрывается, и опоздавший ExtPay по нему не пройдёт. Так сайт, не дождавшийся ответа, знает, чем
// всё кончилось. Забаненному деньги возвращаются тоже.
func (c *Core) ExtPayVoid(ctx context.Context, p ExtCharge) (int64, error) {
	if err := p.check(); err != nil {
		return 0, err
	}
	var left int64
	back := false
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := tx.UserByTg(p.TgID)
		if err != nil {
			return err
		}
		done, err := extPaid(tx, u.ID, p)
		if err != nil {
			return err
		}
		left = u.Balance
		first, err := tx.AddNotice(0, extVoidMark, p.key(), now)
		if err != nil || !first || !done {
			return err
		}
		if err := extReturn(tx, u.ID, p, now); err != nil {
			return err
		}
		left, back = u.Balance+p.Amount, true
		return nil
	})
	if err != nil {
		return 0, err
	}
	if back {
		c.log.Info("сайт вернул деньги на баланс", "tg", p.TgID, "amount", p.Amount, "ref", p.Ref)
	}
	return left, nil
}

func extReturn(tx Tx, userID int64, p ExtCharge, now time.Time) error {
	_, err := credit(tx, now, entry{UserID: userID, Amount: p.Amount, Reason: ReasonRefund, Ref: RefSiteVoid,
		Key: p.key(), Comment: p.Title})
	return err
}

// extPaid говорит, списан ли уже ref именно у этого абонента и на эту сумму. Списан, но не так: ErrExtRef.
func extPaid(tx Tx, userID int64, p ExtCharge) (bool, error) {
	used, err := tx.HasNotice(0, extPayMark, p.key())
	if err != nil || !used {
		return false, err
	}
	same, err := tx.HasNotice(userID, extPaySum, p.sumKey())
	if err != nil {
		return false, err
	}
	if !same {
		return false, ErrExtRef
	}
	return true, nil
}
