package core

import (
	"strconv"
	"time"
)

// enqueueMailOnly ставит только письмо: тем, у кого нет Telegram, и тем, кто выбрал письма. В Telegram ничего не уходит:
// абонент в боте и так видит итог на экране, а лишнее сообщение после каждой покупки ему ни к чему.
func enqueueMailOnly(tx Tx, n NotifyTask, now time.Time) error {
	u, err := tx.User(n.UserID)
	if err != nil {
		return err
	}
	if !mailWanted(u, n.Key) {
		return nil
	}
	return enqueueMail(tx, MailTask{UserID: n.UserID, Key: n.Key, Vars: n.Vars}, now)
}

// buyReceipt ставит письмо с чеком о покупке: срок и дата, с которой действует подписка.
func buyReceipt(tx Tx, userID int64, days int, sub Subscription, now time.Time) error {
	n := NotifyTask{UserID: userID, Key: "notify.bought",
		Vars: map[string]string{"days": strconv.Itoa(days), "until": sub.ExpiresAt.Format("02.01.2006")}}
	if sub.NextTariffID != 0 { // встало сменой: срок пока прежний
		n = NotifyTask{UserID: userID, Key: "notify.bought_queued",
			Vars: map[string]string{"days": strconv.Itoa(days), "from": sub.ExpiresAt.Format("02.01.2006")}}
	}
	return enqueueMailOnly(tx, n, now)
}
