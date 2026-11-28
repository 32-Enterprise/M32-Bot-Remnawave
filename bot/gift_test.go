package bot

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bini69-oi/worker/core"
)

const friendTg = 2002

var giftLinkRe = regexp.MustCompile(`https://t\.me/workerbot\?start=g_([a-z2-7]{26})`)

// giftCode достаёт код из сообщения со ссылкой подарка.
func giftCode(t *testing.T, calls []call) string {
	t.Helper()
	m := giftLinkRe.FindStringSubmatch(render(calls))
	if m == nil {
		t.Fatalf("в сообщениях нет ссылки подарка: %s", render(calls))
	}
	return m[1]
}

func TestGiftBuyFlow(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	id := strconv.FormatInt(tr.ID, 10)
	e.topup(t, u.ID, 10000)

	e.press(t, userTg, 5, "gf")
	golden(t, "gift_tariffs", e.api.take())
	e.press(t, userTg, 5, "gt:"+id)
	golden(t, "gift_periods", e.api.take())
	e.press(t, userTg, 5, "gp:"+id+":30")
	golden(t, "gift_need", e.api.take())

	e.topup(t, u.ID, 20000)
	e.press(t, userTg, 5, "gp:"+id+":30")
	golden(t, "gift_confirm", e.api.take())

	// Двойной клик: подарок один, списано один раз.
	ok := "gok:" + id + ":30"
	e.press(t, userTg, 5, ok)
	e.press(t, userTg, 5, ok)
	calls := e.api.take()
	code := giftCode(t, calls)
	got := render(calls)
	if !strings.Contains(got, "Уже обрабатываем") || strings.Count(got, "start=g_") != 1 {
		t.Fatalf("двойной клик: %s", got)
	}
	if b := e.balance(t); b != 5000 {
		t.Fatalf("баланс %d, ждали 5000", b)
	}
	// Ссылка идёт отдельным сообщением, а нажатое сообщение становится меню.
	if !strings.Contains(got, "== send") || !strings.Contains(got, "Главное меню") {
		t.Fatalf("ссылка и меню: %s", got)
	}

	// Друг открывает ссылку.
	e.text(t, friendTg, "/start g_"+code)
	golden(t, "gift_claimed", e.api.take())
	friend, err := e.c.UserByTg(context.Background(), friendTg)
	if err != nil {
		t.Fatal(err)
	}
	if sub, err := e.c.Sub(context.Background(), friend.ID); err != nil || sub.TariffID != tr.ID {
		t.Fatalf("у друга нет подписки: %+v %v", sub, err)
	}
	// Покупатель получает сообщение.
	e.sync(t)
	if got := render(e.api.take()); !strings.Contains(got, "chat=1001") || !strings.Contains(got, "Ваш подарок получен") {
		t.Fatalf("покупатель не получил сообщение: %s", got)
	}
	// Вторая попытка по той же ссылке.
	e.text(t, friendTg, "/start g_"+code)
	if got := render(e.api.take()); !strings.Contains(got, "Подарок уже получен (E5071)") {
		t.Fatalf("повторное открытие: %s", got)
	}
}

func TestGiftOwnAndGarbageLink(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	e.press(t, userTg, 5, "gok:"+strconv.FormatInt(tr.ID, 10)+":30")
	code := giftCode(t, e.api.take())
	e.text(t, userTg, "/start g_"+code)
	if got := render(e.api.take()); !strings.Contains(got, "(E5073)") || !strings.Contains(got, "Главное меню") {
		t.Fatalf("свой подарок: %s", got)
	}
	e.text(t, friendTg, "/start g_aaaaaaaaaaaaaaaaaaaaaaaaaa")
	if got := render(e.api.take()); !strings.Contains(got, "(E5070)") {
		t.Fatalf("чужой код: %s", got)
	}
}

func TestGiftOff(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "gifts.enabled", "false")
	e.press(t, userTg, 5, "gf")
	if got := render(e.api.take()); !strings.Contains(got, "(E5074)") {
		t.Fatalf("подарки выключены: %s", got)
	}
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "→ gf") {
		t.Fatalf("кнопка подарка при выключенных подарках: %s", got)
	}
}

func TestGiftMineShowAndBack(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 30000)
	e.press(t, userTg, 5, "gl")
	if got := render(e.api.take()); !strings.Contains(got, "нет") {
		t.Fatalf("пустой список: %s", got)
	}
	e.press(t, userTg, 5, "gok:"+strconv.FormatInt(tr.ID, 10)+":30")
	code := giftCode(t, e.api.take())
	e.press(t, userTg, 5, "gl")
	golden(t, "gift_mine", e.api.take())

	e.press(t, userTg, 5, "gs:1")
	if got := giftCode(t, e.api.take()); got != code {
		t.Fatalf("ссылка заново другая: %s и %s", got, code)
	}
	e.press(t, userTg, 5, "gr:1")
	got := render(e.api.take())
	if !strings.Contains(got, "Подарок отменён, 250 ₽ вернулись") || !strings.Contains(got, "нет") || e.balance(t) != 30000 {
		t.Fatalf("возврат: %s, баланс %d", got, e.balance(t))
	}
	// Ссылка возвращённого подарка мертва.
	e.text(t, friendTg, "/start g_"+code)
	if got := render(e.api.take()); !strings.Contains(got, "(E5072)") {
		t.Fatalf("получение возвращённого: %s", got)
	}
	// Повторное нажатие «Вернуть» по старой кнопке денег не двигает.
	e.press(t, userTg, 5, "gr:1")
	if got := render(e.api.take()); !strings.Contains(got, "(E5072)") || e.balance(t) != 30000 {
		t.Fatalf("повторный возврат: %s, баланс %d", got, e.balance(t))
	}
}
