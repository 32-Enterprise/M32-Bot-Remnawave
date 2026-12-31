package core

import (
	"context"
	"errors"
	"time"
)

// EventLinkRevoked это перевыпуск ссылки подписки в панели.
const EventLinkRevoked = "user.revoked"

// takeLink запоминает ссылку подписки, которую выдаёт панель. Подписку, у которой за проход сверки сменились номер
// в панели или ссылка, не трогает: их поменяло что-то другое, и это свежее.
func (c *Core) takeLink(ctx context.Context, s Subscription, link string) error {
	taken := false
	err := c.store.Tx(ctx, func(tx Tx) error {
		fresh, err := tx.Sub(s.ID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if fresh.PanelUUID != s.PanelUUID || fresh.SubURL != s.SubURL {
			return nil
		}
		fresh.SubURL = link
		_, err = tx.SaveSub(fresh)
		taken = err == nil
		return err
	})
	if taken {
		c.log.Info("сверка: ссылка подписки сменилась в панели и записана в базу", "sub", s.ID)
	}
	return err
}

// linkRevoked отвечает на перевыпуск ссылки в панели: ставит синхронизацию подписки, а она запишет ссылку, которую
// панель выдаёт сейчас. Ссылку из события ядро само не пишет: события приходят не по порядку, и старое затёрло бы
// новую. Ссылка в событии та же, что в базе: делать нечего. Пользователь события должен быть абонентом подписки под
// этим номером (имя, второе имя или Telegram ID), иначе событие не про неё.
func linkRevoked(tx Tx, ev PanelEvent, now time.Time) error {
	s, err := tx.SubByPanel(ev.PanelUUID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if ev.SubURL != "" && ev.SubURL == s.SubURL {
		return nil
	}
	u, err := tx.User(s.UserID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !panelWho(s, u).owns(ev.Username, ev.TgID) {
		return nil
	}
	return enqueueSync(tx, s.ID, now)
}

// owns говорит, что пользователь панели с именем name и Telegram ID tg это абонент p: совпадает имя, второе имя или
// Telegram ID. Так же своего абонента узнаёт клиент панели.
func (p PanelUser) owns(name string, tg int64) bool {
	if name != "" && (name == p.Username || name == p.AltUsername) {
		return true
	}
	return p.TgID != 0 && tg == p.TgID
}
