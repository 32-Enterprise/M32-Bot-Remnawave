package core

import (
	"slices"
	"time"
)

// Настройки, из которых панель берёт лимиты пробного (panelUser) и мягкого доступа (graceUser).
var (
	trialPanelKeys = []string{"trial.traffic_gb", "trial.devices", "trial.squads"}
	gracePanelKeys = []string{"grace.traffic_gb", "grace.squads"}
)

// syncSettingSubs ставит синхронизацию панели подпискам, лимиты которых меняет правка настроек: идущим пробным
// при правке трафика, устройств или сквадов пробного, подпискам в мягком доступе при правке его трафика или сквадов.
// Так же правка лимитов тарифа ставит синхронизацию его подпискам (syncTariffSubs). Синхронизация берёт настройки
// в момент выполнения, поэтому одной задачи на подписку хватает на всю правку.
func syncSettingSubs(tx Tx, items []settingPayload, now time.Time) error {
	touched := func(keys []string) bool {
		return slices.ContainsFunc(items, func(p settingPayload) bool { return slices.Contains(keys, p.Key) })
	}
	var subs []Subscription
	if touched(trialPanelKeys) {
		trials, err := tx.ActiveTrialSubs()
		if err != nil {
			return err
		}
		subs = append(subs, trials...)
	}
	if touched(gracePanelKeys) {
		ended, err := tx.ActiveSubsUntil(now)
		if err != nil {
			return err
		}
		for _, s := range ended {
			if s.InGrace(now) {
				subs = append(subs, s)
			}
		}
	}
	for _, s := range subs {
		if !s.Live(now) {
			continue // срок пробного вышел, его закроет ExpireDue
		}
		if err := enqueueBulkSync(tx, s.ID, now); err != nil {
			return err
		}
	}
	return nil
}
