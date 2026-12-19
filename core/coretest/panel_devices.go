package coretest

import (
	"context"
	"slices"

	"github.com/32-Enterprise/worker/core"
)

// AddDevice привязывает устройство пользователю панели с номером ref.
func (p *Panel) AddDevice(ref, hwid string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.devices[ref] = append(p.devices[ref], core.PanelDevice{HWID: hwid})
}

// AddFullDevice привязывает устройство с платформой и моделью.
func (p *Panel) AddFullDevice(ref string, d core.PanelDevice) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.devices[ref] = append(p.devices[ref], d)
}

// HWIDs отдаёт устройства, привязанные к пользователю панели с номером ref, как их видит админ в панели.
func (p *Panel) HWIDs(ref string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []string
	for _, d := range p.devices[ref] {
		out = append(out, d.HWID)
	}
	return out
}

// Devices отдаёт устройства абонента u: того, кого нашла бы синхронизация. Нет его: core.ErrNotFound.
func (p *Panel) Devices(_ context.Context, u core.PanelUser) ([]core.PanelDevice, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ref, err := p.own(u)
	if err != nil {
		return nil, err
	}
	return slices.Clone(p.devices[ref]), nil
}

func (p *Panel) DeleteDevice(_ context.Context, u core.PanelUser, hwid string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	ref, err := p.own(u)
	if err != nil {
		return err
	}
	p.devices[ref] = slices.DeleteFunc(p.devices[ref], func(d core.PanelDevice) bool { return d.HWID == hwid })
	return nil
}

func (p *Panel) ResetDevices(_ context.Context, u core.PanelUser) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	ref, err := p.own(u)
	if err != nil {
		return err
	}
	delete(p.devices, ref)
	return nil
}

func (p *Panel) RevokeLink(_ context.Context, u core.PanelUser) (core.PanelResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ref, err := p.own(u)
	if err != nil {
		return core.PanelResult{}, err
	}
	p.links[ref]++
	return p.result(ref), nil
}

// own это номер абонента u, которого нашла бы синхронизация. Панель лежит или его нет: ошибка.
func (p *Panel) own(u core.PanelUser) (string, error) {
	if err := p.enter(); err != nil {
		return "", err
	}
	if ref := p.find(u); ref != "" {
		return ref, nil
	}
	return "", core.ErrNotFound
}
