package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/tg"
)

// pressAs нажимает кнопку с заданным id нажатия: так Telegram повторяет то же нажатие после перезапуска бота.
func (e *env) pressAs(t *testing.T, cbID string, msg int, data string) {
	t.Helper()
	e.next()
	q := &tg.CallbackQuery{ID: cbID, From: tg.User{ID: userTg, FirstName: "Иван", LanguageCode: "ru"},
		Message: &tg.Message{MessageID: msg, Chat: tg.Chat{ID: userTg, Type: "private"}}, Data: data}
	if err := e.b.handle(context.Background(), tg.Update{UpdateID: e.upd, CallbackQuery: q}); err != nil {
		t.Fatal(err)
	}
}

// restart собирает бота заново на том же ядре: память о нажатиях пропадает, как при перезапуске.
func (e *env) restart() {
	e.b = New(Options{Core: e.c, Texts: e.tx, API: e.api, Config: e.cfg, Now: e.clock.Now,
		Name: "workerbot", URL: "https://vpn.example", Owner: owner, DLKey: []byte(strings.Repeat("d", 32))})
	e.notify.b = e.b
}

// Повтор того же нажатия «Оплатить» после перезапуска бота не покупает второй раз: ключ повтора живёт в ядре.
// Новое нажатие той же кнопки позже это новая покупка.
func TestBuyPressReplayAfterRestart(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 60000)
	ok := "bok:" + strconv.FormatInt(tr.ID, 10) + ":30:25000"
	e.pressAs(t, "cb-1", 5, ok)
	e.restart()
	e.pressAs(t, "cb-1", 5, ok)
	if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 35000 {
		t.Fatalf("повтор нажатия после перезапуска: баланс %d, ждали 35000", got.Balance)
	}
	e.clock.Add(3 * time.Minute)
	e.pressAs(t, "cb-2", 5, ok)
	if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 10000 {
		t.Fatalf("новое нажатие: баланс %d, ждали 10000", got.Balance)
	}
}

// Кнопка «Оплатить» несёт цену с экрана. Цена изменилась или кнопка старая, без цены: ничего не списано,
// экран подтверждения показан заново с текущей ценой.
func TestBuyPressPriceChecked(t *testing.T) {
	for name, data := range map[string]string{"цена изменилась": ":30:20000", "старая кнопка": ":30"} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			u := e.start(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, u.ID, 60000)
			e.press(t, userTg, 5, "bok:"+strconv.FormatInt(tr.ID, 10)+data)
			if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 60000 {
				t.Fatalf("списано: баланс %d", got.Balance)
			}
			if got := render(e.api.take()); !strings.Contains(got, "bok:"+strconv.FormatInt(tr.ID, 10)+":30:25000") {
				t.Fatalf("нет подтверждения с текущей ценой: %s", got)
			}
		})
	}
}

// editFailOnce это Telegram, у которого первая правка сообщения падает ответом 500, дальше всё как у fakeAPI.
type editFailOnce struct {
	*fakeAPI
	failed *bool
}

func (a editFailOnce) EditMessageText(ctx context.Context, p tg.EditParams) error {
	if !*a.failed {
		*a.failed = true
		return &tg.Error{Code: 500, Description: "Internal Server Error"}
	}
	return a.fakeAPI.EditMessageText(ctx, p)
}

// Покупка прошла, а экран итога Telegram не принял: итог приходит новым сообщением, а экрана ошибки с «Повторить»,
// который через 2 минуты купил бы второй раз, нет. Так у тарифа, пакета трафика и подарка.
func TestBoughtScreenFailNoRetry(t *testing.T) {
	cases := []struct {
		name, want string
		press      func(tr core.Tariff) string
		left       int64
		addon      bool
	}{
		{name: "тариф", want: "Подписка оплачена", left: 35000,
			press: func(tr core.Tariff) string { return "bok:" + strconv.FormatInt(tr.ID, 10) + ":30:25000" }},
		{name: "пакет трафика", want: "Моя подписка", left: 60000 - 25000 - 15000, addon: true,
			press: func(core.Tariff) string { return "at:10:15000" }},
		{name: "подарок", want: "Купить или продлить", left: 35000,
			press: func(tr core.Tariff) string { return "gok:" + strconv.FormatInt(tr.ID, 10) + ":30:25000" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			e.set(t, "addons.traffic", "10:15000")
			u := e.start(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, u.ID, 60000)
			if c.addon {
				if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
					t.Fatal(err)
				}
				e.sync(t)
			}
			e.api.take()
			failed := false
			e.b = New(Options{Core: e.c, Texts: e.tx, API: editFailOnce{fakeAPI: e.api, failed: &failed}, Config: e.cfg, Now: e.clock.Now,
				Name: "workerbot", URL: "https://vpn.example", Owner: owner, DLKey: []byte(strings.Repeat("d", 32))})
			e.notify.b = e.b
			press := c.press(tr)
			e.press(t, userTg, 5, press)
			if b := e.balance(t); b != c.left {
				t.Fatalf("баланс %d, ждали %d", b, c.left)
			}
			got := render(e.api.take())
			if !strings.Contains(got, c.want) {
				t.Fatalf("итога покупки нет: %s", got)
			}
			if strings.Contains(got, "E1006") || strings.Contains(got, "→ "+press+"]") {
				t.Fatalf("после покупки показана ошибка с повтором покупки: %s", got)
			}
		})
	}
}
