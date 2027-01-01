package panel

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error это ошибка общения с панелью. Токен в тексте всегда заменён на ***.
type Error struct {
	// Status это код ответа панели, 0 если до панели не достучались.
	Status int
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

// IsRetryable говорит, что запрос можно повторить позже: панель не ответила,
// ответила 5xx или попросила не частить (429). Ошибки 4xx повтор не лечит.
func IsRetryable(err error) bool {
	var pe *Error
	if !errors.As(err, &pe) {
		return false
	}
	return pe.Status == 0 || pe.Status >= 500 || pe.Status == http.StatusTooManyRequests
}

// ErrOtherUser это ответ на чтение абонента, когда под его сохранённым идентификатором в панели другой
// пользователь. IsNotFound для неё истинно.
var ErrOtherUser = &Error{Status: http.StatusNotFound, Msg: "под этим идентификатором другой пользователь"}

// IsNotFound говорит, что панель не нашла то, о чём спросили.
func IsNotFound(err error) bool {
	var pe *Error
	return errors.As(err, &pe) && pe.Status == http.StatusNotFound
}

// IsAuth говорит, что панель не приняла токен.
func IsAuth(err error) bool {
	var pe *Error
	return errors.As(err, &pe) && (pe.Status == http.StatusUnauthorized || pe.Status == http.StatusForbidden)
}

func (c *Client) statusError(method, path string, status int, body []byte) *Error {
	text := fmt.Sprintf("panel: %s %s: ответ %d", method, path, status)
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		text += " (панель не приняла токен)"
	} else if snippet := strings.TrimSpace(string(body)); snippet != "" {
		text += ": " + cut(c.redact(snippet), 200) // сначала чистим, потом режем: обрывок токена на краю не останется
	}
	return &Error{Status: status, Msg: text}
}

// redirectError это ответ-перенаправление: по адресу из PANEL_URL панели нет (переехала, на старом адресе стоит
// перенаправление). Клиент по перенаправлениям не ходит, и до панели он не достучался.
func (c *Client) redirectError(method, path string, status int, location string) *Error {
	text := fmt.Sprintf("panel: %s %s: ответ %d, перенаправление", method, path, status)
	if location = strings.TrimSpace(location); location != "" {
		text += " на " + cut(c.redact(location), 200)
	}
	return &Error{Status: 0, Msg: text + ": проверьте адрес панели в PANEL_URL"}
}

// emptyError это ответ без тела там, где панель отдаёт данные: так отвечает прокси без нужного маршрута, а не панель.
func emptyError(method, path string, status int) *Error {
	return &Error{Status: 0, Msg: fmt.Sprintf("panel: %s %s: ответ %d без тела: проверьте адрес панели в PANEL_URL", method, path, status)}
}

func (c *Client) netError(method, path string, err error) *Error {
	text := fmt.Sprintf("panel: %s %s: панель недоступна: %s", method, path, c.redact(err.Error()))
	return &Error{Status: 0, Msg: text}
}

// redact прячет токен и куку ворот, если они вдруг попали в чужой текст.
func (c *Client) redact(s string) string {
	for _, v := range []string{c.token, c.cookie} {
		if v != "" {
			s = strings.ReplaceAll(s, v, "***")
		}
	}
	return s
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "..."
}
