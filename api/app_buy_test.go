package api

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestTrial(t *testing.T) {
	e := newAppEnv(t)
	if err := e.cfg.Set("trial.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	tok := e.login(21)
	rec := e.as(tok, "POST", "/api/app/trial", "{}")
	if rec.Code != 200 {
		t.Fatalf("пробный: %d %s", rec.Code, rec.Body)
	}
	golden(t, "trial", rec.Body.Bytes())
	var bad ErrorBody
	rec = e.as(tok, "POST", "/api/app/trial", "{}")
	decode(t, rec, &bad)
	if rec.Code != 409 || bad.Code != "E3005" {
		t.Fatalf("второй пробный: %d %+v", rec.Code, bad)
	}
}

func TestTariffs(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	e.tariff("Месяц", 25000, 3, 100)
	hidden := e.tariff("Старый", 100, 1, 0)
	hidden.Active = false
	if _, err := e.c.SaveTariff(t.Context(), e.c.ConsoleActor(), hidden); err != nil {
		t.Fatal(err)
	}
	rec := e.as(tok, "GET", "/api/app/tariffs", "")
	if rec.Code != 200 {
		t.Fatalf("тарифы: %d %s", rec.Code, rec.Body)
	}
	golden(t, "tariffs", rec.Body.Bytes())
}

// Цену за месяц и выгоду срока считает ядро: API отдаёт их у каждого срока, вид кабинета только показывает.
func TestTariffsPerMonthAndSaving(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	tr.Periods = []core.Period{{Days: 365, Price: 199000}, {Days: 30, Price: 25000}, {Days: 90, Price: 60000}}
	if _, err := e.c.SaveTariff(t.Context(), e.c.ConsoleActor(), tr); err != nil {
		t.Fatal(err)
	}
	var out TariffsResponse
	decode(t, e.as(tok, "GET", "/api/app/tariffs", ""), &out)
	got := map[int][2]int64{}
	for _, p := range out.Tariffs[0].Periods {
		got[p.Days] = [2]int64{p.PerMonth, int64(p.Saving)}
	}
	want := map[int][2]int64{30: {25000, 0}, 90: {20000, 20}, 365: {16400, 35}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("цена за месяц и выгода: %v, ждали %v", got, want)
	}
}

func TestTariffsEmpty(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	var out TariffsResponse
	decode(t, e.as(tok, "GET", "/api/app/tariffs", ""), &out)
	if out.Tariffs == nil {
		t.Fatal("пустой список отдан как null")
	}
}

func TestQuote(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	body := `{"tariff_id":` + strconv.FormatInt(tr.ID, 10) + `,"days":30}`
	rec := e.as(tok, "POST", "/api/app/quote", body)
	if rec.Code != 200 {
		t.Fatalf("расчёт: %d %s", rec.Code, rec.Body)
	}
	golden(t, "quote_short", rec.Body.Bytes())
	e.topup(21, 40000)
	golden(t, "quote_enough", e.as(tok, "POST", "/api/app/quote", body).Body.Bytes())
	if rec := e.as(tok, "POST", "/api/app/quote", `{"tariff_id":999,"days":30}`); rec.Code != 404 {
		t.Fatalf("неизвестный тариф: %d", rec.Code)
	}
	if rec := e.as(tok, "POST", "/api/app/quote", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":31}`); rec.Code != 409 {
		t.Fatalf("срока нет: %d", rec.Code)
	}
}

func TestBuyWithoutMoney(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 10000)
	rec := e.as(tok, "POST", "/api/app/buy", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":30,"price":25000}`)
	if rec.Code != 402 {
		t.Fatalf("статус %d", rec.Code)
	}
	golden(t, "buy_need_money", rec.Body.Bytes())
	u, _ := e.c.UserByTg(t.Context(), 21)
	if u.Balance != 10000 {
		t.Fatalf("деньги ушли: %d", u.Balance)
	}
	// Корзина запомнена: после оплаты недостачи подписка выдаётся сама.
	e.pay(21, 15000)
	u, _ = e.c.UserByTg(t.Context(), 21)
	if sub, err := e.c.Sub(t.Context(), u.ID); err != nil || sub.TariffID != tr.ID {
		t.Fatalf("корзина не сработала: %+v %v", sub, err)
	}
}

func TestBuy(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 60000)
	rec := e.as(tok, "POST", "/api/app/buy", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":30,"price":25000}`)
	if rec.Code != 200 {
		t.Fatalf("покупка: %d %s", rec.Code, rec.Body)
	}
	golden(t, "buy", rec.Body.Bytes())
	// Продление: срок растёт от конца подписки.
	rec = e.as(tok, "POST", "/api/app/buy", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":30,"price":25000}`)
	var out BuyResponse
	decode(t, rec, &out)
	if rec.Code != 200 || !out.Sub.ExpiresAt.Equal(t0.Add(60*24*time.Hour)) {
		t.Fatalf("продление: %d %+v", rec.Code, out.Sub)
	}
}

func TestBuyBodyChecks(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	for name, body := range map[string]string{
		"лишнее поле": `{"tariff_id":1,"days":30,"user_id":5}`,
		"пусто":       `{}`,
		"минус":       `{"tariff_id":1,"days":-5}`,
		"не JSON":     `tariff`,
	} {
		if rec := e.as(tok, "POST", "/api/app/buy", body); rec.Code != 400 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

// Цена изменилась между расчётом и нажатием: покупка отвечает E3016 и ничего не списывает.
func TestBuyPriceChanged(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 60000)
	rec := e.as(tok, "POST", "/api/app/buy", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":30,"price":20000}`)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "E3016") {
		t.Fatalf("другая цена: %d %s", rec.Code, rec.Body)
	}
	u, _ := e.c.UserByTg(t.Context(), 21)
	if u.Balance != 60000 {
		t.Fatalf("списано при другой цене: %d", u.Balance)
	}
}

// «Продлить» в кабинете: в тарифах абонента есть его скрытый тариф, расчёт по нему идёт по его цене. Подарок
// выбирают из продаваемых тарифов, другой абонент скрытого тарифа тоже не видит.
func TestTariffsOwnHidden(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	old := e.tariff("Старый", 15000, 3, 100)
	e.tariff("Новый", 25000, 3, 100)
	e.bought(21, old)
	old.Active = false
	if _, err := e.c.SaveTariff(t.Context(), e.c.ConsoleActor(), old); err != nil {
		t.Fatal(err)
	}
	names := func(tok, path string) string {
		var out TariffsResponse
		decode(t, e.as(tok, "GET", path, ""), &out)
		var list []string
		for _, x := range out.Tariffs {
			list = append(list, x.Name)
		}
		return strings.Join(list, ",")
	}
	if got := names(tok, "/api/app/tariffs"); got != "Старый,Новый" {
		t.Fatalf("тарифы абонента: %s", got)
	}
	var q QuoteResponse
	rec := e.as(tok, "POST", "/api/app/quote", `{"tariff_id":`+strconv.FormatInt(old.ID, 10)+`,"days":30}`)
	decode(t, rec, &q)
	if rec.Code != 200 || q.Price != 15000 {
		t.Fatalf("расчёт своего скрытого тарифа: %d %+v", rec.Code, q)
	}
	if got := names(tok, "/api/app/gift/tariffs"); got != "Новый" {
		t.Fatalf("тарифы для подарка: %s", got)
	}
	if got := names(e.login(22), "/api/app/tariffs"); got != "Новый" {
		t.Fatalf("тарифы другого абонента: %s", got)
	}
}

// Срок, который есть у тарифа, кабинет считает и продаёт при любой длине, как бот: предел срока держит ядро
// при сохранении тарифа.
func TestQuoteLongPeriod(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Навсегда", 15000, 3, 100)
	tr.Periods = append(tr.Periods, core.Period{Days: 9999, Price: 500000})
	if err := e.db2().Tx(t.Context(), func(tx core.Tx) error {
		_, err := tx.SaveTariff(tr)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	choice := `{"tariff_id":` + strconv.FormatInt(tr.ID, 10) + `,"days":9999`
	var q QuoteResponse
	rec := e.as(tok, "POST", "/api/app/quote", choice+`}`)
	decode(t, rec, &q)
	if rec.Code != 200 || q.Price != 500000 {
		t.Fatalf("расчёт срока 9999 дней: %d %s", rec.Code, rec.Body)
	}
	e.topup(21, 500000)
	var b BuyResponse
	rec = e.as(tok, "POST", "/api/app/buy", choice+`,"price":500000}`)
	decode(t, rec, &b)
	if rec.Code != 200 || !b.Sub.ExpiresAt.Equal(t0.Add(9999*24*time.Hour)) {
		t.Fatalf("покупка срока 9999 дней: %d %s", rec.Code, rec.Body)
	}
}
