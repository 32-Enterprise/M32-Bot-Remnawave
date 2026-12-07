package coretest

import (
	"context"
	"slices"

	"github.com/32-Enterprise/worker/core"
)

// AddSquad кладёт в панель сквад: его отдаст Squads.
func (p *Panel) AddSquad(uuid, name string, members int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.squads = append(p.squads, core.PanelSquad{UUID: uuid, Name: name, Members: members})
}

// Squads отдаёт сквады из AddSquad. Упавшая панель (SetDown) не отвечает, панель с NoSquads отвечает «не найдено».
func (p *Panel) Squads(context.Context) ([]core.PanelSquad, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return nil, err
	}
	if p.NoSquads {
		return nil, core.ErrNotFound
	}
	return slices.Clone(p.squads), nil
}
