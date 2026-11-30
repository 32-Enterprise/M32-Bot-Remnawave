package core_test

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// picker выбирает следующий шаг и его аргументы. Зерно math/rand даёт повторимый сценарий для make check,
// байты fuzz-теста (bytePick) дают сценарий, который ищет fuzz.
type picker interface {
	intn(n int) int
	// done говорит, что сценарий кончился: у байтов fuzz-теста есть конец, у зерна нет.
	done() bool
}

type randPick struct{ r *rand.Rand }

func (p randPick) intn(n int) int { return p.r.IntN(n) }
func (randPick) done() bool       { return false }

// giftRef это купленный подарок и его код: код ядро отдаёт только при покупке.
type giftRef struct {
	id, buyer int64
	code      string
}

// world это хранилище, ядро и то, что сценарий уже сделал: абоненты, платежи, подарки, ключи повтора.
// По этой памяти шаги выбирают, над чем действовать, а проверки знают, чего ждать.
type world struct {
	*payEnv
	t       testing.TB
	ctx     context.Context
	pick    picker
	users   []core.User
	tariffs []core.Tariff
	pays    []core.Payment
	gifts   []giftRef
	// keys это ключи повтора, с которыми действие прошло: «абонент|вид|ключ».
	keys map[string]bool
	// adjusts это сколько ручных правок денег прошло у абонента: столько строк admin в его истории.
	adjusts map[int64]int
	// expires это срок подписки абонента после прошлого шага; shrink это абоненты, которым шаг может его урезать.
	expires map[int64]time.Time
	shrink  map[int64]bool
	// lastTask это последняя задача очереди, которую проверки уже видели.
	lastTask int64
	nextTg   int64
	// jobs это сколько подписок и подарков задели фоновые задачи: видно, что сценарий до них доходит.
	jobs map[string]int
}

// maxUsers это предел абонентов сценария: рефералка новых больше не заводит.
const maxUsers = 6

func newWorld(t *testing.T, pick picker) *world {
	t.Helper()
	e := newPayEnv(t)
	w := &world{payEnv: e, t: t, ctx: context.Background(), pick: pick, keys: map[string]bool{},
		adjusts: map[int64]int{}, jobs: map[string]int{}, expires: map[int64]time.Time{}, shrink: map[int64]bool{}, nextTg: 2001}
	for k, v := range map[string]string{"addons.traffic": "10:15000,50:50000", "addons.device_month": "10000",
		"ref.each_percent": "5", "ref.welcome_bonus": "3000", "gifts.ttl_days": "7", "autorenew.days_before": "10"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	for _, tr := range []core.Tariff{
		{Name: "Месяц", Active: true, TrafficBytes: 100 << 30, Devices: 3, Squads: []string{"a"},
			Periods: []core.Period{{Days: 30, Price: 10000}, {Days: 90, Price: 25000}}},
		{Name: "Про", Active: true, TrafficBytes: 500 << 30, Devices: 5, Squads: []string{"b"},
			Periods: []core.Period{{Days: 30, Price: 20000}}},
	} {
		saved, err := e.c.SaveTariff(w.ctx, core.AsActor(owner), tr)
		if err != nil {
			t.Fatal(err)
		}
		w.tariffs = append(w.tariffs, saved)
	}
	for _, p := range []core.Promo{
		{Code: "CASH-500", Kind: core.PromoMoney, Value: 5000, MaxUses: 3, Active: true},
		{Code: "DAYS-07", Kind: core.PromoDays, Value: 7, TariffID: w.tariffs[0].ID, MaxUses: 100, Active: true},
	} {
		if _, err := e.c.SavePromo(w.ctx, core.AsActor(owner), p); err != nil {
			t.Fatal(err)
		}
	}
	w.users = append(w.users, e.user)
	for range 2 {
		if err := w.register(); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// register заводит абонента по реферальной ссылке случайного абонента.
func (w *world) register() error {
	ref := w.users[w.pick.intn(len(w.users))]
	u, err := w.c.RegisterRef(w.ctx, w.nextTg, "", "ru", ref.RefCode)
	if err != nil {
		return err
	}
	w.nextTg++
	w.users = append(w.users, u)
	return nil
}

func (w *world) user() int64 { return w.users[w.pick.intn(len(w.users))].ID }

func (w *world) tariff() core.Tariff { return w.tariffs[w.pick.intn(len(w.tariffs))] }

func (w *world) period(t core.Tariff) int { return t.Periods[w.pick.intn(len(t.Periods))].Days }

// key отдаёт ключ повтора из маленького набора: одинаковые ключи часто повторяются.
func (w *world) key(kind string) string { return fmt.Sprintf("%s-key-%012d", kind, w.pick.intn(4)) }

func (w *world) payment() (core.Payment, bool) {
	if len(w.pays) == 0 {
		return core.Payment{}, false
	}
	return w.pays[w.pick.intn(len(w.pays))], true
}

// once сверяет итог действия по ключу повтора с памятью сценария: первое прошедшее действие с ключом
// не может быть повтором, а повтор бывает только у ключа, с которым действие уже прошло.
func (w *world) once(userID int64, kind, key string, done, replayed bool) error {
	k := fmt.Sprintf("%d|%s|%s", userID, kind, key)
	switch {
	case replayed && !w.keys[k]:
		return violation("ключ %s: повтор без прошедшего действия", k)
	case done && !replayed && w.keys[k]:
		return violation("ключ %s: действие прошло второй раз", k)
	}
	if done {
		w.keys[k] = true
	}
	return nil
}

// violationError это нарушение, найденное самим шагом: в отличие от отказа ядра, сценарий на нём падает.
type violationError struct{ msg string }

func (v *violationError) Error() string { return v.msg }

func violation(format string, args ...any) error {
	return &violationError{msg: fmt.Sprintf(format, args...)}
}

// expected говорит, что ошибка это отказ ядра, который видит человек (код из core/errors.go): сценарий идёт дальше.
// Внутренняя ошибка или ошибка хранилища значит сбой.
func expected(err error) bool {
	var ce *core.Error
	var le *core.LimitError
	switch {
	case err == nil:
		return true
	case errors.Is(err, core.ErrInternal):
		return false
	case errors.As(err, &ce), errors.As(err, &le):
		return true
	}
	return false
}
