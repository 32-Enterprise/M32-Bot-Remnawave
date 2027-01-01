package api

import (
	"bytes"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const fixedGiftCode = "aaaaaaaaaaaaaaaaaaaaaaaaaa"

// giftBody это покупка подарка на 30 дней по цене срока, которую видит абонент.
func giftBody(tr core.Tariff, extra string) string {
	price := int64(0)
	for _, p := range tr.Periods {
		if p.Days == 30 {
			price = p.Price
		}
	}
	return `{"tariff_id":` + strconv.FormatInt(tr.ID, 10) + `,"days":30,"price":` + strconv.FormatInt(price, 10) + extra + `}`
}

// Цена изменилась между экраном и нажатием: подарок отвечает E3016, ничего не списано и подарка нет.
func TestGiftBuyPriceChanged(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 30000)
	for name, price := range map[string]string{"другая цена": "19900", "без цены": "0"} {
		rec := e.as(tok, "POST", "/api/app/gift/buy", `{"tariff_id":`+strconv.FormatInt(tr.ID, 10)+`,"days":30,"price":`+price+`}`)
		want, code := 409, "E3016"
		if price == "0" {
			want, code = 400, "E1003"
		}
		if rec.Code != want || !strings.Contains(rec.Body.String(), code) {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	u, _ := e.c.UserByTg(t.Context(), 21)
	gifts, _ := e.c.MyGifts(t.Context(), u.ID)
	if u.Balance != 30000 || len(gifts) != 0 {
		t.Fatalf("списано при другой цене: баланс %d, подарков %d", u.Balance, len(gifts))
	}
}

func TestGiftBuyAndList(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 30000)

	rec := e.as(tok, "POST", "/api/app/gift/buy", giftBody(tr, ""))
	if rec.Code != 200 {
		t.Fatalf("покупка подарка: %d %s", rec.Code, rec.Body)
	}
	var out GiftBuyResponse
	decode(t, rec, &out)
	if len(out.Code) != 26 || out.Link != "https://t.me/worker_bot?start=g_"+out.Code || out.Replayed {
		t.Fatalf("ответ: %+v", out)
	}
	// Код случайный: в эталон он идёт с постоянным значением.
	golden(t, "gift_buy", bytes.ReplaceAll(rec.Body.Bytes(), []byte(out.Code), []byte(fixedGiftCode)))
	if u, _ := e.c.UserByTg(t.Context(), 21); u.Balance != 5000 {
		t.Fatalf("баланс %d", u.Balance)
	}

	rec = e.as(tok, "GET", "/api/app/gifts", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), out.Code) {
		t.Fatalf("список подарков: %d %s", rec.Code, rec.Body)
	}
	golden(t, "gifts", rec.Body.Bytes())
}

func TestGiftBuyReplayAndShort(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 10000)
	rec := e.as(tok, "POST", "/api/app/gift/buy", giftBody(tr, `,"key":"gift-key-0000000001"`))
	if rec.Code != 402 {
		t.Fatalf("не хватает денег: %d %s", rec.Code, rec.Body)
	}
	golden(t, "gift_need_money", rec.Body.Bytes())
	e.topup(21, 20000)
	first := e.as(tok, "POST", "/api/app/gift/buy", giftBody(tr, `,"key":"gift-key-0000000001"`))
	again := e.as(tok, "POST", "/api/app/gift/buy", giftBody(tr, `,"key":"gift-key-0000000001"`))
	var a, b GiftBuyResponse
	decode(t, first, &a)
	decode(t, again, &b)
	if first.Code != 200 || again.Code != 200 || a.Code == "" || !b.Replayed || b.Code != a.Code || b.Link != a.Link {
		t.Fatalf("повтор: %d %+v / %d %+v", first.Code, a, again.Code, b)
	}
	if u, _ := e.c.UserByTg(t.Context(), 21); u.Balance != 5000 {
		t.Fatalf("списано дважды: %d", u.Balance)
	}
}

func TestGiftBuyBodyChecks(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(21)
	for name, body := range map[string]string{
		"лишнее поле": `{"tariff_id":1,"days":30,"user_id":5}`,
		"пусто":       `{}`,
		"минус":       `{"tariff_id":1,"days":-5}`,
		"без ключа":   `{"tariff_id":1,"days":30,"key":"x"}`,
	} {
		if rec := e.as(tok, "POST", "/api/app/gift/buy", body); rec.Code != 400 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

func TestGiftClaim(t *testing.T) {
	e := newAppEnv(t)
	buyer, friend := e.login(21), e.login(22)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 60000)
	var out GiftBuyResponse
	decode(t, e.as(buyer, "POST", "/api/app/gift/buy", giftBody(tr, "")), &out)

	// Ссылку из сообщения можно вставить целиком.
	rec := e.as(friend, "POST", "/api/app/gift/claim", `{"code":"  `+out.Link+" "+`"}`)
	if rec.Code != 200 {
		t.Fatalf("получение: %d %s", rec.Code, rec.Body)
	}
	var got GiftClaimResponse
	decode(t, rec, &got)
	if got.Tariff != "Месяц" || got.Days != 30 || got.Queued || got.Sub.State != "active" || !got.Sub.ExpiresAt.Equal(t0.Add(30*24*time.Hour)) {
		t.Fatalf("итог: %+v", got)
	}
	golden(t, "gift_claim", rec.Body.Bytes())
	// Второй раз: отказ, дни не добавлены.
	var bad ErrorBody
	rec = e.as(friend, "POST", "/api/app/gift/claim", `{"code":"`+out.Code+`"}`)
	decode(t, rec, &bad)
	if rec.Code != 409 || bad.Code != "E5071" {
		t.Fatalf("второй раз: %d %+v", rec.Code, bad)
	}
	golden(t, "gift_claimed_error", rec.Body.Bytes())
	// Своё: отказ.
	rec = e.as(buyer, "POST", "/api/app/gift/claim", `{"code":"`+out.Code+`"}`)
	decode(t, rec, &bad)
	if rec.Code != 409 || bad.Code != "E5071" { // уже получен, а значит и тут отказ
		t.Fatalf("после получения: %d %+v", rec.Code, bad)
	}
}

func TestGiftClaimOwnAndGarbage(t *testing.T) {
	e := newAppEnv(t)
	buyer := e.login(21)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 60000)
	var out GiftBuyResponse
	decode(t, e.as(buyer, "POST", "/api/app/gift/buy", giftBody(tr, "")), &out)
	var bad ErrorBody
	rec := e.as(buyer, "POST", "/api/app/gift/claim", `{"code":"`+out.Code+`"}`)
	decode(t, rec, &bad)
	if rec.Code != 409 || bad.Code != "E5073" {
		t.Fatalf("свой подарок: %d %+v", rec.Code, bad)
	}
	for _, code := range []string{"", "мусор", strings.Repeat("a", 300)} {
		rec = e.as(buyer, "POST", "/api/app/gift/claim", `{"code":"`+code+`"}`)
		decode(t, rec, &bad)
		if rec.Code != 404 && rec.Code != 429 {
			t.Errorf("код %.10q: %d %+v", code, rec.Code, bad)
		}
	}
}

func TestGiftShowAndCancel(t *testing.T) {
	e := newAppEnv(t)
	buyer, friend := e.login(21), e.login(22)
	tr := e.tariff("Месяц", 25000, 3, 100)
	e.topup(21, 60000)
	var out GiftBuyResponse
	decode(t, e.as(buyer, "POST", "/api/app/gift/buy", giftBody(tr, "")), &out)
	var list GiftsResponse
	decode(t, e.as(buyer, "GET", "/api/app/gifts", ""), &list)
	if len(list.Gifts) != 1 || list.Gifts[0].ID == 0 {
		t.Fatalf("список: %+v", list)
	}
	id := strconv.FormatInt(list.Gifts[0].ID, 10)

	// Ссылку можно показать заново.
	var shown GiftBuyResponse
	rec := e.as(buyer, "POST", "/api/app/gift/show", `{"id":`+id+`}`)
	decode(t, rec, &shown)
	if rec.Code != 200 || shown.Code != out.Code || shown.Link != out.Link {
		t.Fatalf("показ: %d %+v", rec.Code, shown)
	}
	// Чужому подарок не виден и не возвращается.
	if rec = e.as(friend, "POST", "/api/app/gift/show", `{"id":`+id+`}`); rec.Code != 404 {
		t.Errorf("чужой показ: %d", rec.Code)
	}
	if rec = e.as(friend, "POST", "/api/app/gift/cancel", `{"id":`+id+`}`); rec.Code != 404 {
		t.Errorf("чужой возврат: %d", rec.Code)
	}
	// Возврат: деньги на баланс, ссылка мертва.
	rec = e.as(buyer, "POST", "/api/app/gift/cancel", `{"id":`+id+`}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"refunded":25000`) {
		t.Fatalf("возврат: %d %s", rec.Code, rec.Body)
	}
	if u, _ := e.c.UserByTg(t.Context(), 21); u.Balance != 60000 {
		t.Fatalf("баланс %d", u.Balance)
	}
	var bad ErrorBody
	rec = e.as(friend, "POST", "/api/app/gift/claim", `{"code":"`+out.Code+`"}`)
	decode(t, rec, &bad)
	if rec.Code != 410 || bad.Code != "E5072" {
		t.Fatalf("получение возвращённого: %d %+v", rec.Code, bad)
	}
	// Покупателю отвечают про его деньги, а не текстом для получателя.
	rec = e.as(buyer, "POST", "/api/app/gift/show", `{"id":`+id+`}`)
	decode(t, rec, &bad)
	if rec.Code != 410 || bad.Code != "E5077" || bad.Text != "ru:err.gift_back" {
		t.Errorf("показ возвращённого: %d %+v", rec.Code, bad)
	}
}

// Предел по адресу считает сеть /64 одним клиентом: смена адреса внутри неё предел не обходит.
func TestGiftClaimIPv6Network(t *testing.T) {
	e := newAppEnv(t)
	var toks []string
	for i := range 4 {
		toks = append(toks, e.login(int64(30+i)))
	}
	claim := func(tok, addr string) int {
		r := httptest.NewRequest("POST", "/api/app/gift/claim", strings.NewReader(`{"code":"aaaaaaaaaaaaaaaaaaaaaaaaaa"}`))
		asPage(r)
		r.RemoteAddr = addr
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		e.s.ServeHTTP(rec, r)
		return rec.Code
	}
	// Тридцать неверных попыток четырёх абонентов с разных адресов одной сети.
	n := 0
	for _, tok := range toks[:3] {
		for range 10 {
			n++
			if got := claim(tok, "[2001:db8:1:2::"+strconv.Itoa(n)+"]:5555"); got != 404 {
				t.Fatalf("попытка %d: %d", n, got)
			}
			e.clock.Add(200 * time.Millisecond) // не упираться в частоту запросов сессии
		}
	}
	if got := claim(toks[3], "[2001:db8:1:2::ffff]:5555"); got != 429 {
		t.Fatalf("тот же /64: %d", got)
	}
	// Другая сеть /64 не задета.
	if got := claim(toks[3], "[2001:db8:1:3::1]:5555"); got != 404 {
		t.Fatalf("другая сеть: %d", got)
	}
}
