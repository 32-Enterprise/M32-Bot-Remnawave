package panel

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
)

// CoreAdapter подключает клиента панели к ядру: переводит типы ядра в типы панели и обратно.
type CoreAdapter struct {
	Client *Client
}

var _ core.Panel = CoreAdapter{}

func toCore(r Result) core.PanelResult {
	return core.PanelResult{Ref: r.PanelID, SubURL: r.SubscriptionURL, ExpireAt: r.ExpireAt, Enabled: r.Enabled, Devices: r.DeviceLimit, Squads: r.Squads,
		FirstConnectedAt: r.FirstConnectedAt, ConnectKnown: r.ConnectKnown}
}

// coreErr переводит «не найдено» панели в ошибку ядра, остальное отдаёт как есть. Другой пользователь под номером
// абонента для ядра ErrPanelOther.
func coreErr(err error) error {
	if errors.Is(err, ErrOtherUser) {
		return core.ErrPanelOther
	}
	if IsNotFound(err) {
		return core.ErrNotFound
	}
	return err
}

// toState переводит абонента ядра в состояние абонента панели.
func toState(u core.PanelUser) State {
	return State{
		PanelID: u.Ref, Username: u.Username, AltUsername: u.AltUsername, TelegramID: u.TgID, ExpireAt: u.ExpireAt,
		TrafficLimitBytes: u.TrafficBytes, Strategy: Strategy(u.Reset), DeviceLimit: u.Devices,
		KeepDeviceLimit: u.KeepDevices, Squads: u.Squads, Enabled: u.Enabled, Description: u.Description, StaleDescription: u.StaleDescription,
	}
}

func (a CoreAdapter) Sync(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	res, err := a.Client.Sync(ctx, toState(u))
	return toCore(res), coreErr(err)
}

func (a CoreAdapter) Get(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	res, err := a.Client.Get(ctx, toState(u))
	return toCore(res), coreErr(err)
}

func (a CoreAdapter) Devices(ctx context.Context, u core.PanelUser) ([]core.PanelDevice, error) {
	list, err := a.Client.Devices(ctx, toState(u))
	out := make([]core.PanelDevice, 0, len(list))
	for _, d := range list {
		out = append(out, core.PanelDevice{HWID: d.HWID, Platform: d.Platform, Model: d.Model, UserAgent: d.UserAgent,
			CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt})
	}
	return out, coreErr(err)
}

func (a CoreAdapter) DeleteDevice(ctx context.Context, u core.PanelUser, hwid string) error {
	return coreErr(a.Client.DeleteDevice(ctx, toState(u), hwid))
}

func (a CoreAdapter) ResetDevices(ctx context.Context, u core.PanelUser) error {
	return coreErr(a.Client.ResetDevices(ctx, toState(u)))
}

func (a CoreAdapter) RevokeLink(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	res, err := a.Client.RevokeLink(ctx, toState(u))
	return toCore(res), coreErr(err)
}

func (a CoreAdapter) ResetTraffic(ctx context.Context, u core.PanelUser) error {
	return coreErr(a.Client.ResetTraffic(ctx, toState(u)))
}

// EachUser читает пользователей панели наибольшими страницами и отдаёт их ядру для импорта.
func (a CoreAdapter) EachUser(ctx context.Context, fn func(core.PanelPage) error) error {
	return a.Client.EachUsersPage(ctx, MaxPageSize, func(p UsersPage) error {
		out := core.PanelPage{Users: make([]core.PanelEntry, 0, len(p.Users))}
		for _, u := range p.Users {
			out.Users = append(out.Users, core.PanelEntry{Ref: u.PanelID, Username: u.Username, TgID: u.TelegramID,
				Status: u.Status, ExpireAt: u.ExpireAt, CreatedAt: u.CreatedAt, SubURL: u.SubURL, ShortUUID: u.ShortUUID,
				TrafficBytes: u.TrafficLimitBytes, Devices: u.DeviceLimit, Reset: string(u.TrafficReset), Squads: u.Squads})
		}
		for _, s := range p.Skipped {
			out.Skipped = append(out.Skipped, core.PanelSkip{Ref: s.PanelID, Username: s.Username, Reason: s.Reason})
		}
		return fn(out)
	})
}

// Squads отдаёт сквады панели ядру: админка по ним предлагает выбор в тарифе.
func (a CoreAdapter) Squads(ctx context.Context) ([]core.PanelSquad, error) {
	list, err := a.Client.Squads(ctx)
	out := make([]core.PanelSquad, 0, len(list))
	for _, s := range list {
		out = append(out, core.PanelSquad{UUID: s.UUID, Name: s.Name, Members: s.Members})
	}
	return out, coreErr(err)
}
