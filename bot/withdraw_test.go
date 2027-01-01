package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/store"
)

// plain это вызовы текстом с обычными пробелами: суммы пишутся с неразрывным пробелом.
func plain(calls []call) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) && r != '\n' {
			return ' '
		}
		return r
	}, render(calls))
}

// noRefCode заменяет случайный код приглашения в тексте и кнопках на REFCODE: эталон не зависит от него.
func noRefCode(calls []call, code string) []call {
	for i := range calls {
		calls[i].text = strings.ReplaceAll(calls[i].text, code, "REFCODE")
		if calls[i].markup == nil {
			continue
		}
		for _, row := range calls[i].markup.InlineKeyboard {
			for _, b := range row {
				if b.CopyText != nil {
					b.CopyText.Text = strings.ReplaceAll(b.CopyText.Text, code, "REFCODE")
				}
			}
		}
	}
	return calls
}

// withdrawBotEnv это абонент с выводом за друзей: заработано 1500 ₽, вывод от 500 ₽ без удержания (его проверяет
// свой тест).
func withdrawBotEnv(t *testing.T) (*env, core.User) {
	t.Helper()
	e := newEnv(t)
	u := e.start(t)
	e.set(t, "ref.withdraw", "true", "ref.withdraw_min", "50000", "ref.withdraw_hold_days", "0")
	// Бонус за друга строкой истории: как он заработан, проверяют тесты ядра.
	err := store.NewCoreStore(e.db).Tx(context.Background(), func(tx core.Tx) error {
		_, err := tx.AddLedger(core.LedgerEntry{UserID: u.ID, Amount: 150000, Reason: core.ReasonReferral, RefType: core.RefRefBuy,
			RefID: 900, CreatedAt: e.clock.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return e, u
}

// Вывод из «Друзей»: сумма сообщением (неверная не принимается), реквизиты сообщением (невидимые знаки
// не принимаются, разметка экранируется), проверка заявки и «Отправить заявку». Второе нажатие не создаёт
// вторую заявку, отмена возвращает деньги, решённая заявка видна в истории.
func TestWithdrawFlow(t *testing.T) {
	e, u := withdrawBotEnv(t)
	e.press(t, userTg, 5, "ref")
	golden(t, "ref_withdraw", noRefCode(e.api.take(), u.RefCode))
	e.press(t, userTg, 5, "wd")
	if got := plain(e.api.take()); !strings.Contains(got, "Сколько вывести?") || !strings.Contains(got, "[Всё: 1 500 ₽ → wda:150000]") {
		t.Fatalf("сумма: %s", got)
	}
	for _, bad := range []string{"abc", "100", "1 000", "-700", "700,555", "1e5", "1600"} {
		e.text(t, userTg, bad)
		if got := plain(e.api.take()); !strings.Contains(got, "Пришлите сумму числом от 500 ₽ до 1 500 ₽") {
			t.Fatalf("%q принято: %s", bad, got)
		}
	}
	e.text(t, userTg, "1000,5")
	if got := plain(e.api.take()); !strings.Contains(got, "Куда перевести деньги?") {
		t.Fatalf("реквизиты: %s", got)
	}
	e.text(t, userTg, "Карта\u202e 1234")
	if got := plain(e.api.take()); !strings.Contains(got, "E5095") || !strings.Contains(got, "→ ref]") {
		t.Fatalf("невидимый знак принят: %s", got)
	}
	e.text(t, userTg, "<b>Карта</b> 0000 0000 0000 1234")
	confirm := e.api.take()
	golden(t, "withdraw_confirm", confirm)
	if got := plain(confirm); strings.Contains(got, "<b>Карта</b>") {
		t.Fatalf("разметка реквизитов не экранирована: %s", got)
	}
	if b := e.balance(t); b != 150000 {
		t.Fatalf("до отправки списано: %d", b)
	}
	e.press(t, userTg, 7, "wdok")
	if got := plain(e.api.take()); !strings.Contains(got, "Заявка №1 на 1 000,50 ₽ отправлена") {
		t.Fatalf("отправка: %s", got)
	}
	e.press(t, userTg, 7, "wdok")
	got := plain(e.api.take())
	if !strings.Contains(got, "ждёт решения") || !strings.Contains(got, "[Отменить заявку → wdc:1]") || strings.Contains(got, "→ wd]") {
		t.Fatalf("второе нажатие: %s", got)
	}
	if b := e.balance(t); b != 150000-100050 {
		t.Fatalf("после заявки баланс %d", b)
	}
	e.press(t, userTg, 7, "wdc:1")
	if got := plain(e.api.take()); !strings.Contains(got, "Заявка отменена, 1 000,50 ₽ вернулись на баланс") {
		t.Fatalf("отмена: %s", got)
	}
	if b := e.balance(t); b != 150000 {
		t.Fatalf("после отмены баланс %d", b)
	}
	e.press(t, userTg, 7, "ref")
	if got := plain(e.api.take()); !strings.Contains(got, "Заявки на вывод") || !strings.Contains(got, "отменена") {
		t.Fatalf("история: %s", got)
	}
}

// Владелец взял заявку в выплату: «Отменить заявку» отвечает окном с отказом и кодом, сумма остаётся списанной.
func TestWithdrawCancelTaken(t *testing.T) {
	e, u := withdrawBotEnv(t)
	ctx := context.Background()
	w, err := e.c.RequestWithdraw(ctx, u.ID, 100000, "Карта 0000 0000 0000 1234", coretest.Key())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.TakeWithdraw(ctx, e.c.ConsoleActor(), w.ID); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 7, "wdc:"+strconv.FormatInt(w.ID, 10))
	got := plain(e.api.take())
	if !strings.Contains(got, "alert") || !strings.Contains(got, "Заявку уже выплачивают, отменить её нельзя") || !strings.Contains(got, "E5096") {
		t.Fatalf("отмена взятой заявки: %s", got)
	}
	if b := e.balance(t); b != 50000 {
		t.Fatalf("после отказа в отмене баланс %d", b)
	}
}

// Вывод выключен: в «Друзьях» ни строки, ни кнопки, старая кнопка «Вывести» отвечает ошибкой. Выводить меньше
// порога: вместо кнопки строка о пороге.
func TestWithdrawOffAndLow(t *testing.T) {
	e, _ := withdrawBotEnv(t)
	e.set(t, "ref.withdraw_min", "200000")
	e.press(t, userTg, 5, "ref")
	if got := plain(e.api.take()); !strings.Contains(got, "Вывести деньги за друзей можно от 2 000 ₽") || strings.Contains(got, "→ wd]") {
		t.Fatalf("меньше порога: %s", got)
	}
	e.set(t, "ref.withdraw", "false")
	e.press(t, userTg, 5, "ref")
	if got := plain(e.api.take()); strings.Contains(got, "Можно вывести") {
		t.Fatalf("вывод выключен: %s", got)
	}
	e.press(t, userTg, 5, "wd")
	if got := plain(e.api.take()); !strings.Contains(got, "E5090") {
		t.Fatalf("старая кнопка: %s", got)
	}
}

// Бонус на удержании: «Можно вывести» 0, строка «Станет доступно позже» с суммой и датой, кнопки «Вывести» нет.
func TestWithdrawHoldRow(t *testing.T) {
	e, u := withdrawBotEnv(t)
	e.set(t, "ref.withdraw_hold_days", "14")
	e.press(t, userTg, 5, "ref")
	got := noRefCode(e.api.take(), u.RefCode)
	golden(t, "ref_withdraw_hold", got)
	if p := plain(got); strings.Contains(p, "→ wd]") {
		t.Fatalf("кнопка вывода при удержании: %s", p)
	}
}

func TestParseRub(t *testing.T) {
	for in, want := range map[string]int64{"500": 50000, " 500 ": 50000, "500,5": 50050, "500.05": 50005, "0,01": 1, "10000000": 1_000_000_000} {
		if got, ok := parseRub(in); !ok || got != want {
			t.Errorf("%q: %d %v, ждали %d", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "0", "0,00", "abc", "5 00", "+5", "-5", "5,", ",5", "5,555", "1e3", "10000001", "５００", "5..0"} {
		if got, ok := parseRub(in); ok {
			t.Errorf("%q принято: %d", in, got)
		}
	}
}

// Сумма абонента: принятое всегда от копейки до предела, и та же сумма, записанная рублями, читается так же.
func FuzzParseRub(f *testing.F) {
	for _, s := range []string{"500", "500,5", "0.01", "1e9", "-1", "٥٠٠", "9999999999999999999", " 7 "} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		kop, ok := parseRub(s)
		if !ok {
			return
		}
		if kop < 1 || kop > maxWithdrawRub*100+99 {
			t.Fatalf("%q дало %d", s, kop)
		}
		written := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) || r == '₽' {
				return -1
			}
			return r
		}, money(kop))
		again, ok := parseRub(written)
		if !ok || again != kop {
			t.Fatalf("%q: %d, обратно %d %v", s, kop, again, ok)
		}
	})
}
