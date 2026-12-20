package api

import "time"

// LoginStartResponse это начатый вход в браузере: id для опроса, код для сверки и ссылка на бота. ExpiresIn
// это секунды до конца срока: страница отсчитывает их от ответа, часы устройства могут спешить или отставать.
type LoginStartResponse struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
	ExpiresIn int       `json:"expires_in"`
}

// LoginPollResponse это состояние входа: pending, confirmed, rejected или expired.
type LoginPollResponse struct {
	State string `json:"state"`
}
