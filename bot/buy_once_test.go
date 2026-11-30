package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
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
