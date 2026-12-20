package core_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// noDetails проверяет, что реквизиты не попали в журнал действий и в задачи очереди.
func noDetails(t *testing.T, e *env) {
	t.Helper()
	for _, a := range e.st.Audit() {
		for _, v := range a.Details {
			if strings.Contains(v, "1234") {
				t.Fatalf("реквизиты в журнале: %+v", a)
			}
		}
	}
	for _, task := range e.st.Tasks() {
		if strings.Contains(string(task.Payload), "1234") {
			t.Fatalf("реквизиты в очереди: %s", task.Payload)
		}
	}
}

func notifyOf(t *testing.T, e *env, key string) (core.NotifyTask, bool) {
	t.Helper()
	for _, n := range notifyTasks(t, e) {
		if n.Key == key {
			return n, true
		}
	}
	return core.NotifyTask{}, false
}

// «Выплачено»: заявка закрыта, деньги ушли навсегда и считаются выплаченными, абонент получает уведомление,
// действие в журнале без реквизитов. Второе решение и отмена абонентом после него не проходят.
func TestWithdrawPaid(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.c.PayWithdraw(ctx, core.AsActor(owner), w.ID)
	if err != nil || got.Status != core.WithdrawPaid || got.AdminTg != owner || got.DecidedAt.IsZero() {
		t.Fatalf("выплата: %+v %v", got, err)
	}
	m, err := e.c.RefMoney(ctx, e.user.ID)
	if err != nil || !reflect.DeepEqual(m, core.RefMoney{Balance: 300, Earned: 1500, Paid: 1200, Available: 300}) {
		t.Fatalf("деньги после выплаты %+v %v", m, err)
	}
	if n, ok := notifyOf(t, e, "notify.withdraw_paid"); !ok || n.Vars["amount"] != "1200" || n.UserID != e.user.ID {
		t.Fatalf("уведомление абоненту %+v", notifyTasks(t, e))
	}
	audit := e.st.Audit()
	if last := audit[len(audit)-1]; last.Action != "withdraw.paid" || last.Target != "user:"+itoa(int(e.user.ID)) ||
		last.Details["amount"] != "1200" || last.Details["id"] != itoa(int(w.ID)) {
		t.Fatalf("журнал %+v", last)
	}
	noDetails(t, e)
	for name, call := range map[string]func() error{
		"вторая выплата": func() error { return errOf(e.c.PayWithdraw(ctx, core.AsActor(owner), w.ID)) },
		"отказ после выплаты": func() error {
			return errOf(e.c.RejectWithdraw(ctx, core.AsActor(owner), w.ID, "поздно"))
		},
		"отмена после выплаты": func() error { return errOf(e.c.CancelWithdraw(ctx, e.user.ID, w.ID)) },
	} {
		if err := call(); !errors.Is(err, core.ErrWithdrawDecided) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if b := e.balance(t); b != 300 {
		t.Fatalf("баланс %d", b)
	}
	if _, err := e.c.PayWithdraw(ctx, core.AsActor(owner), 999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нет такой заявки: %v", err)
	}
}

// «Отказано»: нужна причина до 500 знаков, деньги возвращаются на баланс строкой истории, абонент видит причину.
func TestWithdrawRejected(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	w, err := e.withdraw(1500, details)
	if err != nil {
		t.Fatal(err)
	}
	for _, reason := range []string{"", "  \n ", strings.Repeat("я", 501)} {
		if _, err := e.c.RejectWithdraw(ctx, core.AsActor(owner), w.ID, reason); !errors.Is(err, core.ErrWithdrawNoReason) {
			t.Fatalf("причина %q: %v", reason, err)
		}
	}
	got, err := e.c.RejectWithdraw(ctx, core.AsActor(owner), w.ID, " Номер карты неполный ")
	if err != nil || got.Status != core.WithdrawRejected || got.Reason != "Номер карты неполный" || got.AdminTg != owner {
		t.Fatalf("отказ: %+v %v", got, err)
	}
	if b := e.balance(t); b != 1500 {
		t.Fatalf("баланс после отказа %d", b)
	}
	led := e.st.AllLedger()
	if last := led[len(led)-1]; last.Amount != 1500 || last.RefType != core.RefWithdrawBack || last.RefID != w.ID {
		t.Fatalf("строка возврата %+v", last)
	}
	n, ok := notifyOf(t, e, "notify.withdraw_rejected")
	if !ok || n.Vars["amount"] != "1500" || n.Vars["reason"] != "Номер карты неполный" {
		t.Fatalf("уведомление абоненту %+v", notifyTasks(t, e))
	}
	audit := e.st.Audit()
	if last := audit[len(audit)-1]; last.Action != "withdraw.reject" || last.Details["reason"] != "Номер карты неполный" {
		t.Fatalf("журнал %+v", last)
	}
	noDetails(t, e)
	m, err := e.c.RefMoney(ctx, e.user.ID)
	if err != nil || m.Available != 1500 {
		t.Fatalf("после отказа можно вывести %+v %v", m, err)
	}
}

// Помощник с правом grant решает заявки, владелец получает тревогу о деньгах, как при любом денежном действии
// помощника. Без права список, карточка и решения закрыты.
func TestWithdrawHelper(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	const helper = 77
	seedHelper(t, e, helper, core.PermGrant)
	seedHelper(t, e, helper+1, core.PermStats, core.PermUsers)
	w, err := e.withdraw(1500, details)
	if err != nil {
		t.Fatal(err)
	}
	stranger := core.AsActor(helper + 1)
	for name, call := range map[string]func() error{
		"список":   func() error { return errOf(e.c.Withdrawals(ctx, stranger, "", "", 0)) },
		"карточка": func() error { return errOf(e.c.WithdrawalCard(ctx, stranger, w.ID)) },
		"выплата":  func() error { return errOf(e.c.PayWithdraw(ctx, stranger, w.ID)) },
		"отказ":    func() error { return errOf(e.c.RejectWithdraw(ctx, stranger, w.ID, "нет")) },
	} {
		if err := call(); !errors.Is(err, core.ErrForbidden) {
			t.Errorf("%s без права: %v", name, err)
		}
	}
	if _, err := e.c.PayWithdraw(ctx, core.AsActor(helper), w.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if alerts(e, "admin.helper_money") != 1 {
		t.Fatalf("тревог о деньгах помощника %d", alerts(e, "admin.helper_money"))
	}
}

// seedHelper заводит помощника с правами прямо в хранилище.
func seedHelper(t *testing.T, e *env, tg int64, perms ...core.Perm) {
	t.Helper()
	a := core.Admin{TgID: tg, PassHash: "x", Perms: perms, CreatedAt: e.clock.Now()}
	if err := e.st.Tx(context.Background(), func(tx core.Tx) error { return tx.SaveAdmin(a) }); err != nil {
		t.Fatal(err)
	}
}

// Список заявок: новые первыми, фильтр по статусу, поиск по номеру заявки, Telegram ID и имени абонента.
// Реквизиты в списке маской из последних 4 знаков, целиком только в карточке, там же деньги абонента за друзей.
func TestWithdrawList(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	first, err := e.withdraw(1000, details)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RejectWithdraw(ctx, core.AsActor(owner), first.ID, "нет"); err != nil {
		t.Fatal(err)
	}
	second, err := e.withdraw(1100, "+7 000 000-00-00")
	if err != nil {
		t.Fatal(err)
	}
	list := func(status, q string) []int64 {
		t.Helper()
		page, err := e.c.Withdrawals(ctx, core.AsActor(owner), status, q, 0)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, r := range page.Items {
			if r.Withdrawal.Details == details || r.Withdrawal.Details == "+7 000 000-00-00" {
				t.Fatalf("реквизиты целиком в списке: %+v", r)
			}
			ids = append(ids, r.Withdrawal.ID)
		}
		return ids
	}
	cases := []struct {
		name, status, q string
		want            []int64
	}{
		{"все", "", "", []int64{second.ID, first.ID}},
		{"открытые", "open", "", []int64{second.ID}},
		{"отказанные", "rejected", "", []int64{first.ID}},
		{"по номеру", "", itoa(int(first.ID)), []int64{first.ID}},
		{"по Telegram ID", "", "1001", []int64{second.ID, first.ID}},
		{"по имени", "", "@IV", []int64{second.ID, first.ID}},
		{"никого", "", "petr", nil},
	}
	for _, c := range cases {
		if got := list(c.status, c.q); !slicesEqual(got, c.want) {
			t.Errorf("%s: %v, ждали %v", c.name, got, c.want)
		}
	}
	if _, err := e.c.Withdrawals(ctx, core.AsActor(owner), "lost", "", 0); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("неизвестный статус: %v", err)
	}
	page, err := e.c.Withdrawals(ctx, core.AsActor(owner), "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if r := page.Items[1]; r.Withdrawal.Details != "•••• 1234" || r.Username != "ivan" || r.TgID != 1001 {
		t.Fatalf("строка списка %+v", r)
	}
	card, err := e.c.WithdrawalCard(ctx, core.AsActor(owner), second.ID)
	if err != nil || card.Row.Withdrawal.Details != "+7 000 000-00-00" || card.Money.Earned != 1500 || card.Money.Pending != 1100 {
		t.Fatalf("карточка %+v %v", card, err)
	}
}

func slicesEqual(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Открытые заявки видны в меню числом и в «Нужно внимание» тем, у кого есть право grant.
func TestWithdrawAttention(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	seedHelper(t, e, 78, core.PermStats)
	if _, err := e.withdraw(1500, details); err != nil {
		t.Fatal(err)
	}
	m, err := e.c.MenuState(ctx, core.AsActor(owner))
	if err != nil || m.OpenWithdrawals == nil || *m.OpenWithdrawals != 1 {
		t.Fatalf("меню владельца %+v %v", m, err)
	}
	list, err := e.c.Attention(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	var sig *core.Signal
	for i := range list {
		if list[i].Kind == core.SignalWithdrawals {
			sig = &list[i]
		}
	}
	if sig == nil || sig.Screen != "withdrawals" || sig.Count != 1 || sig.Amount != 1500 || !sig.Since.Equal(e.clock.Now()) {
		t.Fatalf("сигнал %+v в %+v", sig, list)
	}
	m, err = e.c.MenuState(ctx, core.AsActor(78))
	if err != nil || m.OpenWithdrawals != nil {
		t.Fatalf("меню помощника без grant %+v %v", m, err)
	}
	list, err = e.c.Attention(ctx, core.AsActor(78))
	for _, s := range list {
		if err != nil || s.Kind == core.SignalWithdrawals {
			t.Fatalf("сигнал помощнику без grant: %+v %v", list, err)
		}
	}
}
