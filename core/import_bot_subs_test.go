package core_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Подписка: одна из всех подписок абонента, пользователь панели читается из панели, лимиты как при импорте из панели.
func TestImportBotSubs(t *testing.T) {
	sub := func(ref int64, uuid string, days int, status string) core.MigSub {
		return core.MigSub{Ref: ref, UserRef: 1, PanelUUID: uuid, ExpireAt: t0.AddDate(0, 0, days), Status: status}
	}
	cases := []struct {
		name   string
		setup  func(t *testing.T, e *env)
		subs   []core.MigSub
		uuid   string // какая подписка перенесена; пусто, если ни одна
		reason string
		off    bool // подписка перенесена выключенной
	}{
		{name: "текущая важнее срока", setup: func(t *testing.T, e *env) { e.inPanel(1, 10, "ACTIVE"); e.inPanel(2, 40, "ACTIVE") },
			subs: []core.MigSub{func() core.MigSub { s := sub(1, botUUID(1), 10, "active"); s.Current = true; return s }(), sub(2, botUUID(2), 40, "active")},
			uuid: botUUID(1)},
		{name: "самая поздняя из действующих", setup: func(t *testing.T, e *env) {
			for n := 1; n <= 4; n++ {
				e.inPanel(n, 10*n, "ACTIVE")
			}
		},
			subs: []core.MigSub{sub(1, botUUID(1), 10, "active"), sub(2, botUUID(2), 40, "active"), sub(3, botUUID(3), 100, "deleted"),
				sub(4, botUUID(4), -5, "expired")},
			uuid: botUUID(2)},
		{name: "UUID в другом регистре", setup: func(t *testing.T, e *env) { e.inPanel(1, 10, "ACTIVE") },
			subs: []core.MigSub{sub(1, strings.ToUpper(botUUID(1)), 10, "active")}, uuid: botUUID(1)},
		{name: "без связи с панелью", subs: []core.MigSub{sub(1, "", 40, "active")}, reason: "подписка без связи с панелью"},
		{name: "нет в панели", subs: []core.MigSub{sub(1, botUUID(5), 40, "active")}, reason: "подписки нет в панели"},
		{name: "все кончились", setup: func(t *testing.T, e *env) { e.inPanel(1, -5, "EXPIRED") },
			subs: []core.MigSub{sub(1, botUUID(1), -5, "expired")}, reason: "подписка в боте кончилась"},
		{name: "отключён в панели", setup: func(t *testing.T, e *env) { e.inPanel(1, 40, "DISABLED") },
			subs: []core.MigSub{sub(1, botUUID(1), 40, "active")}, uuid: botUUID(1), off: true},
		{name: "у нас дольше", setup: func(t *testing.T, e *env) { e.bought(t); e.inPanel(1, 10, "ACTIVE") },
			subs: []core.MigSub{sub(1, botUUID(1), 10, "active")}, reason: "у нас подписка дольше"},
		{name: "у нас идёт, но короче", setup: func(t *testing.T, e *env) { e.bought(t); e.inPanel(1, 60, "ACTIVE") },
			subs: []core.MigSub{sub(1, botUUID(1), 60, "active")}, reason: "у нас идёт своя подписка"},
		{name: "у нас кончилась", setup: func(t *testing.T, e *env) {
			e.bought(t)
			e.clock.Add(40 * day)
			if _, err := e.c.ExpireDue(context.Background()); err != nil {
				t.Fatal(err)
			}
			e.inPanel(1, 60, "ACTIVE")
		},
			subs: []core.MigSub{sub(1, botUUID(1), 100, "active")}, uuid: botUUID(1)},
		{name: "у нас кончился платный пробный", setup: func(t *testing.T, e *env) {
			for k, v := range map[string]string{"trial.enabled": "true", "trial.mode": "paid", "trial.price": "1000", "trial.paid_days": "3"} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, 1000)
			if _, err := e.c.BuyTrial(context.Background(), e.user.ID, tr.ID, 30, 1000, "trial-import-0001"); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(4 * day)
			if n, err := e.c.ExpireDue(context.Background()); err != nil || n != 1 {
				t.Fatalf("пробный не закончился: %d %v", n, err)
			}
			e.inPanel(1, 60, "ACTIVE")
		},
			subs: []core.MigSub{sub(1, botUUID(1), 60, "active")}, uuid: botUUID(1)},
		{name: "UUID уже у другого абонента", setup: func(t *testing.T, e *env) {
			e.inPanel(1, 40, "ACTIVE")
			e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 9, TgID: 5009}}, Subs: []core.MigSub{
				{Ref: 9, UserRef: 9, PanelUUID: botUUID(1), ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}}})
		},
			subs: []core.MigSub{sub(1, botUUID(1), 40, "active")}, reason: "пользователь панели уже у другого абонента"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			before, _ := e.c.Sub(ctx, e.user.ID)
			rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 1001}}, Subs: tc.subs})
			if tc.reason != "" && rep.Reasons[tc.reason] != 1 {
				t.Fatalf("нет причины %q: %+v", tc.reason, rep.Reasons)
			}
			got, err := e.c.Sub(ctx, e.user.ID)
			if tc.uuid == "" {
				if rep.Subs != 0 || (before.ID != 0 && !reflect.DeepEqual(got, before)) || before.ID == 0 && !errors.Is(err, core.ErrNotFound) {
					t.Fatalf("подписка тронута: было %+v, стало %+v %v", before, got, err)
				}
				return
			}
			p, _ := e.panel.User(e.panelName(tc.uuid))
			want := core.PanelLimits{Username: p.Username, TrafficBytes: 50 * gb, Devices: 3, Reset: "MONTH", Squads: []string{"sq-1"}}
			if err != nil || rep.Subs != 1 || got.PanelUUID != tc.uuid || !got.Imported || !reflect.DeepEqual(got.Own, want) ||
				!got.ExpiresAt.Equal(p.ExpireAt) || got.SubURL != "https://sub.example/"+tc.uuid || got.TariffID != 0 {
				t.Fatalf("подписка: %+v %v, отчёт %+v", got, err, rep)
			}
			if (got.Status == core.SubActive) == tc.off {
				t.Fatalf("статус %s, ждали выключенную: %v", got.Status, tc.off)
			}
			if before.ID != 0 && got.ID != before.ID {
				t.Fatalf("кончившаяся подписка не заменена, а заведена новая: %d, была %d", got.ID, before.ID)
			}
			if before.ID != 0 && !got.CreatedAt.Equal(before.CreatedAt) {
				t.Fatalf("у заменённой подписки сменилась дата создания: %v, была %v", got.CreatedAt, before.CreatedAt)
			}
			if !e.tgUser(t, 1001).TrialUsed {
				t.Fatal("пробный не отмечен взятым")
			}
		})
	}
}

// panelName находит имя пользователя панели по UUID: фейк панели хранит пользователей по имени.
func (e *env) panelName(uuid string) string {
	for n := 1; n <= 9; n++ {
		if botUUID(n) == uuid {
			return fmt.Sprintf("bot_%d", n)
		}
	}
	return ""
}

// Рефералы связываются после переноса всех абонентов: пригласивший может идти в бэкапе позже. Связь ставится
// только тем, кого переезд завёл или дополнил, бонусы за прошлое не начисляются.
func TestImportBotReferrals(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.cfg.Set("ref.welcome_bonus", "3000"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 500) // ivan с деньгами: связь ему не ставится
	if _, err := e.c.Register(ctx, 3001, "petr", "ru"); err != nil {
		t.Fatal(err)
	}
	rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{
		{Ref: 1, TgID: 5001},
		{Ref: 2, TgID: 5002, ReferrerRef: 1},
		{Ref: 3, TgID: 5003, ReferrerRef: 4}, // пригласивший позже в бэкапе
		{Ref: 4, TgID: 5004},
		{Ref: 5, TgID: 1001, ReferrerRef: 1},  // у нас с деньгами
		{Ref: 6, TgID: 5006, ReferrerRef: 99}, // неизвестный
		{Ref: 7, TgID: 5007, ReferrerRef: 7},  // сам себя
		{Ref: 8, TgID: 5008, ReferrerRef: 9},  // удалённый
		{Ref: 9, TgID: 5009, Deleted: true},
		{Ref: 10, TgID: 5010, ReferrerRef: 11}, // друг друга
		{Ref: 11, TgID: 5011, ReferrerRef: 10},
		{Ref: 12, TgID: 3001, ReferrerRef: 1}, // у нас пустой
	}})
	id := func(tg int64) int64 { return e.tgUser(t, tg).ID }
	want := map[int64]int64{5001: 0, 5002: id(5001), 5003: id(5004), 5004: 0, 1001: 0, 5006: 0, 5007: 0, 5008: 0,
		5010: id(5011), 5011: 0, 3001: id(5001)}
	for tg, ref := range want {
		if got := e.tgUser(t, tg).ReferrerID; got != ref {
			t.Errorf("абонент %d: пригласивший %d, ждали %d", tg, got, ref)
		}
	}
	if rep.Referrals != 4 {
		t.Fatalf("связей %d: %+v", rep.Referrals, rep)
	}
	if l := e.st.AllLedger(); len(l) != 1 { // только пополнение ivan
		t.Fatalf("за прошлое начислены бонусы: %+v", l)
	}
}

// Промокоды: переносятся с остатком активаций, денежный и на дни без предела выключенными, использовавший
// абонент второй раз тот же код не активирует.
func TestImportBotPromos(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.promo(t, core.Promo{Code: "MINE01", Kind: core.PromoDays, Value: 3, MaxUses: 1})
	exp := t0.AddDate(0, 0, 30)
	rep := e.importBot(t, core.MigBundle{
		Users: []core.MigUser{{Ref: 1, TgID: 5001}, {Ref: 2, TgID: 5002}},
		Promos: []core.MigPromo{
			{Ref: 1, Code: "cash500", Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Uses: 4, Active: true},
			{Ref: 2, Code: "FREEMONEY", Kind: core.PromoMoney, Value: 1000, Active: true},
			{Ref: 3, Code: "WEEK07", Kind: core.PromoDays, Value: 7, MaxUses: 5, NewOnly: true, ExpiresAt: exp, Active: true},
			{Ref: 4, Code: "DISC10", Unsupported: "скидка"},
			{Ref: 5, Code: "USED-UP", Kind: core.PromoMoney, Value: 100, MaxUses: 2, Uses: 2, Active: true},
			{Ref: 6, Code: "OLD-CODE", Kind: core.PromoDays, Value: 3, MaxUses: 5, ExpiresAt: t0.AddDate(0, 0, -1), Active: true},
			{Ref: 7, Code: "mine01", Kind: core.PromoDays, Value: 3, MaxUses: 1, Active: true},
			{Ref: 8, Code: "AB", Kind: core.PromoMoney, Value: 100, MaxUses: 1, Active: true},
			{Ref: 9, Code: "CASH500", Kind: core.PromoMoney, Value: 100, MaxUses: 1, Active: true},
			{Ref: 10, Code: "DAYSFREE", Kind: core.PromoDays, Value: 3, Active: true},
			{Ref: 11, Code: "BIGMONEY", Kind: core.PromoMoney, Value: 2_000_000, MaxUses: 1, Active: true},
		},
		PromoUses: []core.MigPromoUse{{Code: "CASH500", UserRef: 1}, {Code: "cash500", UserRef: 2}, {Code: "cash500", UserRef: 2},
			{Code: "cash500", UserRef: 99}},
	})
	want := map[string]int{"промокод не поддерживается: скидка": 1, "промокод: активации кончились": 1, "промокод: срок вышел": 1,
		"промокод: такой код у нас уже есть": 1, "промокод: код не подходит": 1, "промокод повторяется в бэкапе": 1,
		"промокод: сумма или дни вне предела": 1}
	if !reflect.DeepEqual(rep.Reasons, want) || rep.Promos != 4 || rep.PromosOff != 2 || rep.PromoUses != 2 {
		t.Fatalf("отчёт: %+v", rep)
	}
	page, err := e.c.Promos(ctx, core.AsActor(owner), 0)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]core.Promo{}
	for _, p := range page.Items {
		got[p.Code] = p
	}
	if p := got["CASH500"]; p.MaxUses != 8 || p.Uses != 2 || !p.Active || p.Value != 5000 || p.Kind != core.PromoMoney {
		t.Fatalf("CASH500: %+v", p)
	}
	if p := got["WEEK07"]; p.MaxUses != 5 || !p.Active || !p.NewOnly || !p.ExpiresAt.Equal(exp) || p.Value != 7 {
		t.Fatalf("WEEK07: %+v", p)
	}
	if got["FREEMONEY"].Active || got["DAYSFREE"].Active || got["FREEMONEY"].ID == 0 || got["DAYSFREE"].ID == 0 {
		t.Fatalf("без предела перенесены включёнными: %+v %+v", got["FREEMONEY"], got["DAYSFREE"])
	}
	if _, ok := got["DISC10"]; ok || len(got) != 5 {
		t.Fatalf("промокоды: %v", slices.Collect(maps.Keys(got)))
	}
	if _, err := e.c.ApplyPromo(ctx, e.tgUser(t, 5001).ID, "cash500"); !errors.Is(err, core.ErrPromoUsed) {
		t.Fatalf("использовавший активировал код второй раз: %v", err)
	}
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "cash500"); err != nil || e.balance(t) != 5000 {
		t.Fatalf("другой абонент не активировал: %v", err)
	}
}
