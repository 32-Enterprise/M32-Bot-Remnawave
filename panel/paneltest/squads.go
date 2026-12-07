package paneltest

import (
	"net/http"
	"slices"
)

// Squad это внутренний сквад фейковой панели.
type Squad struct {
	UUID string
	Name string
}

// AddSquad заводит сквад и отдаёт его uuid. Пустой uuid: панель придумает свой.
func (p *Panel) AddSquad(uuid, name string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if uuid == "" {
		uuid = newUUID()
	}
	p.squads = append(p.squads, Squad{UUID: uuid, Name: name})
	return uuid
}

// listSquads отвечает как GET /api/internal-squads настоящей панели: участники это абоненты со сквадом.
// Сквадов нет: пустой список, а не 404.
func (p *Panel) listSquads(w http.ResponseWriter) {
	list := make([]map[string]any, 0, len(p.squads))
	for _, s := range p.squads {
		members := 0
		for _, u := range p.users {
			if slices.Contains(u.Squads, s.UUID) {
				members++
			}
		}
		list = append(list, map[string]any{"uuid": s.UUID, "name": s.Name,
			"info": map[string]any{"membersCount": members, "inboundsCount": 1}})
	}
	reply(w, map[string]any{"total": len(list), "internalSquads": list})
}
