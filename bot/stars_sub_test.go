package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Пока идёт автоплатёж звёздами на «Месяц», второй на тот же тариф не оформляется: кнопки нет, старая кнопка отвечает
// ошибкой без ссылки на оплату, а старый счёт Telegram не оплатит (ответ на pre_checkout_query «нет»).
func TestStarsSubTwiceSameTariff(t *testing.T) {
	e := payEnv(t)
	e.set(t, "stars.subscription", "true")
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
	id := strconv.FormatInt(month.ID, 10)
	e.paid(t, userTg, &tg.SuccessfulPayment{Currency: "XTR", TotalAmount: 200, InvoicePayload: "s:" + id,
		TelegramPaymentChargeID: "rc-1", IsRecurring: true, IsFirstRecurring: true}, nil)
	e.api.take()
	e.press(t, userTg, 5, "bt:"+id)
	if strings.Contains(render(e.api.take()), "ss:"+id) {
		t.Fatal("кнопка второго автоплатежа звёздами на тот же тариф")
	}
	e.press(t, userTg, 5, "ss:"+id)
	if got := render(e.api.take()); strings.Contains(got, "XTR s:"+id) || !strings.Contains(got, "E3077") || !strings.Contains(got, "→ rec") {
		t.Fatalf("старая кнопка: %s", got)
	}
	if got := e.precheckout(t, userTg, "XTR", "s:"+id, 200); !strings.HasPrefix(got, "ok=false") {
		t.Fatalf("старый счёт: %s", got)
	}
	u, _ := e.c.UserByTg(context.Background(), userTg)
	if subs, err := e.c.LiveStarSubs(context.Background(), u.ID); err != nil || len(subs) != 1 || subs[0].ChargeID != "rc-1" {
		t.Fatalf("автоплатёж звёздами: %+v %v", subs, err)
	}
}

// Скрытый тариф не продаётся и автоплатежом звёздами: в старом сообщении кнопки нет, старая кнопка отвечает E3002 без
// ссылки на оплату, старый счёт Telegram не оплатит.
func TestStarsSubHiddenTariff(t *testing.T) {
	e := payEnv(t)
	e.set(t, "stars.subscription", "true")
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
	month.Active = false
	if _, err := e.c.SaveTariff(context.Background(), e.c.ConsoleActor(), month); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(month.ID, 10)
	e.press(t, userTg, 5, "bt:"+id)
	if strings.Contains(render(e.api.take()), "ss:"+id) {
		t.Fatal("кнопка автоплатежа звёздами на скрытый тариф")
	}
	e.press(t, userTg, 5, "ss:"+id)
	if got := render(e.api.take()); strings.Contains(got, "XTR s:"+id) || !strings.Contains(got, "E3002") {
		t.Fatalf("старая кнопка: %s", got)
	}
	if got := e.precheckout(t, userTg, "XTR", "s:"+id, 200); !strings.HasPrefix(got, "ok=false") {
		t.Fatalf("старый счёт: %s", got)
	}
}
