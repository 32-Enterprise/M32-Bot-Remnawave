package core

import (
	"context"
	"strings"
)

// botLinks это пользователи панели, на которых ссылаются подписки бота, по ключу связи.
type botLinks map[string]PanelEntry

// botPanel читает пользователей панели, на которых ссылаются выбранные подписки. Подписок со связью нет: панель
// не читается.
func (c *Core) botPanel(ctx context.Context, plan botPlan) (botLinks, error) {
	want := map[string]bool{}
	for _, s := range plan.subs {
		for _, k := range subKeys(s) {
			want[k] = true
		}
	}
	out := botLinks{}
	if len(want) == 0 {
		return out, nil
	}
	err := c.panel.EachUser(ctx, func(p PanelPage) error {
		for _, e := range p.Users {
			for _, k := range entryKeys(e) {
				if want[k] {
					out[k] = e
				}
			}
		}
		return nil
	})
	return out, c.panelErr("import.bot", err)
}

// find находит пользователя панели подписки по первому её ключу, который нашёлся в панели.
func (l botLinks) find(s MigSub) (PanelEntry, bool) {
	for _, k := range subKeys(s) {
		if e, ok := l[k]; ok {
			return e, true
		}
	}
	return PanelEntry{}, false
}

// subKeys это ключи, по которым подписка бота ищет пользователя панели, по порядку: UUID (панель 2.x), номер (3.x),
// короткий UUID и ссылка подписки. Короткий UUID панель 3.x сохраняет от 2.x, поэтому по нему и по ссылке
// находится подписка из бэкапа, где только UUID времён 2.x.
func subKeys(s MigSub) []string {
	var keys []string
	if id := strings.ToLower(strings.TrimSpace(s.PanelUUID)); id != "" {
		keys = append(keys, "ref:"+id)
	}
	if s.PanelID > 0 {
		keys = append(keys, "ref:"+itoa(s.PanelID))
	}
	if short := strings.TrimSpace(s.ShortUUID); short != "" {
		keys = append(keys, "short:"+short)
	}
	if link := subLink(s.SubURL); link != "" {
		keys = append(keys, "url:"+link)
	}
	return keys
}

// entryKeys это ключи пользователя панели: его идентификатор (UUID в 2.x, номер в 3.x), короткий UUID и ссылка.
func entryKeys(e PanelEntry) []string {
	keys := []string{"ref:" + strings.ToLower(e.Ref)}
	if e.ShortUUID != "" {
		keys = append(keys, "short:"+e.ShortUUID)
	}
	if link := subLink(e.SubURL); link != "" {
		keys = append(keys, "url:"+link)
	}
	return keys
}

// subLink приводит ссылку подписки к виду для сравнения: без пробелов по краям и косой черты в конце.
func subLink(s string) string { return strings.TrimRight(strings.TrimSpace(s), "/") }
