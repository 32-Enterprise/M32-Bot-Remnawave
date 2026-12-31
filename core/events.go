package core

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// PanelEvent это событие из вебхука панели, уже проверенное по подписи.
type PanelEvent struct {
	Scope    string // user, node, service и т.п.
	Name     string // например user.limited
	TgID     int64
	Username string
	// PanelUUID это идентификатор пользователя в панели: по имени e<номер> абонента без Telegram находят только с ним.
	PanelUUID string
	// SubURL это ссылка подписки из события, пусто: панель её не прислала.
	SubURL string
}

// Имена событий панели, на которые ядро отвечает.
const (
	EventTrafficLimited = "user.limited"
	ScopeNode           = "node"
)

// HandlePanelEvent отвечает на событие панели. Абонент, у которого кончился трафик, получает предложение
// продлить (не чаще раза в день). События нод уходят админам. Перевыпуск ссылки в панели ставит синхронизацию
// подписки, и база узнаёт новую ссылку. Остальное ядро не трогает: сроки и включение абонента ведёт база.
func (c *Core) HandlePanelEvent(ctx context.Context, ev PanelEvent) error {
	now := c.clock.Now()
	switch {
	case ev.Scope == ScopeNode:
		return c.tx(ctx, func(tx Tx) error {
			return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.panel_event",
				Vars: map[string]string{"event": ev.Name}}, now)
		})
	case ev.Name == EventTrafficLimited:
		return c.tx(ctx, func(tx Tx) error {
			u, err := eventUser(tx, ev)
			if errors.Is(err, ErrNotFound) {
				return nil // абонент не наш
			}
			if err != nil {
				return err
			}
			fresh, err := tx.AddNotice(u.ID, "traffic_limited", now.Format("2006-01-02"), now)
			if err != nil || !fresh {
				return err
			}
			key, err := trafficKey(tx, u.ID)
			if err != nil {
				return err
			}
			return enqueueNotify(tx, NotifyTask{UserID: u.ID, Key: key}, now)
		})
	case ev.Name == EventLinkRevoked:
		return c.tx(ctx, func(tx Tx) error { return linkRevoked(tx, ev, now) })
	}
	return nil
}

// trafficKey это текст о кончившемся трафике. Пробному свой: трафик у него не обновится, «тариф побольше» ему
// не о чем, а при trial.traffic_hidden он и лимита не видел. Остальным прежний.
func trafficKey(tx Tx, userID int64) (string, error) {
	s, err := tx.SubByUser(userID)
	if errors.Is(err, ErrNotFound) {
		return "notify.traffic_limited", nil
	}
	if err != nil {
		return "", err
	}
	if s.Trial {
		return "notify.trial_traffic", nil
	}
	return "notify.traffic_limited", nil
}

// eventUser находит абонента события: по Telegram ID, а если его нет, по имени вида u<Telegram ID>
// или e<номер> (абонент без Telegram).
func eventUser(tx Tx, ev PanelEvent) (User, error) {
	tg := ev.TgID
	if tg == 0 {
		if rest, ok := strings.CutPrefix(ev.Username, "e"); ok {
			id, err := strconv.ParseInt(rest, 10, 64)
			if err != nil || id <= 0 {
				return User{}, ErrNotFound
			}
			u, err := tx.User(id)
			if err != nil || u.TgID != 0 {
				return User{}, ErrNotFound // имя e<номер> бывает только у абонента без Telegram
			}
			// Имя в панели может задать кто угодно, поэтому одного имени мало: пользователь в панели должен быть
			// подпиской этого абонента.
			s, err := tx.SubByUser(u.ID)
			if err != nil || ev.PanelUUID == "" || s.PanelUUID != ev.PanelUUID {
				return User{}, ErrNotFound
			}
			return u, nil
		}
		n, err := strconv.ParseInt(strings.TrimPrefix(ev.Username, "u"), 10, 64)
		if err != nil || !strings.HasPrefix(ev.Username, "u") {
			return User{}, ErrNotFound
		}
		tg = n
	}
	return tx.UserByTg(tg)
}
