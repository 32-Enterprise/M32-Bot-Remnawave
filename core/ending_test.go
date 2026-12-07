package core_test

import (
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Подписка «скоро кончится» с того дня, когда бот начинает напоминать о продлении (наибольший порог remind.days),
// и в мягком доступе. Оплаченная смена тарифа, кончившаяся подписка и выключенные напоминания: не скоро.
func TestEndingSoon(t *testing.T) {
	cases := []struct {
		name   string
		remind string // remind.days, пусто: по умолчанию «3,1»
		sub    core.Subscription
		want   bool
	}{
		{name: "до конца месяц", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(30 * day)}},
		{name: "до конца три дня", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(3 * day)}, want: true},
		{name: "три дня и час", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(3*day + time.Hour)}},
		{name: "пробная, день", sub: core.Subscription{Status: core.SubActive, Trial: true, ExpiresAt: t0.Add(day)}, want: true},
		{name: "смена тарифа оплачена", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(day), NextTariffID: 7}},
		{name: "кончилась", sub: core.Subscription{Status: core.SubExpired, ExpiresAt: t0.Add(-day)}},
		{name: "срок вышел, статус ещё активна", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(-time.Hour)}},
		{name: "мягкий доступ", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(-day), GraceUntil: t0.Add(2 * day)}, want: true},
		{name: "свой порог", remind: "5", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(4 * day)}, want: true},
		{name: "напоминаний нет", remind: "0", sub: core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(day)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if tc.remind != "" {
				if err := e.cfg.Set("remind.days", tc.remind); err != nil {
					t.Fatal(err)
				}
			}
			if got := e.c.EndingSoon(tc.sub); got != tc.want {
				t.Errorf("скоро кончится %v, ждали %v", got, tc.want)
			}
		})
	}
}
