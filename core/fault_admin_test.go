package core_test

import (
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// TestFaultAdminTable: каждая функция админа из таблицы прав, вызванная владельцем, при сбое хранилища на любом шаге
// отдаёт ошибку, не пишет половину действия и журнала, а повтор проходит так же, как без сбоя.
func TestFaultAdminTable(t *testing.T) {
	var cases []sweepCase
	for _, name := range slices.Sorted(mapKeys(permTable)) {
		pc := permTable[name]
		cases = append(cases, sweepCase{name: name, swallow: lenient[name], closed: name == "BindChat", build: func(t *testing.T) (coretest.Inspect, func() error) {
			f := newPermFix(t)
			return f.st, func() error { return pc.call(ctxBg, f, core.AsActor(owner)) }
		}})
	}
	sweep(t, cases)
}

// lenient это функции, которые при сбое чтения отдают неполный ответ с отметкой: карточка абонента без устройств
// (DevicesOK false). BindChat при сбое отказывает «нет прав»: группа не привязывается.
var lenient = map[string]bool{"UserCard": true}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// TestFaultApprove: сбой хранилища, когда владелец жмёт «Да», не выполняет действие наполовину: ошибка доходит,
// а повторное «Да» выполняет его так же, как без сбоя.
func TestFaultApprove(t *testing.T) {
	type req func(f *permFix) (int64, error)
	settingReq := func(key, value string) req {
		return func(f *permFix) (int64, error) {
			res, err := f.c.SetSetting(ctxBg, core.AsActor(owner), key, value)
			return res.ConfirmID, err
		}
	}
	reqs := []struct {
		name string
		yes  bool
		do   req
	}{
		{"помощник", true, func(f *permFix) (int64, error) {
			return idOf(f.c.RequestAddHelper(ctxBg, core.AsActor(owner), 60, []core.Perm{core.PermUsers}, helpPw))
		}},
		{"помощник: нет", false, func(f *permFix) (int64, error) {
			return idOf(f.c.RequestAddHelper(ctxBg, core.AsActor(owner), 60, []core.Perm{core.PermUsers}, helpPw))
		}},
		{"секрет", true, func(f *permFix) (int64, error) {
			return idOf(f.c.RequestSecret(ctxBg, core.AsActor(owner), "yookassa.secret_key", "live_0123456789abcdef"))
		}},
		{"ключ чтения", true, func(f *permFix) (int64, error) {
			_, p, err := f.c.RequestReadKey(ctxBg, core.AsActor(owner), "Юг", "203.0.113.20")
			return p.ID, err
		}},
		{"токен бота", true, func(f *permFix) (int64, error) {
			return idOf(f.c.RequestBotToken(ctxBg, core.AsActor(owner), "123:good"))
		}},
		{"реквизиты", true, settingReq("manual.details", "Карта 1111 2222")},
		{"доступ по адресам", true, settingReq("admin.allow_ips", "203.0.113.5")},
		{"техработы", true, func(f *permFix) (int64, error) {
			res, err := f.c.SetMaintenance(ctxBg, core.AsActor(owner), true, "Обновляем серверы")
			return res.ConfirmID, err
		}},
		{"рассылка", true, func(f *permFix) (int64, error) { return idOf(f.c.StartBroadcast(ctxBg, core.AsActor(owner), f.bc)) }},
		{"внешнее действие", true, func(f *permFix) (int64, error) {
			return idOf(f.c.RequestAction(ctxBg, core.AsActor(owner), "export", map[string]string{"what": "users"}))
		}},
	}
	var cases []sweepCase
	for _, r := range reqs {
		cases = append(cases, sweepCase{name: r.name, build: func(t *testing.T) (coretest.Inspect, func() error) {
			f := newPermFix(t)
			id, err := r.do(f)
			if err != nil || id == 0 {
				t.Fatalf("заявка: %d %v", id, err)
			}
			return f.st, func() error { return f.c.AnswerConfirm(ctxBg, id, owner, r.yes) }
		}})
	}
	sweep(t, cases)
}
