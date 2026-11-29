package api

// LoginMethodsResponse говорит, какими способами можно войти в браузере. Telegram есть всегда.
type LoginMethodsResponse struct {
	Email bool `json:"email"`
}

// EmailStartRequest просит код входа на почту. Lang это язык интерфейса страницы: на нём напишется письмо.
type EmailStartRequest struct {
	Email string `json:"email"`
	Lang  string `json:"lang"`
}

// EmailVerifyRequest это почта и код из письма.
type EmailVerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}
