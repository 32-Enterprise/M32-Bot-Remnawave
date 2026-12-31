package core

import (
	"reflect"
	"testing"
	"time"
)

// Период кончается по сроку, а не по статусу: между концом срока и прогоном истечения статус ещё «активна»,
// но продление уже начинает новый период. Мягкий доступ период продолжает, пока не кончится сам.
func TestSubPeriodOverRule(t *testing.T) {
	cases := []struct {
		name string
		in   Subscription
		over bool
	}{
		{"идёт", running(), false},
		{"пробная идёт", trialSub(), false},
		{"перенесённая идёт", importedRunning(), false},
		{"срок вышел до прогона истечения", overdue(), true},
		{"мягкий доступ", inGrace(), false},
		{"мягкий доступ кончился до прогона", graceOver(), true},
		{"истекла", expiredSub(), true},
		{"новая", Subscription{UserID: 7}, true},
	}
	for _, tc := range cases {
		if got := tc.in.periodOver(ruleNow); got != tc.over {
			t.Errorf("%s: период кончился %v, ждали %v", tc.name, got, tc.over)
		}
	}
}

// Докупленные устройства оплачиваются при продлении, только пока период продолжается: идёт или в мягком
// доступе. Закончившийся период продлевается новым, устройства сгорают и в цену не входят.
func TestSubRenewDevicesByTerm(t *testing.T) {
	cases := []struct {
		name   string
		in     Subscription
		tariff int64
		want   int
	}{
		{"идёт, свой тариф", withExtras(running()), 1, 2},
		{"идёт, другой тариф", withExtras(running()), 2, 0},
		{"мягкий доступ, свой тариф", inGrace(), 1, 2},
		{"срок вышел до прогона истечения", overdue(), 1, 0},
		{"мягкий доступ кончился до прогона", graceOver(), 1, 0},
	}
	for _, tc := range cases {
		if got := tc.in.renewDevices(tc.tariff, ruleNow); got != tc.want {
			t.Errorf("%s: продлевается %d устройств, ждали %d", tc.name, got, tc.want)
		}
	}
}

// Срез за возврат не сдвигает дату окончания вперёд: срезается только идущий срок, а идущий мягкий доступ
// кончается сейчас. Подписку, у которой срок не идёт, срез не меняет.
func TestSubRefundCutRule(t *testing.T) {
	trial := trialSub()
	free := running()
	free.PaidDays, free.PaidPrice = 0, 0
	// Подарок другого срока и цены забран поверх своей покупки: цена подписки от подарка, срез по своей покупке.
	gifted := running()
	gifted.PeriodDays, gifted.Price, gifted.ExpiresAt = 365, 300000, at(370)
	importedGrace := importedRunning()
	importedGrace.ExpiresAt, importedGrace.GraceUntil = at(-1), at(2)
	graceGone := graceOver()
	cases := []struct {
		name  string
		in    Subscription
		rest  int64
		ok    bool
		want  time.Time
		grace time.Time // конец мягкого доступа после среза
	}{
		{"день по цене", running(), 1000, true, at(4), time.Time{}},
		{"неполный день целым", running(), 1001, true, at(3), time.Time{}},
		{"не раньше сегодня", running(), 30000, true, ruleNow, time.Time{}},
		{"пробная", trial, 1000, false, at(2), time.Time{}},
		{"своих оплаченных дней нет", free, 1000, false, at(5), time.Time{}},
		{"после подарка по цене своей покупки", gifted, 30000, true, at(340), time.Time{}},
		{"мягкий доступ: срок не сдвигается вперёд, доступ кончается сейчас", inGrace(), 1000, true, at(-1), ruleNow},
		{"мягкий доступ: большой остаток", inGrace(), 30000, true, at(-1), ruleNow},
		{"мягкий доступ перенесённой без цены кончается сейчас", importedGrace, 1000, true, at(-1), ruleNow},
		{"мягкий доступ уже кончился: ничего не меняется", graceGone, 1000, false, at(-4), graceGone.GraceUntil},
		{"срок вышел до прогона: ничего не меняется", overdue(), 1000, false, overdue().ExpiresAt, time.Time{}},
		{"истекла: ничего не меняется", expiredSub(), 1000, false, at(-3), time.Time{}},
	}
	for _, tc := range cases {
		s := tc.in
		ok := s.cutForRefund(tc.rest, ruleNow)
		if ok != tc.ok || s.ExpiresAt != tc.want || s.GraceUntil != tc.grace || s.InGrace(ruleNow) || s.ExpiresAt.After(tc.in.ExpiresAt) {
			t.Errorf("%s: срезано %v, до %v, мягкий до %v; ждали %v до %v, мягкий до %v", tc.name, ok, s.ExpiresAt, s.GraceUntil, tc.ok, tc.want, tc.grace)
		}
		if ok && tc.grace.IsZero() && s.GraceEndedAt != s.ExpiresAt {
			t.Errorf("%s: конец мягкого %v, ждали %v: на это окончание мягкого доступа больше нет", tc.name, s.GraceEndedAt, s.ExpiresAt)
		}
		if !ok && !reflect.DeepEqual(s, tc.in) {
			t.Errorf("%s: без среза подписка изменилась: %+v", tc.name, s)
		}
		if ok && (s.Live(ruleNow) && !s.running(ruleNow)) {
			t.Errorf("%s: после среза остался доступ без срока: %+v", tc.name, s)
		}
	}
}
