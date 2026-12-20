package panel

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// own находит абонента s, как синхронизация: по сохранённому идентификатору, если под ним он сам, иначе по имени и
// второму имени. Нет его: ответ «не найден». Устройства, ссылка и трафик меняются только у него, другого пользователя
// под сохранённым идентификатором они не задевают.
func (c *Client) own(ctx context.Context, s State) (contract, string, error) {
	ct, err := c.current(ctx)
	if err != nil {
		return ct, "", err
	}
	u, found, err := c.find(ctx, ct, s)
	if err != nil {
		return ct, "", err
	}
	if !found {
		return ct, "", &Error{Status: http.StatusNotFound, Msg: "абонент не найден"}
	}
	return ct, ct.refOf(u), nil
}

// Devices возвращает устройства абонента s, привязанные в панели.
func (c *Client) Devices(ctx context.Context, s State) ([]Device, error) {
	_, ref, err := c.own(ctx, s)
	if err != nil {
		return nil, err
	}
	var out struct {
		Devices []struct {
			HWID      string    `json:"hwid"`
			Platform  string    `json:"platform"`
			Model     string    `json:"deviceModel"`
			UserAgent string    `json:"userAgent"`
			CreatedAt time.Time `json:"createdAt"`
			UpdatedAt time.Time `json:"updatedAt"`
		} `json:"devices"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/hwid/devices/"+url.PathEscape(ref), nil, &out); err != nil {
		return nil, err
	}
	list := make([]Device, 0, len(out.Devices))
	for _, d := range out.Devices {
		list = append(list, Device{HWID: d.HWID, Platform: d.Platform, Model: d.Model, UserAgent: d.UserAgent,
			CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt})
	}
	return list, nil
}

// DeleteDevice отвязывает одно устройство абонента s.
func (c *Client) DeleteDevice(ctx context.Context, s State, hwid string) error {
	if hwid == "" {
		return errors.New("panel: не указано устройство")
	}
	ct, ref, err := c.own(ctx, s)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, "/api/hwid/devices/delete", ct.deviceBody(ref, hwid), nil)
}

// ResetDevices отвязывает все устройства абонента s одним запросом. Повтор безопасен.
func (c *Client) ResetDevices(ctx context.Context, s State) error {
	ct, ref, err := c.own(ctx, s)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, "/api/hwid/devices/delete-all", ct.deviceBody(ref, ""), nil)
}

// RevokeLink перевыпускает ссылку подписки абонента s. Старая ссылка перестаёт работать.
// Возвращает абонента с новой ссылкой в SubscriptionURL.
func (c *Client) RevokeLink(ctx context.Context, s State) (Result, error) {
	ct, ref, err := c.own(ctx, s)
	if err != nil {
		return Result{}, err
	}
	var u wireUser
	if err := c.do(ctx, http.MethodPost, userPath(ref)+"/actions/revoke", map[string]any{}, &u); err != nil {
		return Result{}, err
	}
	return ct.result(u, false), nil
}

// ResetTraffic обнуляет счётчик израсходованного трафика абонента s. Повтор безопасен.
func (c *Client) ResetTraffic(ctx context.Context, s State) error {
	_, ref, err := c.own(ctx, s)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, userPath(ref)+"/actions/reset-traffic", map[string]any{}, nil)
}
