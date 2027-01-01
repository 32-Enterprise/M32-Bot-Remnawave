package gatewaytest

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
)

// SubCase описывает кассу, которая сама ведёт подписку, для общего набора RunSubscriber.
type SubCase struct {
	// Gateway это касса с заполненными ключами, она ходит в фейковый API.
	Gateway pay.Subscriber
	// Amount это цена тарифа на 30 дней в копейках, на которую касса оформит подписку.
	Amount int64
	// Charged собирает подписанный вебхук «по подписке sub прошло списание charge на extAmount». Нашего номера
	// платежа в нём нет: касса знает только номер подписки.
	Charged func(sub, charge string, extAmount int64) *http.Request
	// Cancelled собирает подписанный вебхук «подписку sub отменили у кассы». nil: касса о таком не сообщает.
	Cancelled func(sub string) *http.Request
	// Revoked отдаёт номера подписок, отмену которых получил фейковый API кассы.
	Revoked func() []string
}

// RunSubscriber прогоняет общий набор для кассы-подписки: оформление, первое и следующее списание, повтор
// и неверная сумма, отмена у кассы и отключение абонентом. Он идёт через настоящее ядро и обработчик вебхуков.
func RunSubscriber(t *testing.T, tc SubCase) {
	ctx := context.Background()
	if tc.Charged == nil || tc.Revoked == nil {
		t.Fatal("набору нужны вебхук списания Charged и список отмен Revoked")
	}

	t.Run("подписка оформляется счётом", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		p, inv := e.startSub(t, tc)
		if inv.URL == "" || inv.ExternalID == "" || inv.ExtAmount != tc.Amount || inv.ExtCurrency == "" {
			t.Fatalf("счёт не тот: %+v", inv)
		}
		if p.Status != core.PayPending || !p.Recurring || p.ExternalID != inv.ExternalID {
			t.Fatalf("платёж подписки: %s, Recurring %v, номер у кассы как у подписки %v",
				p.Status, p.Recurring, p.ExternalID == inv.ExternalID)
		}
		if _, err := e.c.LiveConsent(ctx, e.user.ID); err == nil {
			t.Fatal("автоплатёж включён до первого списания")
		}
	})

	t.Run("первое списание зачисляется один раз", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		p, _ := e.startSub(t, tc)
		start := e.clock.Now()
		for i := range 2 {
			if code := e.post(tc.Charged(p.ExternalID, "charge-1", tc.Amount)); code != http.StatusOK {
				t.Fatalf("вебхук списания %d: код %d", i+1, code)
			}
		}
		if got := e.st.Payment(p.ID); got.Status != core.PayPaid {
			t.Fatalf("платёж после списания: %s", got.Status)
		}
		if got := e.sub(t, ctx).ExpiresAt; !got.Equal(start.AddDate(0, 0, 30)) || e.balance(t) != 0 {
			t.Fatalf("подписка до %v, баланс %d: тариф куплен не один раз", got, e.balance(t))
		}
		cs, err := e.c.LiveConsent(ctx, e.user.ID)
		if err != nil || !cs.Scheduled || cs.Gateway != tc.Gateway.Name() || cs.Amount != tc.Amount {
			t.Fatalf("согласие: %s, по расписанию кассы %v, касса %q, сумма %d (%v)", cs.Status, cs.Scheduled, cs.Gateway, cs.Amount, err)
		}
		if cs.MethodEnc == "" || strings.Contains(cs.MethodEnc, p.ExternalID) {
			t.Fatal("номер подписки хранится открытым")
		}
	})

	t.Run("следующее списание продлевает подписку", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		sub := e.firstCharge(t, tc)
		end := e.sub(t, ctx).ExpiresAt
		e.clock.Add(end.Sub(e.clock.Now()))
		for i := range 2 {
			if code := e.post(tc.Charged(sub, "charge-2", tc.Amount)); code != http.StatusOK {
				t.Fatalf("вебхук списания %d: код %d", i+1, code)
			}
		}
		if got := e.sub(t, ctx).ExpiresAt; !got.Equal(end.Add(30*24*time.Hour)) || e.balance(t) != 0 {
			t.Fatalf("срок после списания %v, баланс %d", got, e.balance(t))
		}
	})

	t.Run("списание на другую сумму не зачисляется", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		p, _ := e.startSub(t, tc)
		e.post(tc.Charged(p.ExternalID, "charge-1", tc.Amount-100))
		if got := e.st.Payment(p.ID); got.Status == core.PayPaid || e.balance(t) != 0 {
			t.Fatalf("неверная сумма зачислена: %s, баланс %d", got.Status, e.balance(t))
		}
		if code := e.post(tc.Charged(p.ExternalID, "charge-1", tc.Amount)); code != http.StatusOK {
			t.Fatalf("верное списание после неверного: код %d", code)
		}
		if got := e.st.Payment(p.ID); got.Status != core.PayPaid {
			t.Fatalf("верное списание не зачислено: %s", got.Status)
		}
	})

	t.Run("списание чужой подписки ничего не зачисляет", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		e.startSub(t, tc)
		if code := e.post(tc.Charged("sub-unknown", "charge-x", tc.Amount)); code != http.StatusOK {
			t.Fatalf("вебхук чужой подписки: код %d, касса будет повторять его", code)
		}
		if e.balance(t) != 0 {
			t.Fatal("списание чужой подписки зачислено")
		}
	})

	t.Run("отмена у кассы выключает автоплатёж", func(t *testing.T) {
		if tc.Cancelled == nil {
			t.Skip("касса не сообщает об отмене подписки")
		}
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		sub := e.firstCharge(t, tc)
		before := len(tc.Revoked())
		end := e.sub(t, ctx).ExpiresAt
		if code := e.post(tc.Cancelled(sub)); code != http.StatusOK {
			t.Fatalf("вебхук отмены: код %d", code)
		}
		list, _ := e.c.Consents(ctx, e.user.ID)
		if len(list) != 1 || list[0].Status != core.ConsentRevoked || list[0].MethodEnc != "" {
			t.Fatalf("после отмены у кассы согласий %d, ждали одно отозванное без способа", len(list))
		}
		if len(tc.Revoked()) != before {
			t.Fatal("ядро отменяет у кассы подписку, которую касса уже отменила")
		}
		if got := e.sub(t, ctx).ExpiresAt; !got.Equal(end) {
			t.Fatal("отмена автоплатежа изменила оплаченный срок")
		}
	})

	t.Run("отключение отменяет подписку у кассы", func(t *testing.T) {
		e := newAutopayEnv(t, tc.Gateway, tc.Amount)
		sub := e.firstCharge(t, tc)
		if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
		if got := tc.Revoked(); len(got) == 0 || got[len(got)-1] != sub {
			t.Fatal("подписка не отменена у кассы")
		}
		if err := tc.Gateway.Revoke(ctx, sub); err != nil {
			t.Fatalf("повторная отмена (касса уже отменила): %v", err)
		}
	})
}

// startSub запоминает выбор тарифа и оформляет подписку, как бот после согласия. Отдаёт платёж из базы и счёт.
func (e *recEnv) startSub(t *testing.T, tc SubCase) (core.Payment, core.Invoice) {
	t.Helper()
	ctx := context.Background()
	if err := e.c.RememberBuy(ctx, e.user.ID, e.tariff.ID, 30, tc.Amount); err != nil {
		t.Fatal(err)
	}
	p, inv, err := e.c.CreateSavingPayment(ctx, e.user.ID, tc.Gateway.Name(), tc.Amount, "",
		core.ConsentRequest{TariffID: e.tariff.ID, Days: 30, Agree: true, Amount: tc.Amount})
	if err != nil {
		t.Fatal(err)
	}
	return e.st.Payment(p.ID), inv
}

// firstCharge оформляет подписку и проводит её первое списание. Отдаёт номер подписки.
func (e *recEnv) firstCharge(t *testing.T, tc SubCase) string {
	t.Helper()
	p, _ := e.startSub(t, tc)
	if code := e.post(tc.Charged(p.ExternalID, "charge-1", tc.Amount)); code != http.StatusOK {
		t.Fatalf("вебхук первого списания: код %d", code)
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); err != nil {
		t.Fatalf("автоплатёж не включился после первого списания: %v", err)
	}
	return p.ExternalID
}
