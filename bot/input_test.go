package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Неверный промокод не снимает ожидание: под ошибкой «Отмена», следующий текст снова промокод, а не вопрос в поддержку.
func TestPromoInputWaitsUntilSuccess(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	if _, err := e.c.SavePromo(context.Background(), e.c.ConsoleActor(), core.Promo{Code: "BONUS7", Kind: core.PromoMoney, Value: 700, MaxUses: 1000, Active: true}); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "promo")
	golden(t, "promo_ask", e.api.take())

	e.text(t, userTg, "WRONG1")
	calls := e.api.take()
	golden(t, "promo_wrong", calls)
	if strings.Contains(render(calls), "Отправлено в поддержку") {
		t.Fatalf("неверный код ушёл в поддержку: %s", render(calls))
	}
	// Стикер или фото вместо кода: просьба прислать текстом, ожидание остаётся.
	e.text(t, userTg, "")
	if got := render(e.api.take()); !strings.Contains(got, "текстом") || !strings.Contains(got, "Отмена → m") {
		t.Fatalf("не текст при ожидании промокода: %s", got)
	}
	// Текст не по виду кода: ошибка, ожидание остаётся.
	e.text(t, userTg, strings.Repeat("я", 40))
	if got := render(e.api.take()); !strings.Contains(got, "Код E5001") {
		t.Fatalf("длинный текст вместо кода: %s", got)
	}
	e.text(t, userTg, "bonus7")
	if got := render(e.api.take()); !strings.Contains(got, "на баланс зачислено 7 ₽") {
		t.Fatalf("вторая попытка не стала промокодом: %s", got)
	}
	// После успеха ожидание снято: текст уходит в поддержку.
	e.text(t, userTg, "вопрос")
	if got := render(e.api.take()); strings.Contains(got, "E5001") {
		t.Fatalf("ожидание пережило успех: %s", got)
	}
}

// «Отмена» под ошибкой ввода снимает ожидание, как любая кнопка.
func TestPromoInputCancel(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.press(t, userTg, 5, "promo")
	e.text(t, userTg, "WRONG1")
	e.press(t, userTg, 102, "m")
	e.api.take()
	e.text(t, userTg, "WRONG2")
	if got := render(e.api.take()); strings.Contains(got, "E5001") {
		t.Fatalf("после «Отмены» текст принят за промокод: %s", got)
	}
}
