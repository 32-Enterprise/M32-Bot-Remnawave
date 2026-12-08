package core

import (
	"context"
	"unicode/utf8"
)

// designFailReasons это причины, по которым кабинет откатился со своего дизайна на «Карту»: timeout, дизайн
// не прислал hello за 15 секунд; load, фрейм дизайна не загрузился; ready, дизайн прислал hello, но не позвал
// ready за 15 секунд после init; version, дизайн не знает версию протокола кабинета.
var designFailReasons = map[string]bool{"timeout": true, "load": true, "ready": true, "version": true}

// DesignFailed пишет в журнал Worker, что свой дизайн не ответил у абонента и тот видит «Карту». Одна запись
// на сессию: повтор той же сессии (перезагрузка страницы, второй сбой) ничего не пишет, поток запросов журнал
// не засорит. Причина только из списка, иначе ErrInvalid.
func (c *Core) DesignFailed(ctx context.Context, userID int64, sessionID, reason string) error {
	if !designFailReasons[reason] || sessionID == "" {
		return ErrInvalid
	}
	first := false
	err := c.tx(ctx, func(tx Tx) error {
		if _, err := tx.User(userID); err != nil {
			return err
		}
		var err error
		first, err = tx.AddNotice(userID, "design_fail", sessionID, c.clock.Now())
		return err
	})
	if err != nil || !first {
		return err
	}
	d, _ := c.ActiveDesign()
	c.log.Warn("свой дизайн не ответил, абонент видит «Карту»", "reason", reason, "user", userID, "source", d.Source, "url", d.URL)
	return nil
}

// DesignErrorMax это предел текста ошибки JS своего дизайна в знаках: столько же пропускает мост.
const DesignErrorMax = 1024

// DesignError пишет в журнал Worker ошибку JS своего дизайна у абонента: текст как прислала страница, одна запись
// на сессию, отдельно от отката на «Карту». Пустой или длиннее DesignErrorMax текст и сессия без номера: ErrInvalid.
func (c *Core) DesignError(ctx context.Context, userID int64, sessionID, message string) error {
	if sessionID == "" || message == "" || !utf8.ValidString(message) || utf8.RuneCountInString(message) > DesignErrorMax {
		return ErrInvalid
	}
	first := false
	err := c.tx(ctx, func(tx Tx) error {
		if _, err := tx.User(userID); err != nil {
			return err
		}
		var err error
		first, err = tx.AddNotice(userID, "design_error", sessionID, c.clock.Now())
		return err
	})
	if err != nil || !first {
		return err
	}
	d, _ := c.ActiveDesign()
	c.log.Warn("ошибка JS в своём дизайне у абонента", "message", message, "user", userID, "source", d.Source, "url", d.URL)
	return nil
}
