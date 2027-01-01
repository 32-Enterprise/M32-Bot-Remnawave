package api

import "time"

// LoginMethodsResponse говорит, какими способами можно войти в браузере. Telegram есть всегда.
type LoginMethodsResponse struct {
	Email bool `json:"email"`
}

// EmailStartRequest просит код входа на почту. Lang это язык интерфейса страницы: на нём напишется письмо.
type EmailStartRequest struct {
	Email string `json:"email"`
	Lang  string `json:"lang"`
}

// EmailVerifyRequest это почта и код из письма. Lang это язык интерфейса страницы: на нём заводится новый аккаунт.
type EmailVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
	Lang  string `json:"lang"`
}

// LinkEmailStartRequest просит код на новую почту аккаунта.
type LinkEmailStartRequest struct {
	Email string `json:"email"`
}

// LinkEmailVerifyRequest это новая почта аккаунта и код из письма.
type LinkEmailVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// LinkTgResponse это ссылка в бота для привязки Telegram к аккаунту по почте.
type LinkTgResponse struct {
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
}

// OnRequest включает или выключает настройку абонента. Поле on обязательно.
type OnRequest struct {
	On *bool `json:"on"`
}
