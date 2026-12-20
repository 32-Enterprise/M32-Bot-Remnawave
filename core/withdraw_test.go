package core_test

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// details это выдуманные реквизиты для тестов.
const details = "Карта 0000 0000 0000 1234"

// withdrawEnv это абонент e.user, который заработал 1500 на друге (10% с покупки за 150 ₽). Вывод включён,
// порог 10 ₽, удержания нет (его проверяют тесты удержания).
func withdrawEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	friendBuys(t, e, 2001, tr, 15000)
	setCfg(t, e, "ref.withdraw", "true", "ref.withdraw_min", "1000", "ref.withdraw_hold_days", "0")
	e.st.DropTasks()
	return e
}

func setCfg(t *testing.T, e *env, kv ...string) {
	t.Helper()
	for i := 0; i+1 < len(kv); i += 2 {
		if err := e.cfg.Set(kv[i], kv[i+1]); err != nil {
			t.Fatal(err)
		}
	}
}

func (e *env) withdraw(amount int64, det string) (core.Withdrawal, error) {
	return e.c.RequestWithdraw(context.Background(), e.user.ID, amount, det, coretest.Key())
}

// Вывод выключен, режим дней, приглашения выключены, сумма меньше порога или больше доступного, реквизиты пустые
// или длиннее 200 знаков: отказ своим кодом, деньги и заявки не тронуты.
func TestWithdrawRefusals(t *testing.T) {
	cases := []struct {
		name    string
		cfg     []string
		amount  int64
		details string
		want    error
	}{
		{"вывод выключен", []string{"ref.withdraw", "false"}, 1500, details, core.ErrWithdrawOff},
		{"режим дней", []string{"ref.reward", "days"}, 1500, details, core.ErrWithdrawOff},
		{"приглашения выключены", []string{"feature.referrals", "false"}, 1500, details, core.ErrWithdrawOff},
		{"меньше порога", nil, 999, details, core.ErrWithdrawMin},
		{"ноль", nil, 0, details, core.ErrWithdrawMin},
		{"минус", nil, -1500, details, core.ErrWithdrawMin},
		{"больше заработанного", nil, 1501, details, core.ErrWithdrawTooMuch},
		{"пустые реквизиты", nil, 1500, " \n\t ", core.ErrWithdrawDetails},
		{"длинные реквизиты", nil, 1500, strings.Repeat("я", 201), core.ErrWithdrawDetails},
		{"управляющий знак", nil, 1500, "Карта\x00 1234", core.ErrWithdrawDetails},
		{"не UTF-8", nil, 1500, "Карта \xff", core.ErrWithdrawDetails},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := withdrawEnv(t)
			setCfg(t, e, c.cfg...)
			before := e.st.Fingerprint()
			if _, err := e.withdraw(c.amount, c.details); !errors.Is(err, c.want) {
				t.Fatalf("ошибка %v, ждали %v", err, c.want)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("отказ что-то поменял")
			}
		})
	}
}

// Заявка замораживает сумму: она списана с баланса строкой «заявка на вывод» и потратить её нельзя. Реквизиты
// обрезаны по краям, владелец узнаёт о заявке в теме платежей без реквизитов. Повтор с тем же ключом отдаёт ту же
// заявку без второго списания, вторая заявка с новым ключом не проходит.
func TestWithdrawFreezes(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	key := coretest.Key()
	w, err := e.c.RequestWithdraw(ctx, e.user.ID, 1500, "  "+details+"\n", key)
	if err != nil {
		t.Fatal(err)
	}
	if w.ID == 0 || w.UserID != e.user.ID || w.Amount != 1500 || w.Details != details || w.Status != core.WithdrawOpen {
		t.Fatalf("заявка %+v", w)
	}
	if b := e.balance(t); b != 0 {
		t.Fatalf("баланс %d после заявки на весь заработок", b)
	}
	led := e.st.AllLedger()
	last := led[len(led)-1]
	if last.Amount != -1500 || last.Reason != core.ReasonWithdraw || last.RefType != core.RefWithdraw || last.RefID != w.ID {
		t.Fatalf("строка истории %+v", last)
	}
	m, err := e.c.RefMoney(ctx, e.user.ID)
	if err != nil || !reflect.DeepEqual(m, core.RefMoney{Earned: 1500, Pending: 1500}) {
		t.Fatalf("деньги за друзей %+v %v", m, err)
	}
	ev := adminTasks(t, e)
	if len(ev) != 1 || ev[0].Topic != core.TopicPayments || ev[0].Key != "admin.withdraw_new" ||
		ev[0].Vars["amount"] != "1500" || ev[0].Vars["id"] != itoa(int(w.ID)) {
		t.Fatalf("событие владельцу %+v", ev)
	}
	for _, v := range ev[0].Vars {
		if strings.Contains(v, "1234") {
			t.Fatalf("реквизиты в событии: %+v", ev[0].Vars)
		}
	}
	again, err := e.c.RequestWithdraw(ctx, e.user.ID, 1500, details, key)
	if err != nil || again != w || e.balance(t) != 0 || len(e.st.AllLedger()) != len(led) {
		t.Fatalf("повтор с тем же ключом: %+v %v, баланс %d", again, err, e.balance(t))
	}
	if _, err := e.withdraw(1000, details); !errors.Is(err, core.ErrWithdrawOpen) {
		t.Fatalf("вторая заявка: %v", err)
	}
	tr := e.tariff(t, "Неделя", core.Period{Days: 7, Price: 100})
	if _, err := coretest.Buy(ctx, e.c, e.user.ID, tr.ID, 7); !errors.Is(err, core.ErrNotEnoughMoney) {
		t.Fatalf("покупка на замороженные деньги: %v", err)
	}
}

// Абонент отменяет открытую заявку: деньги возвращаются строкой истории, владелец узнаёт об отмене. Отменить
// второй раз или чужую заявку нельзя, после отмены можно оставить новую.
func TestWithdrawCancel(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	other := newEnvUser(t, e, 3001)
	if _, err := e.c.CancelWithdraw(ctx, other, w.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("чужая заявка: %v", err)
	}
	e.st.DropTasks()
	got, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID)
	if err != nil || got.Status != core.WithdrawCanceled || got.DecidedAt.IsZero() || got.AdminTg != 0 {
		t.Fatalf("отмена: %+v %v", got, err)
	}
	if b := e.balance(t); b != 1500 {
		t.Fatalf("баланс %d после отмены", b)
	}
	led := e.st.AllLedger()
	last := led[len(led)-1]
	if last.Amount != 1200 || last.Reason != core.ReasonRefund || last.RefType != core.RefWithdrawBack || last.RefID != w.ID {
		t.Fatalf("строка возврата %+v", last)
	}
	if ev := adminTasks(t, e); len(ev) != 1 || ev[0].Key != "admin.withdraw_canceled" || ev[0].Topic != core.TopicPayments {
		t.Fatalf("событие владельцу %+v", ev)
	}
	if _, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID); !errors.Is(err, core.ErrWithdrawDecided) {
		t.Fatalf("вторая отмена: %v", err)
	}
	if b := e.balance(t); b != 1500 {
		t.Fatalf("баланс %d после второй отмены", b)
	}
	// Вывод выключили, пока заявка ждала: отменить её всё равно можно, деньги не застревают.
	w, err = e.withdraw(1500, details)
	if err != nil {
		t.Fatal(err)
	}
	setCfg(t, e, "ref.withdraw", "false")
	if _, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID); err != nil || e.balance(t) != 1500 {
		t.Fatalf("отмена при выключенном выводе: %v, баланс %d", err, e.balance(t))
	}
}

// Две заявки одновременно с разными ключами: проходит одна, деньги замораживаются один раз.
func TestRaceWithdraw(t *testing.T) {
	if os.Getenv("WORKER_CORE_STORE") != "sqlite" {
		t.Skip("гонки проверяются на SQLite: WORKER_CORE_STORE=sqlite")
	}
	e := withdrawEnv(t)
	errs := race(func(int) error {
		_, err := e.withdraw(1000, details)
		return err
	})
	ok := 0
	for i, err := range errs {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, core.ErrWithdrawOpen) && !errors.Is(err, core.ErrWithdrawTooMuch):
			t.Errorf("горутина %d: %v", i, err)
		}
	}
	if ok != 1 || e.balance(t) != 500 {
		t.Fatalf("прошло %d заявок, баланс %d", ok, e.balance(t))
	}
}

// Реквизиты от абонента: любой ввод либо отказ ErrWithdrawDetails, либо 1..200 знаков UTF-8 без пробелов по краям
// и без управляющих знаков, кроме перевода строки.
func FuzzWithdrawDetails(f *testing.F) {
	for _, s := range []string{details, "", " ", "\n\n", "a\r\nb", "\x00", "\xff", strings.Repeat("я", 200), strings.Repeat("я", 201),
		"\u202eтекст", " Карта\t1234 "} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		got, err := core.CleanDetails(raw)
		if err != nil {
			if !errors.Is(err, core.ErrWithdrawDetails) || got != "" {
				t.Fatalf("%q: %q %v", raw, got, err)
			}
			return
		}
		n := utf8.RuneCountInString(got)
		bad := strings.ContainsFunc(got, func(r rune) bool { return unicode.IsControl(r) && r != '\n' })
		if !utf8.ValidString(got) || n < 1 || n > core.MaxDetails || bad || got != strings.TrimSpace(got) {
			t.Fatalf("%q дал %q", raw, got)
		}
	})
}

// «Друзья» абонента: включён ли вывод, порог, сколько можно вывести, открытая заявка и последние заявки
// с реквизитами маской. Выключили вывод, пока заявка ждёт: её видно, чтобы отменить.
func TestUserWithdraw(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	v, err := e.c.UserWithdraw(ctx, e.user.ID)
	if err != nil || !v.Show() || !v.On || v.Min != 1000 || v.Money.Available != 1500 || v.Open != nil || len(v.History) != 0 {
		t.Fatalf("до заявки %+v %v", v, err)
	}
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	setCfg(t, e, "ref.withdraw", "false")
	v, err = e.c.UserWithdraw(ctx, e.user.ID)
	if err != nil || !v.Show() || v.On || v.Open == nil || v.Open.ID != w.ID || v.Open.Details != "•••• 1234" ||
		v.Money.Pending != 1200 || v.Money.Available != 300 {
		t.Fatalf("открытая заявка при выключенном выводе %+v %v", v, err)
	}
	if _, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID); err != nil {
		t.Fatal(err)
	}
	v, err = e.c.UserWithdraw(ctx, e.user.ID)
	if err != nil || v.Show() || len(v.History) != 1 || v.History[0].Status != core.WithdrawCanceled {
		t.Fatalf("выключен и заявок нет %+v %v", v, err)
	}
	setCfg(t, e, "feature.referrals", "false")
	if _, err := e.c.UserWithdraw(ctx, e.user.ID); !errors.Is(err, core.ErrFeatureOff) {
		t.Fatalf("приглашения выключены: %v", err)
	}
}
