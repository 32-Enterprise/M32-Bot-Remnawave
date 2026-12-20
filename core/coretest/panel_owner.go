package coretest

import "github.com/32-Enterprise/worker/core"

// find ищет абонента u, как настоящая панель с клиентом: по сохранённому идентификатору, если под ним он сам, иначе
// по имени и по второму имени. Пусто: такого нет.
func (p *Panel) find(u core.PanelUser) string {
	if got, ok := p.users[u.Ref]; ok && owns(got, u) {
		return u.Ref
	}
	for _, name := range []string{u.Username, u.AltUsername} {
		if name == "" {
			continue
		}
		if ref := p.byName(name); ref != "" {
			return ref
		}
	}
	return ""
}

// owns говорит, что пользователь панели got это абонент u: совпадает имя, второе имя или Telegram ID.
func owns(got, u core.PanelUser) bool {
	if got.Username != "" && (got.Username == u.Username || got.Username == u.AltUsername) {
		return true
	}
	return u.TgID != 0 && got.TgID == u.TgID
}
