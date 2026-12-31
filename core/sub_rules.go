package core

import "time"

// Правила подписки: срок, статус, докупленные устройства и трафик, мягкий доступ, ждущая смена тарифа и цена своей
// покупки меняются только здесь. Это чистые функции без хранилища: сценарий зовёт правило, сохраняет подписку
// и ставит синхронизацию. Другие файлы ядра эти поля не присваивают, хранилище заполняет их только при чтении строки
// (arch_sub_test.go).

// newTrialSub это пробная подписка на days дней с этого момента.
func newTrialSub(userID int64, days int, now time.Time) Subscription {
	return Subscription{UserID: userID, PeriodDays: days, Trial: true, Status: SubActive,
		ExpiresAt: now.Add(time.Duration(days) * day), CreatedAt: now, UpdatedAt: now}
}

// importedSub это подписка, перенесённая из панели: срок как в панели, активна, пока панель её не отключила
// и срок не вышел.
func importedSub(userID int64, expires time.Time, panelOn bool, now time.Time) Subscription {
	status := SubExpired
	if panelOn && expires.After(now) {
		status = SubActive
	}
	return Subscription{UserID: userID, ExpiresAt: expires, Status: status, CreatedAt: now, UpdatedAt: now, Imported: true}
}

// InGrace говорит, что подписка сейчас в мягком доступе.
func (s Subscription) InGrace(now time.Time) bool {
	return s.Status == SubActive && !s.GraceUntil.IsZero() && now.Before(s.GraceUntil)
}

// consentPlan это тариф и срок, на которые у подписки берётся согласие на автоплатёж: у платного пробного это тариф
// после него.
func (s Subscription) consentPlan() (tariffID int64, days int) {
	if s.Trial {
		return s.AfterTariffID, s.AfterDays
	}
	return s.TariffID, s.PeriodDays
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

// running говорит, что срок подписки ещё идёт (мягкий доступ не в счёт).
func (s Subscription) running(now time.Time) bool {
	return s.Status == SubActive && s.ExpiresAt.After(now)
}

// periodOver говорит, что оплаченный период закончился: срок вышел и мягкого доступа нет. Решает срок,
// а не статус: между концом срока и прогоном истечения статус ещё «активна», но продление уже начинает новый
// период. Мягкий доступ период продолжает, пока не кончится сам.
func (s Subscription) periodOver(now time.Time) bool {
	return !s.running(now) && !s.InGrace(now)
}

// ownTariff говорит, что tariffID это тариф самой подписки, не пробной: скрытый тариф продлевает только тот,
// у кого он уже есть.
func (s Subscription) ownTariff(tariffID int64) bool {
	return !s.Trial && s.TariffID == tariffID
}

// switchWaits говорит, что покупка тарифа tariffID встанет ждущей сменой: идёт платная подписка другого тарифа,
// она доживает свой срок, новый тариф включится со следующего периода.
func (s Subscription) switchWaits(tariffID int64, now time.Time) bool {
	return s.running(now) && !s.Trial && s.TariffID != tariffID
}

// addonsOpen говорит, что к подписке можно докупать трафик и устройства: идёт платная подписка нашего тарифа.
func (s Subscription) addonsOpen(now time.Time) bool {
	return !s.Trial && !s.Imported && s.running(now)
}

// renewBase это дата, от которой считается продление на days дней: от старой даты окончания, пока подписка идёт.
// В мягком доступе тоже от старой даты, но только если продление её переживёт: короткое продление, которое
// кончилось бы раньше нынешнего момента, считается от сегодня, иначе оплаченные дни пропали бы.
// Мягкий доступ снимается, а дата его конца запоминается: второго мягкого доступа на это окончание не будет,
// а продление, которое кончится раньше, вернёт только остаток прежнего (graceUntil).
func renewBase(s *Subscription, now time.Time, days int) time.Time {
	base := now
	switch {
	case s.Status != SubActive:
	case s.ExpiresAt.After(now):
		base = s.ExpiresAt
	case s.InGrace(now) && s.ExpiresAt.Add(daysOf(days)).After(now):
		base = s.ExpiresAt
	}
	s.endGrace()
	return base
}

// extend продлевает подписку на days дней от renewBase и включает её. true значит, что продление сняло мягкий
// доступ: счётчик трафика в панели тогда обнуляется (syncRenewed).
func (s *Subscription) extend(days int, now time.Time) bool {
	fromGrace := s.InGrace(now)
	base := renewBase(s, now, days)
	s.ExpiresAt = base.Add(daysOf(days))
	s.Status, s.UpdatedAt = SubActive, now
	return fromGrace
}

// addPaidDays это купленный срок тарифа: по его сроку и цене возврат платежа срезает дни (cutForRefund).
func (s *Subscription) addPaidDays(tariffID int64, days int, price int64, now time.Time) bool {
	s.PaidDays, s.PaidPrice = days, price
	return s.addTariffDays(tariffID, days, price, now)
}

// addGiftDays это подаренный срок тарифа: как покупка, но докупленные устройства подарком не продлеваются, а возврат
// платежа срезает дни по цене своей покупки, не подарка. Свой срок уже кончился: своих оплаченных дней больше нет.
// Срок и цена продления у оплаченной подписки этого тарифа остаются её: подарок другой длины не меняет сумму
// автопродления и согласие на автоплатёж.
func (s *Subscription) addGiftDays(tariffID int64, days int, price int64, now time.Time) bool {
	s.endPaidDevices(now)
	if !s.running(now) {
		s.PaidDays, s.PaidPrice = 0, 0
	}
	own, period, ownPrice := s.ownTariff(tariffID) && s.Price > 0, s.PeriodDays, s.Price
	fromGrace := s.addTariffDays(tariffID, days, price, now)
	if own {
		s.PeriodDays, s.Price = period, ownPrice
	}
	return fromGrace
}

// addTariffDays продлевает подписку сроком тарифа: тариф, срок и цена подписки становятся этим сроком, пробный
// и перенос из панели снимаются.
func (s *Subscription) addTariffDays(tariffID int64, days int, price int64, now time.Time) bool {
	s.keepExtras(tariffID, now)
	s.TariffID, s.PeriodDays, s.Price, s.Trial, s.Imported = tariffID, days, price, false, false
	s.AfterTariffID, s.AfterDays = 0, 0
	return s.extend(days, now)
}

// addFreeDays это бесплатные дни к текущей подписке (дни от админа, промокод): тариф прежний, докупленные
// устройства заканчиваются с оплаченным сроком, а у закончившегося периода сгорают сразу.
func (s *Subscription) addFreeDays(days int, now time.Time) bool {
	s.keepExtras(s.TariffID, now)
	s.endPaidDevices(now)
	return s.extend(days, now)
}

// keepExtras решает, что из докупленного переходит в продление на тариф tariffID. Закончившийся период
// (periodOver) продлевается новым периодом, и докупленное сгорает. Пока период продолжается, докупленное
// живёт на своём тарифе: из мягкого доступа на другой тариф оно не переезжает.
func (s *Subscription) keepExtras(tariffID int64, now time.Time) {
	if s.periodOver(now) || (s.InGrace(now) && s.TariffID != tariffID) {
		s.dropExtras()
	}
}

// endPaidDevices ограничивает докупленные устройства оплаченным сроком перед бесплатным продлением: подаренные
// дни идут с лимитами тарифа. Срок, уже ограниченный раньше, остаётся прежним.
func (s *Subscription) endPaidDevices(now time.Time) {
	if s.ExtraDevices == 0 || !s.ExtraDevicesUntil.IsZero() || s.periodOver(now) {
		return
	}
	s.ExtraDevicesUntil = s.ExpiresAt
}

// deviceEnd это до какого момента живёт докупленное устройство: до конца подписки или раньше, если дальше идут
// подаренные дни, за которые устройства не оплачены.
func (s Subscription) deviceEnd() time.Time {
	if !s.ExtraDevicesUntil.IsZero() && s.ExtraDevicesUntil.Before(s.ExpiresAt) {
		return s.ExtraDevicesUntil
	}
	return s.ExpiresAt
}

// deviceDays это за сколько дней платится устройство, докупленное сейчас: до конца его срока, неполный день целым.
func (s Subscription) deviceDays(now time.Time) int {
	return int((s.deviceEnd().Sub(now) + day - 1) / day)
}

// renewDevices это сколько докупленных устройств продлевается и оплачивается вместе со сроком тарифа tariffID:
// только у своего тарифа, только пока период продолжается (у нового периода докупленного нет) и только те,
// что не кончаются раньше подаренных дней.
func (s Subscription) renewDevices(tariffID int64, now time.Time) int {
	if s.Trial || s.TariffID != tariffID || !s.ExtraDevicesUntil.IsZero() || s.periodOver(now) {
		return 0
	}
	return s.ExtraDevices
}

// addTraffic добавляет пакет трафика до конца текущего периода. Пакет прошлого периода, ещё не сгоревший после
// продления, продлевается вместе с новым: два срока у одного числа не хранятся.
func (s *Subscription) addTraffic(bytes int64, now time.Time) {
	s.ExtraTrafficBytes += bytes
	s.ExtraTrafficUntil, s.UpdatedAt = s.ExpiresAt, now
}

// addDevice добавляет докупленное устройство: оно живёт до deviceEnd и переходит в следующий период.
func (s *Subscription) addDevice(now time.Time) {
	s.ExtraDevices++
	s.UpdatedAt = now
}

// dropExtras убирает всё докупленное.
func (s *Subscription) dropExtras() {
	s.ExtraTrafficBytes, s.ExtraTrafficUntil, s.ExtraDevices, s.ExtraDevicesUntil = 0, time.Time{}, 0, time.Time{}
}

// endExtraDevices убирает докупленные устройства, оплаченный срок которых кончился.
func (s *Subscription) endExtraDevices(now time.Time) {
	s.ExtraDevices, s.ExtraDevicesUntil, s.UpdatedAt = 0, time.Time{}, now
}

// endExtraTraffic обнуляет докупленный трафик прошлого периода.
func (s *Subscription) endExtraTraffic(now time.Time) {
	s.ExtraTrafficBytes, s.ExtraTrafficUntil, s.UpdatedAt = 0, time.Time{}, now
}

// queuePlan ставит ждущую смену: тариф tariffID на days дней включится, когда кончится текущий период.
// price это списанное за смену (у подарка цена подарка), buyID это списание, gift говорит, что смена подарена.
func (s *Subscription) queuePlan(tariffID int64, days int, price, buyID int64, gift bool, now time.Time) {
	s.NextTariffID, s.NextDays, s.NextPrice, s.NextBuyID, s.NextGift, s.UpdatedAt = tariffID, days, price, buyID, gift, now
}

// clearPlan стирает ждущую смену.
func (s *Subscription) clearPlan(now time.Time) {
	s.NextTariffID, s.NextDays, s.NextPrice, s.NextBuyID, s.NextGift, s.UpdatedAt = 0, 0, 0, 0, false, now
}

// switchPlan включает ждущую смену: новый тариф продлевает срок от старой даты окончания, у него свои лимиты,
// поэтому докупленное сгорает. Идущий срок теперь весь из смены: у подаренной своих оплаченных дней нет.
func (s *Subscription) switchPlan(now time.Time) {
	s.TariffID, s.PeriodDays, s.Price, s.Imported = s.NextTariffID, s.NextDays, s.NextPrice, false
	s.PaidDays, s.PaidPrice = s.NextDays, s.NextPrice
	if s.NextGift {
		s.PaidDays, s.PaidPrice = 0, 0
	}
	s.ExpiresAt = s.ExpiresAt.Add(daysOf(s.NextDays))
	s.clearPlan(now)
	s.dropExtras()
	s.Status = SubActive
}

// expire заканчивает подписку: докупленное живёт, пока идёт подписка.
func (s *Subscription) expire(now time.Time) {
	s.dropExtras()
	s.Status, s.UpdatedAt = SubExpired, now
}

// graceUntil это до какого момента подписке положен мягкий доступ на days дней после окончания. Положен только
// платной (пробный период и подписка без оплаты не считаются, перенесённая из панели считается), один раз
// на окончание и только если его конец ещё впереди: опоздавший прогон бесплатных дней не даёт. Если мягкий доступ
// кончился не раньше этого окончания (его сняло короткое продление), нового нет, а остаток прежнего идёт до его
// конца: продление не отнимает доступ, который у абонента уже был.
func (s Subscription) graceUntil(days int, now time.Time) (time.Time, bool) {
	if s.Trial || (s.Price <= 0 && !s.Imported) || days < 1 {
		return time.Time{}, false
	}
	until := s.ExpiresAt.Add(time.Duration(days) * day)
	if !s.GraceEndedAt.IsZero() && !s.GraceEndedAt.Before(s.ExpiresAt) && s.GraceEndedAt.Before(until) {
		until = s.GraceEndedAt // на это окончание мягкий доступ уже был: только его остаток
	}
	if !until.After(now) {
		return time.Time{}, false
	}
	return until, true
}

// startGrace включает мягкий доступ до until. ExpiresAt остаётся прежней датой окончания.
func (s *Subscription) startGrace(until, now time.Time) {
	s.GraceUntil, s.UpdatedAt = until, now
}

// endGrace снимает мягкий доступ и запоминает, когда он кончился. false: мягкого доступа не было.
func (s *Subscription) endGrace() bool {
	if s.GraceUntil.IsZero() {
		return false
	}
	s.GraceEndedAt, s.GraceUntil = s.GraceUntil, time.Time{}
	return true
}

// cutForRefund срезает срок за возврат платежа, который баланс не покрыл: столько дней, сколько стоит остаток
// rest по цене своей покупки (PaidPrice за PaidDays, подарок её не меняет), но не раньше этого момента. Дата
// окончания вперёд не сдвигается никогда: срезается только идущий срок. Новый мягкий доступ на этот срок
// не открывается, а идущий кончается сейчас: срок уже вышел, бесплатный доступ после невозвращённых денег
// не продолжается, и следующее продление начнёт новый период от дня покупки. false: подписка не изменилась
// (срок не идёт, пробная подписка или своих оплаченных дней нет).
func (s *Subscription) cutForRefund(rest int64, now time.Time) bool {
	if s.InGrace(now) {
		s.GraceUntil, s.UpdatedAt = now, now
		return true
	}
	if !s.running(now) || s.Trial || s.PaidPrice <= 0 || s.PaidDays <= 0 {
		return false
	}
	cut := (rest*int64(s.PaidDays) + s.PaidPrice - 1) / s.PaidPrice
	s.ExpiresAt = s.ExpiresAt.Add(-daysOf(int(cut)))
	if s.ExpiresAt.Before(now) {
		s.ExpiresAt = now
	}
	s.GraceEndedAt, s.UpdatedAt = s.ExpiresAt, now
	return true
}

// cutFreeDays снимает days подаренных дней (дни за друга, который вернул платёж) с идущего срока, но не раньше этого
// момента. Срок, срезанный до этого момента, мягкого доступа не открывает: дни были бесплатными. false: срок
// не идёт, дни уже прошли.
func (s *Subscription) cutFreeDays(days int, now time.Time) bool {
	if days <= 0 || !s.running(now) {
		return false
	}
	s.ExpiresAt = s.ExpiresAt.Add(-time.Duration(days) * day)
	if !s.ExpiresAt.After(now) {
		s.ExpiresAt, s.GraceEndedAt = now, now
	}
	s.UpdatedAt = now
	return true
}
