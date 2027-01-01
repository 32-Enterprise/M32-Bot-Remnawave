package panel

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// flexInt читает число, которое панель может прислать и числом, и строкой.
type flexInt int64

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = flexInt(n)
	return nil
}

// seenAt это время первого подключения абонента. Панель шлёт строку ISO или null. known отличает null («не
// подключался») от поля, которого нет. Непонятное значение не ошибка и не «не подключался», а неизвестно:
// из-за поля для напоминания синхронизация абонента падать не должна.
type seenAt struct {
	at    time.Time
	known bool
}

func (t *seenAt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*t = seenAt{known: true}
		return nil
	}
	var v time.Time
	if json.Unmarshal(b, &v) == nil {
		*t = seenAt{at: v.UTC(), known: true}
	}
	return nil
}

// wireUser это абонент так, как его присылает панель (поля обеих версий).
type wireUser struct {
	UUID            string          `json:"uuid"`
	ID              flexInt         `json:"id"`
	Username        string          `json:"username"`
	Status          string          `json:"status"`
	ExpireAt        time.Time       `json:"expireAt"`
	ShortUUID       string          `json:"shortUuid"`
	SubscriptionURL string          `json:"subscriptionUrl"`
	TelegramID      flexInt         `json:"telegramId"`
	TrafficLimit    flexInt         `json:"trafficLimitBytes"`
	Strategy        string          `json:"trafficLimitStrategy"`
	DeviceLimit     flexInt         `json:"hwidDeviceLimit"`
	Squads          json.RawMessage `json:"activeInternalSquads"`
	Description     *string         `json:"description"`
	// Первое подключение: в 2.x новее и 3.x внутри userTraffic, в старых 2.x на верхнем уровне.
	FirstConnected seenAt `json:"firstConnectedAt"`
	Traffic        struct {
		FirstConnected seenAt `json:"firstConnectedAt"`
	} `json:"userTraffic"`
}

func (c contract) result(u wireUser, created bool) Result {
	squads, _ := squadsOf(u.Squads) // нечитаемые сквады дают пустой список: сверять тут нечего
	return Result{
		PanelID:         c.refOf(u),
		Username:        u.Username,
		ShortUUID:       u.ShortUUID,
		SubscriptionURL: u.SubscriptionURL,
		ExpireAt:        u.ExpireAt.UTC(),
		// LIMITED значит, что кончился трафик, а не что админ выключил: абонент включён, сверке трогать нечего.
		Enabled:          u.Status == "ACTIVE" || u.Status == "LIMITED",
		DeviceLimit:      int(u.DeviceLimit),
		Squads:           squads,
		Created:          created,
		FirstConnectedAt: u.firstConnected().at,
		ConnectKnown:     u.firstConnected().known,
	}
}

// firstConnected это первое подключение из userTraffic, а у старых 2.x с верхнего уровня.
func (u wireUser) firstConnected() seenAt {
	if !u.Traffic.FirstConnected.at.IsZero() || !u.FirstConnected.known {
		return u.Traffic.FirstConnected
	}
	return u.FirstConnected
}

// expireText переводит срок в текст для панели. Панель 2.x и 3.x не принимает в обновлении срок в прошлом,
// поэтому такой срок сдвигается на две минуты вперёд: отключение со сроком, который уже вышел, доходит до панели.
func expireText(t, now time.Time) string {
	t = t.UTC().Truncate(time.Millisecond)
	if !t.After(now) {
		t = now.Add(2 * time.Minute).UTC().Truncate(time.Millisecond)
	}
	return t.Format("2006-01-02T15:04:05.000Z")
}

// payload собирает тело создания или обновления абонента из состояния.
func payload(s State, now time.Time) map[string]any {
	status := "DISABLED"
	if s.Enabled {
		status = "ACTIVE"
	}
	strategy := s.Strategy
	if strategy == "" {
		strategy = NoReset
	}
	body := map[string]any{
		"username":             s.Username,
		"status":               status,
		"expireAt":             expireText(s.ExpireAt, now),
		"trafficLimitBytes":    s.TrafficLimitBytes,
		"trafficLimitStrategy": string(strategy),
	}
	if !s.KeepDeviceLimit {
		body["hwidDeviceLimit"] = s.DeviceLimit
	}
	if len(s.Squads) > 0 {
		body["activeInternalSquads"] = s.Squads
	}
	if s.TelegramID != 0 {
		body["telegramId"] = s.TelegramID
	}
	if s.Description != "" {
		body["description"] = s.Description
	}
	return body
}
