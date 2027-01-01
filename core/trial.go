package core

import (
	"context"
	"errors"
	"time"
)

// Trial выдаёт пробный период. Один раз за всё время и только тому, у кого ещё не было подписки.
// Всем вместе не больше trial.max_per_hour за час: пачка новых аккаунтов Telegram не разберёт серверы,
// а владелец узнает о потоке тревогой. Сквады пробного не выбраны: ErrTrialNoSquad, пробный не выдаётся.
func (c *Core) Trial(ctx context.Context, userID int64) (Subscription, error) {
	if err := c.asUser(ctx, userID, userAct{legal: true}, "", nil); err != nil {
		return Subscription{}, err
	}
	if !c.FreeTrialOn() {
		return Subscription{}, ErrTrialOff
	}
	if !c.trialReady() {
		return Subscription{}, ErrTrialNoSquad
	}
	if err := c.trialForEmail(ctx, userID); err != nil {
		return Subscription{}, err
	}
	days := int(c.cfg.Int("trial.days"))
	// Канал проверяется до транзакции: это запрос в Telegram, базу он держать не должен.
	if err := c.checkChannel(ctx, userID); err != nil {
		return Subscription{}, err
	}
	var out Subscription
	full := false
	err := c.tx(ctx, func(tx Tx) error {
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if u.TrialUsed {
			return ErrTrialUsed
		}
		if _, err := tx.SubByUser(userID); !errors.Is(err, ErrNotFound) {
			if err != nil {
				return err
			}
			return ErrTrialUsed
		}
		now := c.clock.Now()
		if max := int(c.cfg.Int("trial.max_per_hour")); max > 0 {
			if err := countTry(tx, "trial:all", max, time.Hour, now); err != nil {
				full = errors.Is(err, ErrTooManyTries)
				return err
			}
		}
		out = newTrialSub(userID, days, now)
		if out.ID, err = tx.SaveSub(out); err != nil {
			return err
		}
		if err := tx.SetTrialUsed(userID); err != nil {
			return err
		}
		vars := userVars(u)
		vars["days"] = itoa(int64(days))
		if err := enqueueAdmin(tx, AdminTask{Topic: TopicTrials, Key: "admin.trial", Vars: vars}, now); err != nil {
			return err
		}
		return enqueueSync(tx, out.ID, now)
	})
	if full {
		now := c.clock.Now()
		_ = c.tx(ctx, func(tx Tx) error {
			first, err := tx.AddNotice(0, "trial_limit", now.Truncate(time.Hour).Format(time.RFC3339), now)
			if err != nil || !first {
				return err
			}
			return c.alert(tx, "admin.trial_limit", map[string]string{"max": itoa(c.cfg.Int("trial.max_per_hour"))}, now)
		})
		return Subscription{}, ErrTrialBusy
	}
	return out, err
}

// TrialOpen говорит, предлагать ли абоненту пробный период: он включён, сквады пробного выбраны, абонент его
// не брал и подписки не было. Бот и кабинет показывают кнопку по этому правилу, а выдаёт и проверяет Trial.
func (c *Core) TrialOpen(u User, hasSub bool) bool {
	if u.TgID == 0 && !c.cfg.Bool("trial.email") {
		return false
	}
	_, paid := c.PaidTrial()
	return (c.FreeTrialFor(u) || paid) && c.trialReady() && !u.TrialUsed && !hasSub
}

// FreeTrialFor говорит, что пробный без оплаты предлагается этому абоненту: он включён (FreeTrialOn) и абоненту
// не закрыт (mailTrialClosed).
func (c *Core) FreeTrialFor(u User) bool {
	return c.FreeTrialOn() && !c.mailTrialClosed(u)
}

// mailTrialClosed говорит, что абоненту без Telegram пробный без оплаты не выдаётся: он не включён настройкой
// trial.email (завести почту проще, чем Telegram) или задан канал пробного (подписку на канал проверяют
// по Telegram ID).
func (c *Core) mailTrialClosed(u User) bool {
	return u.TgID == 0 && (!c.cfg.Bool("trial.email") || c.trialChannel() != "")
}

// trialSquads это сквады пробного периода из настроек.
func (c *Core) trialSquads() []string { return splitList(c.cfg.String("trial.squads")) }

// trialReady говорит, что пробный можно выдать: сквады выбраны. Без них абонент появился бы в панели без единого
// сервера, поэтому пробный (обычный и платный) не выдаётся, а владелец видит это в «Нужно внимание».
func (c *Core) trialReady() bool { return len(c.trialSquads()) > 0 }

// trialForEmail не даёт пробный абоненту без Telegram, которому он закрыт (mailTrialClosed): ответ «пробный
// недоступен», а не просьба подписаться на канал, которую такой абонент выполнить не может.
func (c *Core) trialForEmail(ctx context.Context, userID int64) error {
	u, err := c.store.User(ctx, userID)
	if err != nil {
		return err
	}
	if c.mailTrialClosed(u) {
		return ErrTrialOff
	}
	return nil
}
