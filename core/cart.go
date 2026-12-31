package core

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// PendingBuy это запомненный выбор абонента: что купить, когда придут деньги.
type PendingBuy struct {
	UserID   int64
	TariffID int64
	Days     int
	// Trial значит, что выбор это платный пробный период: TariffID и Days тогда тариф, который включится после него.
	Trial bool
	// Price это цена, которую абонент видел, когда выбирал, копейки: дороже корзина сама не купит (priceRaised).
	// 0 только у выбора, сделанного до обновления.
	Price     int64
	CreatedAt time.Time
}

// cartTTL это срок, после которого запомненный выбор устаревает.
const cartTTL = 24 * time.Hour

// RememberBuy запоминает выбор абонента, которому не хватило денег. Новый выбор заменяет старый. price это цена,
// которую абонент видел на экране (Quote).
func (c *Core) RememberBuy(ctx context.Context, userID, tariffID int64, days int, price int64) error {
	if price <= 0 {
		return ErrInvalid
	}
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return err
	}
	return c.tx(ctx, func(tx Tx) error {
		t, err := tx.Tariff(tariffID)
		if err != nil {
			return err
		}
		if _, ok := t.period(days); !ok {
			return ErrNoPeriod
		}
		now := c.clock.Now()
		if err := noteShort(tx, userID, itoa(tariffID), days, now); err != nil {
			return err
		}
		return tx.SetPendingBuy(PendingBuy{UserID: userID, TariffID: tariffID, Days: days, Price: price, CreatedAt: now})
	})
}

// buyFromCart покупает запомненный выбор после пополнения. Идёт отдельной транзакцией после зачисления,
// поэтому ошибка покупки никогда не отменяет само зачисление. Не хватает денег: выбор ждёт следующего пополнения.
// Выбор читается, покупается и стирается в одной транзакции: если его уже купили или стёрли другим запросом,
// второго списания нет. Подорожавший выбор не покупается (priceRaised).
func (c *Core) buyFromCart(ctx context.Context, userID int64) {
	var pb PendingBuy
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		pb, err = tx.PendingBuy(userID)
		if err != nil {
			return err
		}
		now := c.clock.Now()
		if now.Sub(pb.CreatedAt) > cartTTL {
			return tx.DeletePendingBuy(userID)
		}
		if raised, err := c.priceRaised(tx, pb, now); err != nil || raised {
			return err
		}
		var sub Subscription
		if pb.Trial {
			sub, err = c.buyTrialTx(tx, userID, pb.TariffID, pb.Days, now)
		} else {
			// Выбор покупается один раз: после покупки он стирается, новый выбор получает своё время.
			sub, err = c.buyTx(tx, userID, pb.TariffID, pb.Days, "cart:"+itoa(pb.CreatedAt.Unix()), now)
		}
		if err != nil {
			return err
		}
		if err := tx.DeletePendingBuy(userID); err != nil {
			return err
		}
		days := pb.Days
		if pb.Trial {
			days = sub.PeriodDays
		}
		n := NotifyTask{UserID: userID, Key: "notify.bought",
			Vars: map[string]string{"days": strconv.Itoa(days), "until": sub.ExpiresAt.Format("02.01.2006")}}
		if sub.NextTariffID != 0 { // встало сменой: срок пока прежний
			n = NotifyTask{UserID: userID, Key: "notify.bought_queued",
				Vars: map[string]string{"days": strconv.Itoa(pb.Days), "from": sub.ExpiresAt.Format("02.01.2006")}}
		}
		return enqueueNotify(tx, n, now)
	})
	if errors.Is(err, ErrNotFound) && pb.UserID == 0 {
		return // выбора нет
	}
	if permanent(err) {
		// Этот выбор уже не купить. Остальные ошибки (нехватка денег, сбой базы) оставляют выбор до следующего раза.
		c.log.Warn("умная корзина: выбор больше не купить", "user", userID, "err", err)
		_ = c.tx(ctx, func(tx Tx) error {
			cur, err := tx.PendingBuy(userID)
			if err != nil || !cur.CreatedAt.Equal(pb.CreatedAt) { // абонент успел выбрать другое: новый выбор не трогаем
				return err
			}
			return tx.DeletePendingBuy(userID)
		})
	}
}

// SetAutoRenew включает или выключает автопродление подписки с баланса.
func (c *Core) SetAutoRenew(ctx context.Context, userID int64, on bool) error {
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return err
	}
	return c.tx(ctx, func(tx Tx) error {
		s, err := tx.SubByUser(userID)
		if err != nil {
			return err
		}
		if s.Trial || s.Imported { // продлевать нечем: тарифа у подписки нет
			return ErrInvalid
		}
		if on {
			// Продлевать можно только тем сроком, который у тарифа есть (подписка с промокода могла быть на 7 дней).
			t, err := tx.Tariff(s.TariffID)
			if err != nil {
				return err
			}
			if _, ok := t.period(s.PeriodDays); !ok {
				return ErrNoPeriod
			}
		}
		s.AutoRenew, s.UpdatedAt = on, c.clock.Now()
		_, err = tx.SaveSub(s)
		return err
	})
}

// permanent говорит, что ошибка покупки не пройдёт сама: тариф удалён или скрыт, срока нет, бан, другой тариф.
func permanent(err error) bool {
	for _, e := range []error{ErrNoPeriod, ErrNotFound, ErrTariffHidden} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// AutoRenewDue продлевает с баланса подписки с автопродлением за autorenew.days_before дней до окончания
// тем же сроком, что куплен в прошлый раз. Окно не больше половины срока подписки, поэтому одна подписка
// не продлится дважды подряд. Не хватает денег: абонент один раз получает сумму, которой не хватает,
// а попытки идут дальше, и после пополнения продление пройдёт. Подписку, срок которой кончился без продления
// кассой-подпиской (просрочка в согласии), продлевает и после конца срока, в таком же окне: до конца срока
// продление ждало кассу. Подписку, всё окно которой бот не работал, продлевает её истечение (renewAtEnd).
// Окно не меньше дня: 0 в базе от прежних версий не выключает продление у всех.
func (c *Core) AutoRenewDue(ctx context.Context) (int, error) {
	now := c.clock.Now()
	before := time.Duration(max(c.cfg.Int("autorenew.days_before"), 1)) * day
	var subs, overdue []Subscription
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if subs, err = tx.ActiveSubsUntil(now.Add(before)); err != nil {
			return err
		}
		overdue, err = overdueSubs(tx, before, now)
		return err
	}); err != nil {
		return 0, err
	}
	var due []Subscription
	for _, s := range subs {
		if s.AutoRenew && !s.Trial && s.ExpiresAt.After(now) && s.ExpiresAt.Sub(now) <= renewWindow(s, before) {
			due = append(due, s)
		}
	}
	renewed := 0
	for _, s := range append(due, overdue...) {
		ok, err := c.renewOne(ctx, s, renewWindow(s, before), now)
		if err != nil {
			c.log.Warn("автопродление не прошло", "sub", s.ID, "err", err)
			continue
		}
		if ok {
			renewed++
		}
	}
	return renewed, nil
}

// renewWindow это окно автопродления подписки s: autorenew.days_before, но не больше половины её срока.
func renewWindow(s Subscription, before time.Duration) time.Duration {
	return min(before, time.Duration(s.PeriodDays)*day/2)
}

// renewOne продлевает одну подписку. После продления дата окончания уходит за окно, повтора нет.
// Окно проверяется заново внутри транзакции по свежей подписке: если абонент сам продлил её, пока шёл
// прогон, второго списания не будет. Тариф и срок тоже берутся из свежей подписки, а не из снимка.
// Истёкшую подписку продлевает, только если её срок кончился без продления кассой-подпиской (overdueEnd).
func (c *Core) renewOne(ctx context.Context, s Subscription, window time.Duration, now time.Time) (bool, error) {
	skipped := false
	err := c.tx(ctx, func(tx Tx) error {
		cur, err := tx.Sub(s.ID)
		if err != nil {
			return err
		}
		// Ждущая смена тарифа уже оплатила следующий период: продлевать текущий не нужно.
		if !cur.AutoRenew || cur.Status == SubDisabled || cur.ExpiresAt.Sub(now) > window || cur.NextTariffID != 0 {
			skipped = true
			return nil
		}
		if cur.Status != SubActive || !cur.ExpiresAt.After(now) {
			if over, err := overdueEnd(tx, cur, window, now); err != nil || !over {
				skipped = true
				return err
			}
		}
		// Автоплатёж раньше баланса: пока согласие в силе, продлевает оно. Отказы приостанавливают согласие,
		// и тогда продление идёт с баланса, как обычно.
		if _, covered, err := autopayCovers(tx, cur); err != nil || covered {
			skipped = true
			return err
		}
		return c.renewTx(tx, cur, now)
	})
	if err == nil {
		return !skipped, nil
	}
	if errors.Is(err, ErrBanned) {
		return false, nil // забаненного не продлеваем, но и автопродление не выключаем: бан могут снять
	}
	var need *NeedMoney
	switch {
	case errors.As(err, &need):
		// Сообщаем один раз на дату окончания, а пробовать будем и дальше.
		return false, c.tx(ctx, func(tx Tx) error {
			fresh, err := tx.AddNotice(s.UserID, "autorenew_fail", fmt.Sprintf("%d:%d", s.ID, s.ExpiresAt.Unix()), now)
			if err != nil || !fresh {
				return err
			}
			return enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.autorenew_fail",
				Vars: map[string]string{"missing": strconv.FormatInt(need.Missing, 10)}}, now)
		})
	case permanent(err):
		// Продлить этим сроком больше нельзя: выключаем автопродление и говорим абоненту.
		return false, c.tx(ctx, func(tx Tx) error {
			cur, err := tx.Sub(s.ID)
			if err != nil {
				return err
			}
			cur.AutoRenew, cur.UpdatedAt = false, now
			if _, err := tx.SaveSub(cur); err != nil {
				return err
			}
			return enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.autorenew_off"}, now)
		})
	}
	return false, err
}

// renewTx продлевает подписку s с баланса тем же сроком и говорит об этом абоненту. Ключ повтора это продление этого
// срока в этом состоянии подписки: после продления меняются и срок, и время правки.
func (c *Core) renewTx(tx Tx, s Subscription, now time.Time) error {
	key := fmt.Sprintf("renew:%d:%d", s.ExpiresAt.Unix(), s.UpdatedAt.Unix())
	sub, err := c.buyTx(tx, s.UserID, s.TariffID, s.PeriodDays, key, now)
	if err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.autorenew_ok",
		Vars: map[string]string{"until": sub.ExpiresAt.Format("02.01.2006")}}, now)
}

// renewAtEnd продлевает с баланса подписку с автопродлением, срок которой уже вышел: окно автопродления могло целиком
// пройти, пока бот не работал, или деньги пришли после последней попытки. Подписку, которую ведёт автоплатёж, не
// трогает. Денег не хватает или тариф больше не купить: false, подписка заканчивается обычным путём.
func (c *Core) renewAtEnd(tx Tx, s Subscription, now time.Time) (bool, error) {
	if !s.AutoRenew || s.Trial {
		return false, nil
	}
	if _, covered, err := autopayCovers(tx, s); err != nil || covered {
		return false, err
	}
	err := c.renewTx(tx, s, now)
	if errors.Is(err, ErrNotEnoughMoney) || errors.Is(err, ErrBanned) || permanent(err) {
		return false, nil
	}
	return err == nil, err
}
