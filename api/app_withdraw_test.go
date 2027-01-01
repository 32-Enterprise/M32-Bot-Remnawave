package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

const wdDetails = "Карта 0000 0000 0000 1234"

// withdrawEnv это кабинет абонента 41 с выводом за друзей: друг 42 оплатил 1500 ₽ и купил по его ссылке, бонус
// 1500 ₽ (фиксированный бонус приходит, когда оплаты друга дошли до него), вывод от 500 ₽ без удержания (его
// проверяет свой тест).
func withdrawEnv(t *testing.T) (*appEnv, string) {
	t.Helper()
	e := newAppEnv(t)
	tok := e.login(41)
	e.setCfg(map[string]string{"ref.first_fixed": "150000", "ref.first_percent": "0", "ref.withdraw": "true", "ref.withdraw_min": "50000",
		"ref.withdraw_hold_days": "0"})
	u, _ := e.c.UserByTg(t.Context(), 41)
	friend, err := e.c.RegisterRef(t.Context(), 42, "petr", "ru", u.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.pay(42, 150000)
	if _, err := coretest.Buy(t.Context(), e.c, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	return e, tok
}

func withdrawBody(amount int64, details, key string) string {
	return `{"amount":` + strconv.FormatInt(amount, 10) + `,"details":` + strconv.Quote(details) + `,"key":"` + key + `"}`
}

// Вывод в «Друзьях» кабинета: блок есть, только когда вывод включён или осталась заявка; заявка замораживает
// сумму, повтор с тем же ключом не создаёт вторую, реквизиты в ответе маской; отмена возвращает деньги.
func TestAppWithdraw(t *testing.T) {
	e, tok := withdrawEnv(t)
	var out RefResponse
	decode(t, e.as(tok, "GET", "/api/app/ref", ""), &out)
	if w := out.Withdraw; w == nil || !w.On || w.Min != 50000 || w.Available != 150000 || w.Open != nil || len(w.History) != 0 {
		t.Fatalf("до заявки %+v", w)
	}
	for _, c := range []struct {
		name, body string
		code       int
		err        string
	}{
		{"меньше порога", withdrawBody(40000, wdDetails, "key-0000000000000001"), 400, "E5091"},
		{"больше доступного", withdrawBody(150001, wdDetails, "key-0000000000000002"), 409, "E5092"},
		{"без реквизитов", withdrawBody(100000, "  ", "key-0000000000000003"), 400, "E5095"},
		{"сумма строкой", `{"amount":"1000","details":"x","key":"key-0000000000000004"}`, 400, ""},
		{"лишнее поле", `{"amount":100000,"details":"x","key":"key-0000000000000005","user_id":1}`, 400, ""},
	} {
		rec := e.as(tok, "POST", "/api/app/withdraw", c.body)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.err) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	e.clock.Add(time.Second) // предел запросов сессии в секунду
	body := withdrawBody(100000, wdDetails, "key-0000000000000010")
	rec := e.as(tok, "POST", "/api/app/withdraw", body)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "0000 0000 1234") {
		t.Fatalf("заявка: %d %s", rec.Code, rec.Body)
	}
	u, _ := e.c.UserByTg(t.Context(), 41)
	golden(t, "ref_withdraw", []byte(strings.ReplaceAll(rec.Body.String(), u.RefCode, "REFCODE")))
	decode(t, rec, &out)
	open := out.Withdraw.Open
	if open == nil || open.Amount != 100000 || open.Details != "•••• 1234" || out.Withdraw.Available != 50000 {
		t.Fatalf("открытая заявка %+v", out.Withdraw)
	}
	decode(t, e.as(tok, "POST", "/api/app/withdraw", body), &out)
	if out.Withdraw.Open == nil || out.Withdraw.Open.ID != open.ID || len(out.Withdraw.History) != 1 {
		t.Fatalf("повтор с тем же ключом %+v", out.Withdraw)
	}
	if rec := e.as(tok, "POST", "/api/app/withdraw", withdrawBody(50000, wdDetails, "key-0000000000000011")); rec.Code != 409 ||
		!strings.Contains(rec.Body.String(), "E5093") {
		t.Fatalf("вторая открытая: %d %s", rec.Code, rec.Body)
	}
	e.clock.Add(time.Second)
	if rec := e.as(tok, "POST", "/api/app/withdraw/cancel", `{"id":999}`); rec.Code != 404 {
		t.Fatalf("чужая заявка: %d %s", rec.Code, rec.Body)
	}
	e.setCfg(map[string]string{"ref.withdraw": "false"})
	rec = e.as(tok, "POST", "/api/app/withdraw/cancel", `{"id":`+strconv.FormatInt(open.ID, 10)+`}`)
	out = RefResponse{}
	decode(t, rec, &out)
	if w := out.Withdraw; rec.Code != 200 || w != nil {
		t.Fatalf("после отмены при выключенном выводе блока нет: %+v", w)
	}
	if me, _ := e.c.UserByTg(t.Context(), 41); me.Balance != 150000 {
		t.Fatalf("баланс после отмены %d", me.Balance)
	}
}

// Бонус на удержании: к выводу пока 0, «станет доступно позже» вся сумма с датой через ref.withdraw_hold_days.
func TestAppWithdrawHold(t *testing.T) {
	e, tok := withdrawEnv(t)
	e.setCfg(map[string]string{"ref.withdraw_hold_days": "14"})
	var out RefResponse
	decode(t, e.as(tok, "GET", "/api/app/ref", ""), &out)
	w := out.Withdraw
	if w == nil || w.Available != 0 || w.Later != 150000 || w.LaterAt == nil || !w.LaterAt.Equal(e.clock.Now().Add(14*24*time.Hour)) {
		t.Fatalf("на удержании %+v", w)
	}
	e.clock.Add(14 * 24 * time.Hour)
	tok = e.login(41) // сессия за две недели истекла
	out = RefResponse{}
	decode(t, e.as(tok, "GET", "/api/app/ref", ""), &out)
	if w := out.Withdraw; w == nil || w.Available != 150000 || w.Later != 0 || w.LaterAt != nil {
		t.Fatalf("после удержания %+v", w)
	}
}

// Чужое тело заявки разбирается строго: только объект с известными полями, сумма целым числом, а реквизиты
// после разбора проходят проверку ядра или дают её код.
func FuzzWithdrawBody(f *testing.F) {
	for _, s := range []string{withdrawBody(100000, wdDetails, "key-0000000000000010"), `{}`, `{"amount":-1}`,
		`{"amount":1e99,"details":"x"}`, `{"amount":1.5}`, `{"details":"` + strings.Repeat("я", 300) + `"}`,
		"{\"details\":\"\u202e1\"}", `{"amount":1,"AMOUNT":2}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		var in WithdrawRequest
		r := httptest.NewRequest("POST", "/api/app/withdraw", bytes.NewReader(body))
		if err := Decode(httptest.NewRecorder(), r, &in); err != nil {
			if !errors.Is(err, core.ErrInvalid) && !errors.Is(err, core.ErrTooLong) {
				t.Fatalf("ошибка без кода ядра: %v", err)
			}
			return
		}
		var raw map[string]json.RawMessage
		if json.Unmarshal(body, &raw) != nil {
			t.Fatalf("принято не-объект: %q", body)
		}
		for k := range raw {
			if k != "amount" && k != "details" && k != "key" {
				t.Fatalf("принято неизвестное поле %q", k)
			}
		}
		d, err := core.CleanDetails(in.Details)
		if err != nil {
			if !errors.Is(err, core.ErrWithdrawDetails) {
				t.Fatalf("реквизиты %q: %v", in.Details, err)
			}
			return
		}
		if n := utf8.RuneCountInString(d); n < 1 || n > core.MaxDetails || d != strings.TrimSpace(d) {
			t.Fatalf("принятые реквизиты %q", d)
		}
	})
}
