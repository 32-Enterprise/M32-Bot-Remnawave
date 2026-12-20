package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// panelUser это пользователь панели с подпиской по ссылке https://sub.example/abc123: в 3.x его зовут по номеру 101,
// в 2.x по UUID.
func panelUser(v3 bool) core.PanelEntry {
	ref := botUUID(1)
	if v3 {
		ref = "101"
	}
	return core.PanelEntry{Ref: ref, Username: "bot_1", TgID: 5001, Status: "ACTIVE", ExpireAt: t0.AddDate(0, 0, 40),
		CreatedAt: t0, SubURL: "https://sub.example/abc123", ShortUUID: "abc123", TrafficBytes: 50 * gb, Devices: 3}
}

// Подписка бота находит пользователя панели и в 2.x, и в 3.x: по UUID или номеру, а без них по короткому UUID
// или ссылке подписки.
func TestImportBotPanelV3(t *testing.T) {
	cases := []struct {
		name   string
		v3     bool
		sub    core.MigSub
		reason string // пусто: подписка перенесена
	}{
		{name: "3.x по номеру", v3: true, sub: core.MigSub{PanelID: 101}},
		{name: "3.x, в бэкапе UUID времён 2.x и короткий UUID", v3: true, sub: core.MigSub{PanelUUID: botUUID(1), ShortUUID: "abc123"}},
		{name: "3.x по ссылке", v3: true, sub: core.MigSub{SubURL: " https://sub.example/abc123/ "}},
		{name: "3.x, номер не тот, короткий UUID тот", v3: true, sub: core.MigSub{PanelID: 7, ShortUUID: "abc123"}},
		{name: "3.x, номера нет в панели", v3: true, sub: core.MigSub{PanelID: 7}, reason: "подписки нет в панели"},
		{name: "3.x, короткий UUID другой", v3: true, sub: core.MigSub{ShortUUID: "zzz999"}, reason: "подписки нет в панели"},
		{name: "2.x по UUID", sub: core.MigSub{PanelUUID: botUUID(1)}},
		{name: "2.x по короткому UUID", sub: core.MigSub{ShortUUID: "abc123"}},
		{name: "2.x, номер ни с кем не совпадает", sub: core.MigSub{PanelID: 101}, reason: "подписки нет в панели"},
		{name: "без UUID, номера, короткого UUID и ссылки", v3: true, sub: core.MigSub{}, reason: "подписка без связи с панелью"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			pu := panelUser(tc.v3)
			e.panel.AddListed(pu)
			ms := tc.sub
			ms.Ref, ms.UserRef, ms.ExpireAt, ms.Status = 1, 1, t0.AddDate(0, 0, 40), "active"
			rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 5001}}, Subs: []core.MigSub{ms}})
			got, err := e.c.Sub(context.Background(), e.tgUser(t, 5001).ID)
			if tc.reason != "" {
				if rep.Subs != 0 || rep.Reasons[tc.reason] != 1 || !errors.Is(err, core.ErrNotFound) {
					t.Fatalf("ждали пропуск %q: отчёт %+v, подписка %+v %v", tc.reason, rep, got, err)
				}
				return
			}
			if err != nil || rep.Subs != 1 || got.PanelUUID != pu.Ref || got.SubURL != pu.SubURL || !got.Imported ||
				!got.ExpiresAt.Equal(pu.ExpireAt) || got.Own.Devices != 3 {
				t.Fatalf("подписка %+v %v, отчёт %+v", got, err, rep)
			}
		})
	}
}

// Пробный прогон на панели 3.x считает подписку по номеру найденной и ничего не пишет.
func TestImportBotPanelV3DryRun(t *testing.T) {
	e := newEnv(t)
	e.panel.AddListed(panelUser(true))
	b := core.MigBundle{Source: core.MigBedolaga, Users: []core.MigUser{{Ref: 1, TgID: 5001}},
		Subs: []core.MigSub{{Ref: 1, UserRef: 1, PanelID: 101, ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}}}
	rep, err := e.c.ImportBot(context.Background(), core.AsActor(owner), b, false)
	if err != nil || rep.Subs != 1 || len(rep.Reasons) != 0 {
		t.Fatalf("отчёт %+v %v", rep, err)
	}
	if _, err := e.c.UserByTg(context.Background(), 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("пробный прогон записал абонента: %v", err)
	}
}
