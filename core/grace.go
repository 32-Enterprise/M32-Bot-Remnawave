package core

import (
	"strconv"
	"time"
)

// checkGraceSquads не даёт включить мягкий доступ без сквада и стереть сквад у включённого:
// абонент остался бы без серверов.
func (c *Core) checkGraceSquads(p settingPayload) error {
	switch p.Key {
	case "grace.enabled":
		on, _ := strconv.ParseBool(p.Value)
		if !p.Reset && on && len(splitList(c.cfg.String("grace.squads"))) == 0 {
			return ErrGraceNoSquad
		}
	case "grace.squads":
		if c.cfg.Bool("grace.enabled") && (p.Reset || len(splitList(p.Value)) == 0) {
			return ErrGraceNoSquad
		}
	}
	return nil
}

// InGrace говорит, что подписка сейчас в мягком доступе.
func (s Subscription) InGrace(now time.Time) bool {
	return s.Status == SubActive && !s.GraceUntil.IsZero() && now.Before(s.GraceUntil)
}

// EndsAt это когда панель отключит абонента: конец мягкого доступа, а без него срок подписки.
func (s Subscription) EndsAt() time.Time {
	if !s.GraceUntil.IsZero() {
		return s.GraceUntil
	}
	return s.ExpiresAt
}

// Live говорит, что у абонента сейчас есть доступ: платный или мягкий.
func (s Subscription) Live(now time.Time) bool {
	return s.Status == SubActive && s.EndsAt().After(now)
}

// renewBase это дата, от которой считается продление на days дней: от старой даты окончания, пока подписка идёт.
// В мягком доступе тоже от старой даты, но только если продление её переживёт: короткое продление, которое
// кончилось бы раньше нынешнего момента, считается от сегодня, иначе оплаченные дни пропали бы.
// Мягкий доступ снимается, а дата его конца запоминается: на это окончание второго мягкого доступа не будет.
func renewBase(s *Subscription, now time.Time, days int) time.Time {
	base := now
	switch {
	case s.Status != SubActive:
	case s.ExpiresAt.After(now):
		base = s.ExpiresAt
	case s.InGrace(now) && s.ExpiresAt.Add(time.Duration(days)*day).After(now):
		base = s.ExpiresAt
	}
	if !s.GraceUntil.IsZero() {
		s.GraceEndedAt, s.GraceUntil = s.GraceUntil, time.Time{}
	}
	return base
}

// graceSquads это сквады мягкого доступа из настроек.
func (c *Core) graceSquads() []string { return splitList(c.cfg.String("grace.squads")) }

// enterGrace переводит подписку без ждущей смены в мягкий доступ, если он положен: включён, подписка платная
// (пробный период и подписка без оплаты не считаются, перенесённая из панели считается), на это окончание его ещё не было и конец мягкого доступа в будущем.
// Возвращает true, если подписка осталась активной.
func (c *Core) enterGrace(tx Tx, s Subscription, now time.Time) (bool, error) {
	days := c.cfg.Int("grace.days")
	// Мягкий доступ только платным и перенесённым из панели: подписка с нулевой ценой без оплаты (промокод) его не получает.
	if !c.cfg.Bool("grace.enabled") || s.Trial || (s.Price <= 0 && !s.Imported) || days < 1 || len(c.graceSquads()) == 0 {
		return false, nil
	}
	if !s.GraceEndedAt.IsZero() && !s.GraceEndedAt.Before(s.ExpiresAt) {
		return false, nil // на это окончание мягкий доступ уже был
	}
	until := s.ExpiresAt.Add(time.Duration(days) * day)
	if !until.After(now) {
		return false, nil // прогон опоздал: бесплатных дней не даём
	}
	s.GraceUntil, s.UpdatedAt = until, now
	if _, err := tx.SaveSub(s); err != nil {
		return false, err
	}
	if err := enqueueSyncReset(tx, s.ID, until, false, now); err != nil {
		return false, err
	}
	vars := map[string]string{"until": until.Format("02.01.2006"), "text": c.cfg.String("grace.text")}
	return true, enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.grace_started", Vars: vars}, now)
}

// graceUser приводит состояние абонента к мягкому доступу: сквады и трафик из настроек, число устройств как
// у подписки, срок до конца мягкого доступа. Нет сквадов (настройку стёрли после включения): абонент отключён,
// а не остаётся на серверах платного тарифа.
func (c *Core) graceUser(p PanelUser, s Subscription, t Tariff) PanelUser {
	_, p.Devices = Limits(s, t)
	p.TrafficBytes = max(c.cfg.Int("grace.traffic_gb"), 1) * gib
	p.Reset = "NO_RESET"
	p.Squads = c.graceSquads()
	if len(p.Squads) == 0 {
		p.Enabled = false
	}
	return p
}

// remindGrace напоминает один раз за сутки до конца мягкого доступа. Мягкий доступ короче двух суток
// не напоминает: сообщение о его начале и есть напоминание.
func (c *Core) remindGrace(tx Tx, now time.Time) (int, error) {
	subs, err := tx.ActiveSubsUntil(now)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, s := range subs {
		left := s.GraceUntil.Sub(now)
		if s.GraceUntil.IsZero() || left <= 0 || left > day || s.GraceUntil.Sub(s.ExpiresAt) <= day {
			continue
		}
		fresh, err := tx.AddNotice(s.UserID, "grace_remind", strconv.FormatInt(s.ID, 10)+":"+strconv.FormatInt(s.GraceUntil.Unix(), 10), now)
		if err != nil {
			return n, err
		}
		if !fresh {
			continue
		}
		task := NotifyTask{UserID: s.UserID, Key: "notify.grace_remind", Vars: map[string]string{"until": s.GraceUntil.Format("02.01.2006")}}
		if err := enqueueNotify(tx, task, now); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// syncRenewed ставит синхронизацию после продления. Если подписку продлили из мягкого доступа, счётчик
// трафика обнуляется: лимит тарифа не должен начинаться с израсходованного мягким доступом.
func syncRenewed(tx Tx, sub Subscription, fromGrace bool, now time.Time) error {
	if fromGrace {
		return enqueueSyncReset(tx, sub.ID, sub.GraceEndedAt, true, now)
	}
	return enqueueSync(tx, sub.ID, now)
}
