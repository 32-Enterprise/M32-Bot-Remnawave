package core

import (
	"reflect"
	"testing"
	"time"
)

// Правила подписки проверяются без хранилища: подписка до, правило, подписка после. Ожидание задаётся правкой
// копии входа, поэтому любое лишнее изменённое поле роняет случай.

var ruleNow = time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)

func at(days int) time.Time { return ruleNow.Add(time.Duration(days) * day) }

// Подписки на границах: идёт, истекла, срок вышел до прогона истечения, мягкий доступ, пробная, перенесённая
// из панели, с ждущей сменой и с докупленным.
func running() Subscription {
	return Subscription{ID: 1, UserID: 7, TariffID: 1, PeriodDays: 30, Price: 30000, PaidDays: 30, PaidPrice: 30000,
		Status: SubActive, ExpiresAt: at(5)}
}

func withExtras(s Subscription) Subscription {
	s.ExtraDevices, s.ExtraTrafficBytes, s.ExtraTrafficUntil = 2, 10*gib, s.ExpiresAt
	return s
}

func expiredSub() Subscription {
	s := running()
	s.Status, s.ExpiresAt = SubExpired, at(-3)
	return s
}

func overdue() Subscription {
	s := withExtras(running())
	s.ExpiresAt = ruleNow.Add(-time.Hour)
	return s
}

func inGrace() Subscription {
	s := withExtras(running())
	s.ExpiresAt, s.GraceUntil = at(-1), at(2)
	return s
}

// graceOver это мягкий доступ, конец которого прошёл, а прогон истечения ещё нет.
func graceOver() Subscription {
	s := inGrace()
	s.ExpiresAt, s.GraceUntil = at(-4), ruleNow.Add(-time.Hour)
	return s
}

func trialSub() Subscription {
	return Subscription{ID: 1, UserID: 7, PeriodDays: 3, Trial: true, Status: SubActive, ExpiresAt: at(2), AfterTariffID: 1, AfterDays: 30}
}

func importedRunning() Subscription {
	return Subscription{ID: 1, UserID: 7, Status: SubActive, ExpiresAt: at(10), Imported: true, Own: PanelLimits{Username: "old"}}
}

func queued() Subscription {
	s := running()
	s.NextTariffID, s.NextDays, s.NextPrice, s.NextBuyID = 2, 30, 50000, 9
	return s
}

func TestSubGrantRules(t *testing.T) {
	paid := func(tariff int64, days int) func(*Subscription) bool {
		return func(s *Subscription) bool { return s.addPaidDays(tariff, days, int64(days)*1000, ruleNow) }
	}
	gift := func(tariff int64, days int) func(*Subscription) bool {
		return func(s *Subscription) bool { return s.addGiftDays(tariff, days, int64(days)*1000, ruleNow) }
	}
	free := func(days int) func(*Subscription) bool {
		return func(s *Subscription) bool { return s.addFreeDays(days, ruleNow) }
	}
	bought := func(tariff int64, days int, exp time.Time) func(*Subscription) {
		return func(s *Subscription) {
			s.TariffID, s.PeriodDays, s.Price, s.Trial, s.Imported, s.AfterTariffID, s.AfterDays = tariff, days, int64(days)*1000, false, false, 0, 0
			s.ExpiresAt, s.Status, s.UpdatedAt = exp, SubActive, ruleNow
		}
	}
	// paidFor это купленный срок: по его сроку и цене возврат платежа срезает дни. У подарка их нет.
	paidFor := func(tariff int64, days int, exp time.Time) func(*Subscription) {
		return func(s *Subscription) {
			bought(tariff, days, exp)(s)
			s.PaidDays, s.PaidPrice = days, int64(days)*1000
		}
	}
	noPaid := func(s *Subscription) { s.PaidDays, s.PaidPrice = 0, 0 }
	extended := func(exp time.Time) func(*Subscription) {
		return func(s *Subscription) { s.ExpiresAt, s.Status, s.UpdatedAt = exp, SubActive, ruleNow }
	}
	and := func(fs ...func(*Subscription)) func(*Subscription) {
		return func(s *Subscription) {
			for _, f := range fs {
				f(s)
			}
		}
	}
	graceDone := func(s *Subscription) { s.GraceEndedAt, s.GraceUntil = s.GraceUntil, time.Time{} }
	noExtras := func(s *Subscription) { s.dropExtras() }
	devicesUntil := func(t time.Time) func(*Subscription) { return func(s *Subscription) { s.ExtraDevicesUntil = t } }
	shortGrace := inGrace()
	shortGrace.ExpiresAt, shortGrace.GraceUntil = at(-3), at(1)
	capped := withExtras(running())
	capped.ExtraDevicesUntil = at(2)

	cases := []struct {
		name      string
		in        Subscription
		do        func(*Subscription) bool
		want      func(*Subscription)
		fromGrace bool
	}{
		{"оплаченные: новая подписка", Subscription{UserID: 7, CreatedAt: ruleNow}, paid(1, 30), paidFor(1, 30, at(30)), false},
		{"оплаченные: идёт, тот же тариф, докупленное остаётся", withExtras(running()), paid(1, 30), paidFor(1, 30, at(35)), false},
		{"оплаченные: истекла, от сегодня", expiredSub(), paid(1, 30), paidFor(1, 30, at(30)), false},
		{"оплаченные: срок вышел до прогона истечения, новый период без докупленного", overdue(), paid(1, 30), and(paidFor(1, 30, at(30)), noExtras), false},
		{"оплаченные: срок вышел до прогона, другой тариф без докупленного", overdue(), paid(2, 30), and(paidFor(2, 30, at(30)), noExtras), false},
		{"оплаченные: мягкий доступ, тот же тариф", inGrace(), paid(1, 30), and(paidFor(1, 30, at(29)), graceDone), true},
		{"оплаченные: мягкий доступ, другой тариф, докупленное сгорает", inGrace(), paid(2, 30), and(paidFor(2, 30, at(29)), graceDone, noExtras), true},
		{"оплаченные: мягкий доступ, короткий срок от сегодня", inGrace(), paid(1, 1), and(paidFor(1, 1, at(1)), graceDone), true},
		{"оплаченные: пробная продлевается от её конца", trialSub(), paid(1, 30), paidFor(1, 30, at(32)), false},
		{"оплаченные: перенесённая из панели становится нашей", importedRunning(), paid(1, 30), paidFor(1, 30, at(40)), false},

		{"подарок: тот же тариф, устройства до оплаченного срока", withExtras(running()), gift(1, 30), and(bought(1, 30, at(35)), devicesUntil(at(5))), false},
		{"подарок: срок устройств уже ограничен", capped, gift(1, 30), bought(1, 30, at(35)), false},
		{"подарок: мягкий доступ, тот же тариф", inGrace(), gift(1, 30), and(bought(1, 30, at(29)), graceDone, devicesUntil(at(-1)), noPaid), true},
		{"подарок: мягкий доступ, другой тариф", inGrace(), gift(2, 30), and(bought(2, 30, at(29)), graceDone, noExtras, noPaid), true},
		{"подарок: пробная", trialSub(), gift(1, 30), bought(1, 30, at(32)), false},
		{"подарок: истекла", expiredSub(), gift(1, 30), and(bought(1, 30, at(30)), noPaid), false},
		{"подарок: срок вышел до прогона истечения, новый период без докупленного", overdue(), gift(1, 30), and(bought(1, 30, at(30)), noExtras, noPaid), false},

		{"бесплатные: идёт, устройства до оплаченного срока", withExtras(running()), free(7), and(extended(at(12)), devicesUntil(at(5))), false},
		{"бесплатные: второй раз срок устройств не двигают", func() Subscription {
			s := withExtras(running())
			s.ExpiresAt, s.ExtraDevicesUntil = at(12), at(5)
			return s
		}(), free(7), extended(at(19)), false},
		{"бесплатные: истекла, от сегодня", expiredSub(), free(7), extended(at(7)), false},
		{"бесплатные: срок вышел до прогона истечения, новый период без докупленного", overdue(), free(7), and(extended(at(7)), noExtras), false},
		{"бесплатные: мягкий доступ кончился до прогона", graceOver(), free(7), and(extended(at(7)), graceDone, noExtras), false},
		{"бесплатные: пробная остаётся пробной", trialSub(), free(7), extended(at(9)), false},
		{"бесплатные: перенесённая остаётся перенесённой", importedRunning(), free(7), extended(at(17)), false},
		{"бесплатные: ждущая смена остаётся", queued(), free(7), extended(at(12)), false},
		{"бесплатные: мягкий доступ", inGrace(), free(7), and(extended(at(6)), graceDone, devicesUntil(at(-1))), true},
		{"бесплатные: мягкий доступ, срок не переживёт", shortGrace, free(2), and(extended(at(2)), graceDone, devicesUntil(at(-3))), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, want := tc.in, tc.in
			fromGrace := tc.do(&got)
			tc.want(&want)
			if fromGrace != tc.fromGrace {
				t.Errorf("из мягкого доступа %v, ждали %v", fromGrace, tc.fromGrace)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("\nстало %+v\nждали %+v", got, want)
			}
		})
	}
}

func TestSubPlanRules(t *testing.T) {
	trial := trialSub()
	other := running()
	cases := []struct {
		name   string
		in     Subscription
		tariff int64
		now    time.Time
		want   bool
	}{
		{"идёт, другой тариф", other, 2, ruleNow, true},
		{"идёт, тот же тариф", other, 1, ruleNow, false},
		{"пробная", trial, 2, ruleNow, false},
		{"срок вышел", other, 2, at(6), false},
		{"мягкий доступ", inGrace(), 2, ruleNow, false},
		{"истекла", expiredSub(), 2, ruleNow, false},
	}
	for _, tc := range cases {
		if got := tc.in.switchWaits(tc.tariff, tc.now); got != tc.want {
			t.Errorf("%s: смена ждёт %v, ждали %v", tc.name, got, tc.want)
		}
	}

	s := withExtras(running())
	s.queuePlan(2, 90, 0, 0, true, ruleNow)
	if s.NextTariffID != 2 || s.NextDays != 90 || !s.NextGift || s.ExpiresAt != at(5) || s.ExtraDevices != 2 {
		t.Fatalf("ждущая смена: %+v", s)
	}
	gifted := s
	s.queuePlan(2, 90, 50000, 9, false, ruleNow)
	s.switchPlan(at(5))
	want := Subscription{ID: 1, UserID: 7, TariffID: 2, PeriodDays: 90, Price: 50000, PaidDays: 90, PaidPrice: 50000,
		Status: SubActive, ExpiresAt: at(95), UpdatedAt: at(5)}
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("смена включилась:\nстало %+v\nждали %+v", s, want)
	}
	gifted.queuePlan(2, 90, 50000, 0, true, ruleNow)
	gifted.switchPlan(at(5))
	want.PaidDays, want.PaidPrice = 0, 0
	if !reflect.DeepEqual(gifted, want) {
		t.Fatalf("подаренная смена включилась:\nстало %+v\nждали %+v", gifted, want)
	}
	q := queued()
	q.clearPlan(ruleNow)
	if q.NextTariffID != 0 || q.NextDays != 0 || q.NextPrice != 0 || q.NextBuyID != 0 || q.NextGift || q.ExpiresAt != at(5) {
		t.Fatalf("отмена смены: %+v", q)
	}
}

func TestSubAddonRules(t *testing.T) {
	cases := []struct {
		name string
		in   Subscription
		want bool
	}{
		{"идёт", running(), true},
		{"пробная", trialSub(), false},
		{"перенесённая", importedRunning(), false},
		{"мягкий доступ", inGrace(), false},
		{"истекла", expiredSub(), false},
		{"срок вышел до прогона", overdue(), false},
	}
	for _, tc := range cases {
		if got := tc.in.addonsOpen(ruleNow); got != tc.want {
			t.Errorf("%s: докупка %v, ждали %v", tc.name, got, tc.want)
		}
	}

	s := running()
	s.addTraffic(5*gib, ruleNow)
	s.addTraffic(5*gib, ruleNow)
	s.addDevice(ruleNow)
	if s.ExtraTrafficBytes != 10*gib || s.ExtraTrafficUntil != at(5) || s.ExtraDevices != 1 || s.deviceEnd() != at(5) {
		t.Fatalf("докупка: %+v", s)
	}
	if d := s.deviceDays(ruleNow.Add(-time.Hour)); d != 6 { // 5 дней и час: неполный день целым
		t.Fatalf("дни устройства %d", d)
	}
	if n := s.renewDevices(1, ruleNow); n != 1 {
		t.Fatalf("продление своего тарифа оплачивает %d устройств", n)
	}
	if n := s.renewDevices(2, ruleNow); n != 0 {
		t.Fatalf("другой тариф оплачивает %d устройств", n)
	}
	s.ExtraDevicesUntil = at(2)
	if s.deviceEnd() != at(2) || s.deviceDays(ruleNow) != 2 || s.renewDevices(1, ruleNow) != 0 {
		t.Fatalf("устройства до подаренных дней: конец %v, продление %d", s.deviceEnd(), s.renewDevices(1, ruleNow))
	}
	s.ExtraDevicesUntil = at(9) // после конца подписки: живут до её конца
	if s.deviceEnd() != at(5) {
		t.Fatalf("конец устройств %v", s.deviceEnd())
	}
	if n := trialSub().renewDevices(0, ruleNow); n != 0 {
		t.Fatalf("пробная оплачивает %d устройств", n)
	}

	s.endExtraDevices(at(1))
	if s.ExtraDevices != 0 || !s.ExtraDevicesUntil.IsZero() || s.ExtraTrafficBytes != 10*gib {
		t.Fatalf("конец устройств: %+v", s)
	}
	s.endExtraTraffic(at(1))
	if s.ExtraTrafficBytes != 0 || !s.ExtraTrafficUntil.IsZero() {
		t.Fatalf("конец трафика: %+v", s)
	}
}

func TestSubExpireAndGraceRules(t *testing.T) {
	s := inGrace()
	s.ExtraDevicesUntil = at(1)
	s.expire(at(3))
	if s.Status != SubExpired || s.ExtraDevices != 0 || s.ExtraTrafficBytes != 0 || !s.ExtraDevicesUntil.IsZero() ||
		!s.ExtraTrafficUntil.IsZero() || s.ExpiresAt != at(-1) || s.UpdatedAt != at(3) {
		t.Fatalf("истечение: %+v", s)
	}
	if !s.endGrace() || s.GraceEndedAt != at(2) || !s.GraceUntil.IsZero() || s.endGrace() {
		t.Fatalf("конец мягкого доступа: %+v", s)
	}

	ended := running()
	ended.ExpiresAt = at(-1)
	imported := importedRunning()
	imported.ExpiresAt = at(-1)
	free := ended
	free.Price = 0
	twice := ended
	twice.GraceEndedAt = at(-1)
	before := ended
	before.GraceEndedAt = at(-40)
	trial := trialSub()
	trial.ExpiresAt = at(-1)
	cases := []struct {
		name string
		in   Subscription
		days int
		now  time.Time
		want time.Time // нулевое: не положен
	}{
		{"платная", ended, 3, ruleNow, at(2)},
		{"перенесённая без цены", imported, 3, ruleNow, at(2)},
		{"без оплаты", free, 3, ruleNow, time.Time{}},
		{"пробная", trial, 3, ruleNow, time.Time{}},
		{"ноль дней", ended, 0, ruleNow, time.Time{}},
		{"уже был на это окончание", twice, 3, ruleNow, time.Time{}},
		{"был на прошлое окончание", before, 3, ruleNow, at(2)},
		{"прогон опоздал", ended, 1, ruleNow, time.Time{}},
	}
	for _, tc := range cases {
		until, ok := tc.in.graceUntil(tc.days, tc.now)
		if ok != !tc.want.IsZero() || until != tc.want {
			t.Errorf("%s: мягкий доступ до %v (%v), ждали %v", tc.name, until, ok, tc.want)
		}
	}
	g := ended
	g.startGrace(at(2), ruleNow)
	if !g.InGrace(ruleNow) || g.EndsAt() != at(2) || !g.Live(ruleNow) || g.Live(at(2)) || g.ExpiresAt != at(-1) {
		t.Fatalf("мягкий доступ: %+v", g)
	}
}

func TestSubNewRules(t *testing.T) {
	tr := newTrialSub(7, 3, ruleNow)
	want := Subscription{UserID: 7, PeriodDays: 3, Trial: true, Status: SubActive, ExpiresAt: at(3), CreatedAt: ruleNow, UpdatedAt: ruleNow}
	if !reflect.DeepEqual(tr, want) {
		t.Fatalf("пробная: %+v", tr)
	}
	for _, tc := range []struct {
		name    string
		expires time.Time
		on      bool
		want    SubStatus
	}{
		{"идёт", at(5), true, SubActive},
		{"отключена в панели", at(5), false, SubExpired},
		{"срок вышел", at(-1), true, SubExpired},
		{"кончается сейчас", ruleNow, true, SubExpired},
	} {
		s := importedSub(7, tc.expires, tc.on, ruleNow)
		if s.Status != tc.want || !s.Imported || s.ExpiresAt != tc.expires {
			t.Errorf("перенос %s: %+v", tc.name, s)
		}
	}
}
