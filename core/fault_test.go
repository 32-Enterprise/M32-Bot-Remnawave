package core_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// ctxBg это контекст тестов сбоев.
var ctxBg = context.Background()

// errFault это сбой хранилища, который подкладывает faultStore.
var errFault = errors.New("сбой хранилища (тест)")

// fault считает вызовы хранилища и роняет вызов с номером at или первый вызов метода name.
// at 0 и пустой name значат без сбоев.
type fault struct {
	mu    sync.Mutex
	at, n int
	name  string
	skip  int // сколько вызовов name пропустить до сбоя
	where string
}

func (f *fault) hit(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	if f.where == "" && f.name != "" && name == f.name && f.skip > 0 {
		f.skip--
		return nil
	}
	if f.where == "" && (f.at != 0 && f.n == f.at || f.name != "" && name == f.name) {
		f.where = name
		return errFault
	}
	return nil
}

// arm начинает счёт заново и роняет at-й вызов.
func (f *fault) arm(at int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.at, f.n, f.name, f.skip, f.where = at, 0, "", 0, ""
}

// armName роняет вызов метода name (например "Tx.Admin"), пропустив skip первых.
func (f *fault) armName(name string, skip int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.at, f.n, f.name, f.skip, f.where = 0, 0, name, skip, ""
}

// faulty это env, у которого хранилище умеет падать по armName.
func faulty(t *testing.T, build func(t *testing.T) *env) (*env, *fault) {
	t.Helper()
	f := &fault{}
	faults.Store(t, f)
	t.Cleanup(func() { faults.Delete(t) })
	return build(t), f
}

// fired говорит, сработал ли сбой, и на каком методе.
func (f *fault) fired() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.where, f.where != ""
}

// calls это сколько вызовов хранилища было с последнего arm.
func (f *fault) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.n
}

// faultStore это хранилище тестов, у которого любой вызов (и внутри транзакции тоже) может вернуть ошибку.
// Методы-обёртки пишет TestFaultWrapFresh в fault_wrap_test.go.
type faultStore struct {
	coretest.Inspect
	f *fault
}

type faultTx struct {
	core.Tx
	f *fault
}

func (s faultStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	if err := s.f.hit("Store.Tx"); err != nil {
		return err
	}
	return s.Inspect.Tx(ctx, func(tx core.Tx) error { return fn(faultTx{Tx: tx, f: s.f}) })
}

// faults это сбои хранилищ по тестам: newStore оборачивает хранилище теста, для которого здесь есть запись.
var faults sync.Map

// sweepCase это сценарий для sweep: build собирает ядро и состояние без сбоев (хранилище берёт из newStore)
// и отдаёт хранилище и действие, которое потом будет падать.
type sweepCase struct {
	name  string
	build func(t *testing.T) (coretest.Inspect, func() error)
	// swallow: сбой может не дойти до вызывающего, даже если ничего не записано: действие само пишет его в журнал
	// и тревогу (прогоны по многим абонентам). Деньги всё равно должны сходиться.
	swallow bool
	// closed: вход и привязка при сбое базы отказывают своим кодом («ссылка устарела», «неверный пароль»):
	// это закрытая дверь, а не потерянная ошибка. Деньги всё равно должны сходиться.
	closed bool
	// heal: действие это прогон фоновой задачи, следующий прогон без сбоя доводит дело до того же, что прогон без сбоя.
	heal bool
}

// sweep роняет по очереди каждый вызов хранилища, который делает действие, и проверяет: ошибка дошла до
// вызывающего (или главное уже записано до сбоя), деньги сходятся (баланс равен истории, оплаченный платёж зачислен один раз), а если состояние
// не изменилось, повтор без сбоя даёт те же деньги и сроки, что прогон без сбоев.
func sweep(t *testing.T, cases []sweepCase) {
	t.Helper()
	for i, sc := range cases {
		if onSQLite() && i > 0 {
			continue
		}
		t.Run(sc.name, func(t *testing.T) {
			f := &fault{}
			faults.Store(t, f)
			t.Cleanup(func() { faults.Delete(t) })
			st, act := sc.build(t)
			f.arm(0)
			cleanErr := act()
			total := f.calls()
			want := moneyState(t, st)
			if total == 0 {
				t.Skip("действие не зовёт хранилище: проверять нечего")
			}
			for _, at := range faultPoints(total) {
				sweepAt(t, sc, at, cleanErr, want)
			}
		})
	}
}

func sweepAt(t *testing.T, sc sweepCase, at int, cleanErr error, want string) {
	t.Helper()
	t.Run(strconv.Itoa(at), func(t *testing.T) {
		f := &fault{}
		faults.Store(t, f)
		t.Cleanup(func() { faults.Delete(t) })
		st, act := sc.build(t)
		before := st.Fingerprint()
		f.arm(at)
		err := act()
		where, fired := f.fired()
		f.arm(0)
		if !fired {
			return
		}
		if err := moneyOK(t, st); err != nil {
			t.Fatalf("сбой в %s: %v", where, err)
		}
		same := st.Fingerprint() == before
		switch {
		case sc.closed && (err == nil || !errors.Is(err, errFault)):
			return
		case err == nil && !sc.swallow && same:
			// Сбой в шаге после записи (уведомление, покупка из корзины после зачисления) вызывающему не нужен:
			// главное уже записано, хвост доводят фоновые задачи. Сбой, после которого не записано ничего, должен дойти.
			t.Fatalf("сбой в %s не дошёл до вызывающего, и ничего не записано", where)
		case err != nil && !errors.Is(err, errFault) && same:
			// Сбой до первой записи подменён другой ошибкой. После записи (задача в очереди) сценарий может
			// отвечать своим кодом («панель недоступна»): дело доводит очередь.
			t.Fatalf("сбой в %s подменён ошибкой %v", where, err)
		case !sc.heal && (err == nil || !same):
			return // часть шагов прошла до сбоя: это проверяют тесты конкретного сценария
		}
		// Повтор (для фоновой задачи следующий прогон) без сбоя даёт то же, что прогон без сбоя.
		if err := act(); (err == nil) != (cleanErr == nil) {
			t.Fatalf("после сбоя в %s повтор: %v, без сбоя было %v", where, err, cleanErr)
		}
		if got := moneyState(t, st); got != want {
			t.Fatalf("после сбоя в %s и повтора деньги и сроки\n%s\nа без сбоя\n%s", where, got, want)
		}
	})
}

// onSQLite говорит, что тесты ядра идут на настоящей базе. Там sweep берёт первый сценарий каждой таблицы и роняет
// в нём один вызов из середины: проверяется, что настоящий откат ведёт себя как откат фейка. Каждый вызов каждого
// сценария роняется на тестовом хранилище, а база с миграциями под -race на каждую точку стоила бы десятки минут.
func onSQLite() bool { return os.Getenv("WORKER_CORE_STORE") == "sqlite" }

// faultPoints отдаёт номера вызовов, которые sweep уронит: все на тестовом хранилище, средний на SQLite.
func faultPoints(total int) []int {
	if onSQLite() {
		return []int{(total + 1) / 2}
	}
	out := make([]int, total)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

// maxSweepUser это до какого номера moneyState и moneyOK ищут абонентов: сценарии sweep маленькие.
const maxSweepUser = 60

// moneyState это балансы, история денег, оплаченные и возвращённые платежи и сроки подписок строкой, без номеров
// и случайных полей.
func moneyState(t *testing.T, st coretest.Inspect) string {
	t.Helper()
	var b strings.Builder
	for id := int64(1); id <= maxSweepUser; id++ {
		u, err := st.User(context.Background(), id)
		if errors.Is(err, core.ErrNotFound) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "абонент %d: баланс %d", u.TgID, u.Balance)
		if sub, err := st.SubByUser(context.Background(), id); err == nil {
			fmt.Fprintf(&b, ", подписка %s до %s тариф %d", sub.Status, sub.ExpiresAt.Format(dateFmt), sub.TariffID)
		}
		b.WriteString("\n")
	}
	for _, e := range st.AllLedger() {
		fmt.Fprintf(&b, "история: %d %s %d %s\n", e.UserID, e.Reason, e.Amount, e.RefType)
	}
	for _, p := range st.AllPayments() {
		// Неоплаченные платежи денег не двигают: лишний «ошибка» после сбоя и повтора допустим.
		if p.Status == core.PayPaid || p.Status == core.PayRefunded {
			fmt.Fprintf(&b, "платёж: %d %s %d %s\n", p.UserID, p.Gateway, p.Amount, p.Status)
		}
	}
	return b.String()
}

// moneyOK: баланс каждого абонента равен сумме его истории и не меньше нуля, ссылка двигает деньги один раз,
// оплаченный платёж зачислен ровно один раз, неоплаченный ни разу.
func moneyOK(t *testing.T, st coretest.Inspect) error {
	t.Helper()
	sums, refs, topups := map[int64]int64{}, map[string]bool{}, map[int64]int{}
	for _, e := range st.AllLedger() {
		sums[e.UserID] += e.Amount
		if e.RefID != 0 {
			k := fmt.Sprintf("%s|%d", e.RefType, e.RefID)
			if refs[k] {
				return fmt.Errorf("ссылка %s двинула деньги второй раз", k)
			}
			refs[k] = true
		}
		if e.RefType == "payment" {
			topups[e.RefID]++
		}
	}
	for id := int64(1); id <= maxSweepUser; id++ {
		u, err := st.User(context.Background(), id)
		if errors.Is(err, core.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if u.Balance != sums[id] || u.Balance < 0 {
			return fmt.Errorf("абонент %d: баланс %d, сумма истории %d", id, u.Balance, sums[id])
		}
	}
	for _, p := range st.AllPayments() {
		paid := !p.PaidAt.IsZero()
		if n := topups[p.ID]; paid && n != 1 || !paid && n != 0 {
			return fmt.Errorf("платёж %d (%s, оплачен %v) зачислен %d раз", p.ID, p.Status, paid, n)
		}
	}
	return nil
}
