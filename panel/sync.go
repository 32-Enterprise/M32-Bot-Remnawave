package panel

import (
	"context"
	"net/http"
	"net/url"
)

// Sync приводит абонента в панели к состоянию s. Находит абонента по
// сохранённому PanelID, иначе по имени. Если его нет, создаёт, если есть,
// обновляет. Повторный вызов с тем же состоянием ничего не меняет по сути.
func (c *Client) Sync(ctx context.Context, s State) (Result, error) {
	if err := s.validate(); err != nil {
		return Result{}, err
	}
	ct, err := c.current(ctx)
	if err != nil {
		return Result{}, err
	}
	existing, found, err := c.find(ctx, ct, s)
	if err != nil {
		return Result{}, err
	}
	body := payload(s, c.now())
	var u wireUser
	if !found {
		if err := c.do(ctx, http.MethodPost, "/api/users", body, &u); err != nil {
			return Result{}, err
		}
		return ct.result(u, true), nil
	}
	key, id := ct.identity(ct.refOf(existing))
	body[key] = id
	if s.TelegramID == 0 {
		body["telegramId"] = nil // без Telegram: панель стирает прежний Telegram ID, поля нет, и она его оставит
	}
	if s.Description == "" && s.StaleDescription != "" && existing.Description != nil && *existing.Description == s.StaleDescription {
		body["description"] = "" // служебная подпись прежних версий, панель показала бы её в приложении
	}
	if err := c.do(ctx, http.MethodPatch, "/api/users", body, &u); err != nil {
		return Result{}, err
	}
	return ct.result(u, false), nil
}

// find ищет абонента: сначала по сохранённому идентификатору, потом по имени, потом по второму имени. Под сохранённым
// идентификатором может оказаться другой пользователь: панель восстановили из копии или переехали на новую, а номера
// в 3.x идут заново. Такой идентификатор устарел, и абонента ищут по имени, как будто под ним никого нет.
func (c *Client) find(ctx context.Context, ct contract, s State) (wireUser, bool, error) {
	if ct.validRef(s.PanelID) {
		u, err := c.byRef(ctx, s.PanelID)
		if err == nil && s.owns(u) {
			return u, true, nil
		}
		if err != nil && !IsNotFound(err) {
			return wireUser{}, false, err
		}
	}
	names := []string{s.Username}
	if s.AltUsername != s.Username {
		names = append(names, s.AltUsername)
	}
	for _, name := range names {
		if name == "" {
			continue // без имени искать нечего
		}
		u, err := c.byUsername(ctx, name)
		if err == nil {
			return u, true, nil
		}
		if !IsNotFound(err) {
			return wireUser{}, false, err
		}
	}
	return wireUser{}, false, nil
}

// owns говорит, что пользователь панели u это абонент s: совпадает имя, второе имя или Telegram ID.
func (s State) owns(u wireUser) bool {
	if u.Username != "" && (u.Username == s.Username || u.Username == s.AltUsername) {
		return true
	}
	return s.TelegramID != 0 && int64(u.TelegramID) == s.TelegramID
}

// Get читает абонента s из панели по сохранённому идентификатору. Под ним другой пользователь (не совпали ни имя,
// ни второе имя, ни Telegram ID): ответ «не найден», как будто абонента нет. Нужен для сверки с базой.
func (c *Client) Get(ctx context.Context, s State) (Result, error) {
	ct, err := c.current(ctx)
	if err != nil {
		return Result{}, err
	}
	if !ct.validRef(s.PanelID) {
		return Result{}, &Error{Status: http.StatusNotFound, Msg: "абонент не найден"}
	}
	u, err := c.byRef(ctx, s.PanelID)
	if err != nil {
		return Result{}, err
	}
	if !s.owns(u) {
		return Result{}, &Error{Status: http.StatusNotFound, Msg: "под этим идентификатором другой абонент"}
	}
	return ct.result(u, false), nil
}

// userPath это путь абонента для действий над ним.
func userPath(ref string) string { return "/api/users/" + url.PathEscape(ref) }
