package bot

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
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
	ok := "gok:" + id + ":30:25000"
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
	if !strings.Contains(got, "== send") || !menuShown(got) {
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
	if got := render(e.api.take()); !strings.Contains(got, "chat=1001") || !strings.Contains(got, "Друг получил ваш подарок") {
		t.Fatalf("покупатель не получил сообщение: %s", got)
	}
	// Вторая попытка по той же ссылке.
	e.text(t, friendTg, "/start g_"+code)
	if got := render(e.api.take()); !strings.Contains(got, "Код E5071") {
		t.Fatalf("повторное открытие: %s", got)
	}
}

// Кнопка «Подарить» несёт цену с экрана. Цена изменилась или кнопка старая, без цены: ничего не списано,
// подтверждение показано заново с текущей ценой.
func TestGiftPressPriceChecked(t *testing.T) {
	for name, tail := range map[string]string{"цена изменилась": ":30:19900", "старая кнопка": ":30"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			u := e.start(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, u.ID, 30000)
			id := strconv.FormatInt(tr.ID, 10)
			e.press(t, userTg, 5, "gok:"+id+tail)
			got := render(e.api.take())
			if !strings.Contains(got, "gok:"+id+":30:25000") || strings.Contains(got, "start=g_") || e.balance(t) != 30000 {
				t.Fatalf("баланс %d, экран: %s", e.balance(t), got)
			}
			if changed := tail != ":30"; strings.Contains(got, "E3016") != changed {
				t.Fatalf("сообщение о новой цене: %s", got)
			}
			if gifts, _ := e.c.MyGifts(context.Background(), u.ID); len(gifts) != 0 {
				t.Fatalf("подарок куплен: %+v", gifts)
			}
		})
	}
}

func TestGiftOwnAndGarbageLink(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	e.press(t, userTg, 5, "gok:"+strconv.FormatInt(tr.ID, 10)+":30:100")
	code := giftCode(t, e.api.take())
	e.text(t, userTg, "/start g_"+code)
	if got := render(e.api.take()); !strings.Contains(got, "Код E5073") || !strings.Contains(got, "→ m]") {
		t.Fatalf("свой подарок: %s", got)
	}
	e.text(t, friendTg, "/start g_aaaaaaaaaaaaaaaaaaaaaaaaaa")
	if got := render(e.api.take()); !strings.Contains(got, "Код E5070") {
		t.Fatalf("чужой код: %s", got)
	}
}

func TestGiftOff(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "gifts.enabled", "false")
	e.press(t, userTg, 5, "gf")
	if got := render(e.api.take()); !strings.Contains(got, "Код E5074") {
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
	e.press(t, userTg, 5, "gok:"+strconv.FormatInt(tr.ID, 10)+":30:25000")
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
	if got := render(e.api.take()); !strings.Contains(got, "E5072") {
		t.Fatalf("получение возвращённого: %s", got)
	}
	// Повторное нажатие «Вернуть» по старой кнопке денег не двигает и говорит покупателю, что деньги уже на балансе.
	e.press(t, userTg, 5, "gr:1")
	if got := render(e.api.take()); !strings.Contains(got, "Подарок уже вернулся, его цена на балансе") ||
		!strings.Contains(got, "E5077") || e.balance(t) != 30000 {
		t.Fatalf("повторный возврат: %s, баланс %d", got, e.balance(t))
	}
}

// giftPlanQueued это друг с подпиской на «Месяц», у которого подарок «Год» встал ждущей сменой. Отдаёт дарившего
// и тариф «Месяц».
func giftPlanQueued(t *testing.T, e *env) (core.User, core.Tariff) {
	t.Helper()
	u := e.start(t)
	a := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	b := e.tariff(t, "Год", core.Period{Days: 365, Price: 1000})
	e.topup(t, u.ID, 10000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, a.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	friend, _ := e.c.Register(context.Background(), friendTg, "friend", "ru")
	if _, err := coretest.Adjust(context.Background(), e.c, friend.ID, 10000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(context.Background(), e.c, friend.ID, a.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	gift, err := e.c.BuyGift(context.Background(), u.ID, b.ID, 365, 1000, "gift-key-0000000002")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(context.Background(), friend.ID, gift.Code); err != nil {
		t.Fatal(err)
	}
	e.api.take()
	return u, a
}

// У подарочной смены тарифа в подписке свой текст и нет кнопки отмены.
func TestSubGiftPlanHasNoCancel(t *testing.T) {
	e := newEnv(t)
	giftPlanQueued(t, e)
	e.press(t, friendTg, 7, "sub")
	got := render(e.api.take())
	if !strings.Contains(got, "Тариф Год включится") || !strings.Contains(got, "это подарок") || strings.Contains(got, "→ pcan") {
		t.Fatalf("экран подписки: %s", got)
	}
}

// Пока ждёт подарочная смена, второй подарок другого тарифа и покупка получают текст, когда подарок включится,
// без совета отменить смену: отменить её нельзя. Нажатие кнопки получает тот же текст окном.
func TestGiftPlanWaitText(t *testing.T) {
	e := newEnv(t)
	u, month := giftPlanQueued(t, e)
	other := e.tariff(t, "Макс", core.Period{Days: 30, Price: 500})
	gift, err := e.c.BuyGift(context.Background(), u.ID, other.ID, 30, 500, "gift-key-0000000003")
	if err != nil {
		t.Fatal(err)
	}
	e.api.take()
	e.text(t, friendTg, "/start g_"+gift.Code)
	golden(t, "gift_plan_wait", e.api.take())
	e.press(t, friendTg, 7, "bp:"+strconv.FormatInt(month.ID, 10)+":30")
	calls := e.api.take()
	if len(calls) != 1 || calls[0].method != "answer" || !calls[0].alert ||
		!strings.Contains(calls[0].text, "Подарок «Год» включится") || strings.Contains(calls[0].text, "Отменить") {
		t.Fatalf("покупка при подарочной смене: %s", render(calls))
	}
}

// Новый абонент открывает ссылку подарка при включённой оферте: бот показывает согласие, код подарка
// ждёт согласия и сразу после него подарок получен.
func TestGiftLinkWaitsForLegal(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.step = 10 * time.Second
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	gift, err := e.c.BuyGift(ctx, u.ID, tr.ID, 30, 100, "gift-key-0000000003")
	if err != nil {
		t.Fatal(err)
	}
	e.set(t, "legal.offer_url", "https://example.com/offer", "legal.version", "2026-12")
	e.api.take()

	e.text(t, friendTg, "/start g_"+gift.Code)
	calls := e.api.take()
	last := calls[len(calls)-1]
	if !strings.Contains(last.text, "Оферта") || !strings.Contains(buttons(last), "tos:2026-12") {
		t.Fatalf("последним должен остаться экран согласия: %s", render(calls))
	}
	friend, err := e.c.UserByTg(ctx, friendTg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Sub(ctx, friend.ID); err == nil {
		t.Fatal("подарок получен до согласия")
	}
	e.press(t, friendTg, last.msg, "tos:2026-12")
	if got := render(e.api.take()); !strings.Contains(got, "Подарок получен") {
		t.Fatalf("после согласия нет подарка: %s", got)
	}
	if sub, err := e.c.Sub(ctx, friend.ID); err != nil || sub.TariffID != tr.ID {
		t.Fatalf("подарок после согласия не получен: %+v %v", sub, err)
	}
}
