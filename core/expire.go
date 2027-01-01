package core

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ExpireDue отключает подписки, срок которых вышел, ставит задачу отключить абонента в панели
// и говорит абоненту, что подписка закончилась. Каждая подписка идёт своей транзакцией: ошибка одной
// пишется в журнал и тревогой админам, а остальные истекают как обычно.
// Возвращает, сколько подписок отключено. Повторный запуск ничего не делает.
func (c *Core) ExpireDue(ctx context.Context) (int, error) {
	var subs []Subscription
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		subs, err = tx.ActiveSubsUntil(c.clock.Now())
		return err
	}); err != nil {
		return 0, err
	}
	n := 0
	for _, s := range subs {
		expired := false
		err := c.tx(ctx, func(tx Tx) error {
			now := c.clock.Now()
			fresh, err := tx.Sub(s.ID)
			if err != nil {
				return err
			}
			if fresh.Status != SubActive || fresh.ExpiresAt.After(now) {
				return nil // продлили, пока шёл прогон
			}
			expired, err = c.expireOne(tx, fresh, now)
			return err
		})
		if err != nil {
			c.expireFailed(ctx, s, err)
			continue
		}
		if expired {
			n++
		}
	}
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if err := c.dropExtraDevices(tx, now); err != nil {
			return err
		}
		return c.dropExtraTraffic(tx, now)
	})
	return n, err
}

// expireOne доводит одну подписку с вышедшим сроком: включает оплаченную смену тарифа, тариф после платного
// пробного, продлевает её с баланса (renewAtEnd), включает мягкий доступ или отключает её. true значит, что подписка отключена.
func (c *Core) expireOne(tx Tx, s Subscription, now time.Time) (bool, error) {
	afterGrace := false
	if !s.GraceUntil.IsZero() {
		if now.Before(s.GraceUntil) {
			return false, nil // мягкий доступ ещё идёт
		}
		afterGrace = s.endGrace()
	}
	if s.NextTariffID != 0 {
		switched, err := c.startPlan(tx, s, now)
		if err != nil || switched {
			return false, err
		}
		if s, err = tx.Sub(s.ID); err != nil { // смена отменена: истекает уже без неё
			return false, err
		}
	}
	// Платный пробный кончился: автоплатёж уже сработал бы раньше, дальше тариф после него с баланса.
	if started, err := c.startAfterTrial(tx, s, now); err != nil || started {
		return false, err
	}
	if renewed, err := c.renewAtEnd(tx, s, now); err != nil || renewed {
		return false, err
	}
	if !afterGrace {
		if inGrace, err := c.enterGrace(tx, s, now); err != nil || inGrace {
			return false, err
		}
	}
	s.expire(now)
	if _, err := tx.SaveSub(s); err != nil {
		return false, err
	}
	if err := enqueueSync(tx, s.ID, now); err != nil {
		return false, err
	}
	// Статус «истекла» ставится один раз за срок, поэтому и сообщение уходит один раз. Конец пробного своим текстом.
	key, vars := "notify.expired", map[string]string{"trial": "0"}
	if s.Trial {
		key, vars["trial"] = "notify.trial_expired", "1"
	}
	if afterGrace {
		vars["after_grace"] = "1"
	}
	return true, enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: key, Vars: vars}, now)
}

// expireFailed пишет в журнал, что подписка не истекла, и шлёт тревогу в тему «Ошибки»: один раз на подписку
// и её срок, прогон каждую минуту не заваливает админов. Подписка повторится следующим прогоном.
func (c *Core) expireFailed(ctx context.Context, s Subscription, cause error) {
	c.log.Error("подписка не истекла", "sub", s.ID, "user", s.UserID, "err", c.shortErr(cause))
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		first, err := tx.AddNotice(s.UserID, "expire_failed", fmt.Sprintf("%d:%d", s.ID, s.ExpiresAt.Unix()), now)
		if err != nil || !first {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.expire_failed",
			Vars: map[string]string{"user_id": itoa(s.UserID), "error": c.shortErr(cause)}}, now)
	})
	if err != nil {
		c.log.Error("тревога о неистёкшей подписке не записана", "sub", s.ID, "err", c.shortErr(err))
	}
}

// dropExtraDevices убирает докупленные устройства, оплаченный период которых кончился: дальше идут подаренные дни.
func (c *Core) dropExtraDevices(tx Tx, now time.Time) error {
	subs, err := tx.ExtraDevicesEnded(now)
	if err != nil {
		return err
	}
	for _, s := range subs {
		s.endExtraDevices(now)
		if _, err := tx.SaveSub(s); err != nil {
			return err
		}
		if err := enqueueSync(tx, s.ID, now); err != nil {
			return err
		}
	}
	return nil
}

// dropExtraTraffic обнуляет докупленный трафик, период которого кончился: подписку продлили, и новый
// период начался с лимитом тарифа.
func (c *Core) dropExtraTraffic(tx Tx, now time.Time) error {
	subs, err := tx.ExtraTrafficEnded(now)
	if err != nil {
		return err
	}
	for _, s := range subs {
		s.endExtraTraffic(now)
		if _, err := tx.SaveSub(s); err != nil {
			return err
		}
		if err := enqueueSync(tx, s.ID, now); err != nil {
			return err
		}
	}
	return nil
}

// RemindDue напоминает об окончании подписки. Пороги в днях берутся из настройки remind.days (например «3,1»),
// пробному ещё одно напоминание за remind.trial_hours часов до конца.
// Тем, кто в мягком доступе, обычные напоминания не шлются: им одно напоминание за сутки до его конца.
// Абонент получает напоминание с ближайшим порогом, не меньшим оставшихся дней, и только один раз на порог
// и дату окончания: после продления напоминания начнутся заново.
func (c *Core) RemindDue(ctx context.Context) (int, error) {
	marks := remindDays(c.cfg.String("remind.days"))
	hours := int(c.cfg.Int("remind.trial_hours"))
	window := time.Duration(max(hours, 0)) * time.Hour
	if len(marks) > 0 {
		window = max(window, time.Duration(marks[len(marks)-1])*day)
	}
	n := 0
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		g, err := c.remindGrace(tx, now)
		if err != nil {
			return err
		}
		n += g
		if window <= 0 {
			return nil
		}
		subs, err := tx.ActiveSubsUntil(now.Add(window))
		if err != nil {
			return err
		}
		for _, s := range subs {
			sent, err := remindSub(tx, s, marks, hours, now)
			if err != nil {
				return err
			}
			if sent {
				n++
			}
		}
		return nil
	})
	return n, err
}

// remindSub ставит подписке напоминание с ближайшим порогом. Пробному без тарифа после него в последние hours часов
// напоминание о конце пробного, дневные пороги ему в эти часы не шлются. Порог в часах не меньше срока пробного
// пропускается: напоминание пришло бы сразу после выдачи. true значит, что напоминание поставлено.
func remindSub(tx Tx, s Subscription, marks []int, hours int, now time.Time) (bool, error) {
	left := s.ExpiresAt.Sub(now)
	if left <= 0 || s.NextTariffID != 0 { // смена уже оплачена: продлевать нечего
		return false, nil
	}
	window, span := time.Duration(hours)*time.Hour, trialSpan(s)
	if s.Trial && s.AfterTariffID == 0 && window < span && left <= window {
		h := min(int(math.Ceil(left.Hours())), hours)
		task := NotifyTask{UserID: s.UserID, Key: "notify.trial_ending", Vars: map[string]string{"hours": strconv.Itoa(h)}}
		return notifyOnce(tx, "trial_ending", fmt.Sprintf("%d:%d", s.ID, s.ExpiresAt.Unix()), task, now)
	}
	mark, ok := dayMark(marks, int(math.Ceil(span.Hours()/24)), int(math.Ceil(left.Hours()/24)))
	if !ok {
		return false, nil
	}
	task := NotifyTask{UserID: s.UserID, Key: "notify.remind", Vars: map[string]string{"days": strconv.Itoa(mark), "until": s.ExpiresAt.Format("02.01.2006")}}
	return notifyOnce(tx, "remind", fmt.Sprintf("%d:%d:%d", s.ID, s.ExpiresAt.Unix(), mark), task, now)
}

// notifyOnce ставит уведомление, если отметки kind и ref у абонента ещё нет. true значит, что поставлено.
func notifyOnce(tx Tx, kind, ref string, task NotifyTask, now time.Time) (bool, error) {
	fresh, err := tx.AddNotice(task.UserID, kind, ref, now)
	if err != nil || !fresh {
		return false, err
	}
	return true, enqueueNotify(tx, task, now)
}

// remindDays разбирает «3,1» в отсортированный список [1 3]. Мусор и неположительные числа пропускаются.
func remindDays(raw string) []int {
	var out []int
	seen := map[int]bool{}
	for _, part := range strings.Split(raw, ",") {
		d, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil && d > 0 && !seen[d] {
			out = append(out, d)
			seen[d] = true
		}
	}
	sort.Ints(out)
	return out
}

// trialSpan это длина пробного от выдачи до конца вместе с днями, добавленными потом. У платной подписки 0:
// начало её последнего продления не хранится, а срок последней покупки (PeriodDays) с настоящей длиной
// не совпадает после докупки и подарков.
func trialSpan(s Subscription) time.Duration {
	if !s.Trial || s.CreatedAt.IsZero() {
		return 0
	}
	return s.ExpiresAt.Sub(s.CreatedAt)
}

// dayMark берёт наименьший порог, который не меньше оставшихся дней. Порог не меньше длины пробного spanDays
// пропускается: пробный на 1 день не слышит «закончится через 1 день» сразу после включения. Длина 0 (платная
// и перенесённая из панели подписка) пороги не режет. false: подходящего порога нет. marks отсортированы.
func dayMark(marks []int, spanDays, daysLeft int) (int, bool) {
	for _, m := range marks {
		if spanDays > 0 && m >= spanDays {
			break
		}
		if m >= daysLeft {
			return m, true
		}
	}
	return 0, false
}
