package core_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/stars"
)

// Можно ли подтвердить или вернуть платёж, считает ядро по кассе, статусу и правам смотрящего. Флаг совпадает
// с тем, что делают ConfirmPayment и RefundStars: где флаг есть, действие проходит, где нет, отказывает.
func TestPaymentFlags(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	for k, v := range map[string]string{"manual.enabled": "true", "manual.details": "Карта 0000", "stars.enabled": "true"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	sg := stars.New(e.cfg)
	sg.Refunder = func(context.Context, int64, string) error { return nil }
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{manual.New(e.cfg), sg}})
	const granter, viewer = 50, 51
	helperWith(t, e, granter, core.PermStats, core.PermGrant, core.PermUsers)
	helperWith(t, e, viewer, core.PermStats, core.PermUsers)

	pay := func(gw string, to core.PayStatus) int64 {
		t.Helper()
		e.clock.Add(3 * time.Minute) // предел счетов: не больше 5 за 10 минут
		p, inv, err := e.c.CreatePayment(ctx, e.user.ID, gw, 30000)
		if err != nil {
			t.Fatal(err)
		}
		switch to {
		case core.PayPaid, core.PayRefunded:
			err = e.c.Credit(ctx, gw, core.GatewayEvent{PaymentID: p.ID, ExternalID: "ch-" + strconv.FormatInt(p.ID, 10), ExtAmount: inv.ExtAmount, Status: core.PayPaid})
		case core.PayExpired, core.PayFailed:
			err = e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SetPaymentStatus(p.ID, core.PayPending, to); return err })
		}
		if err == nil && to == core.PayRefunded {
			err = e.c.RefundStars(ctx, core.AsActor(owner), p.ID)
		}
		if err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	type flags struct{ confirm, refund [3]bool } // владелец, помощник с grant, помощник без grant
	cases := []struct {
		name string
		gw   string
		st   core.PayStatus
		want flags
	}{
		{"ручной ждёт", "manual", core.PayPending, flags{confirm: [3]bool{true, true, false}}},
		{"ручной истёк", "manual", core.PayExpired, flags{confirm: [3]bool{true, true, false}}},
		{"ручной ошибка", "manual", core.PayFailed, flags{confirm: [3]bool{true, true, false}}},
		{"ручной оплачен", "manual", core.PayPaid, flags{}},
		{"звёзды оплачены", "stars", core.PayPaid, flags{refund: [3]bool{true, false, false}}},
		{"звёзды ждут", "stars", core.PayPending, flags{}},
		{"звёзды возвращены", "stars", core.PayRefunded, flags{}},
	}
	ids := map[string]int64{}
	for _, cs := range cases {
		ids[cs.name] = pay(cs.gw, cs.st)
	}
	titles := map[string]string{"manual": "Перевод по реквизитам", "stars": "Telegram Stars"}
	for i, actor := range []int64{owner, granter, viewer} {
		page, err := e.c.Payments(ctx, core.AsActor(actor), core.PaymentFilter{}, 0)
		if err != nil {
			t.Fatal(err)
		}
		card, err := e.c.UserCard(ctx, core.AsActor(actor), e.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		rows := map[int64]core.PaymentRow{}
		for _, r := range page.Items {
			rows[r.Payment.ID] = r
		}
		for _, r := range card.Payments {
			if l := rows[r.Payment.ID]; l.CanConfirm != r.CanConfirm || l.CanRefund != r.CanRefund || l.GatewayTitle != r.GatewayTitle {
				t.Errorf("карточка и список платежей расходятся: %+v и %+v", r, l)
			}
		}
		for _, cs := range cases {
			r := rows[ids[cs.name]]
			if r.CanConfirm != cs.want.confirm[i] || r.CanRefund != cs.want.refund[i] || r.GatewayTitle != titles[cs.gw] {
				t.Errorf("%s, админ %d: подтвердить %v, вернуть %v, касса %q", cs.name, actor, r.CanConfirm, r.CanRefund, r.GatewayTitle)
			}
		}
		if len(page.Gateways) != 2 || page.Gateways[0] != (core.GatewayName{Name: "manual", Title: titles["manual"]}) ||
			page.Gateways[1] != (core.GatewayName{Name: "stars", Title: titles["stars"]}) {
			t.Errorf("кассы для фильтра: %+v", page.Gateways)
		}
	}
	// Флаги владельца совпадают с самими действиями.
	for _, cs := range cases {
		id := ids[cs.name]
		if err := e.c.ConfirmPayment(ctx, core.AsActor(owner), id); (err == nil) != cs.want.confirm[0] {
			t.Errorf("%s: подтверждение %v при флаге %v", cs.name, err, cs.want.confirm[0])
		}
		if err := e.c.RefundStars(ctx, core.AsActor(owner), id); (err == nil) != cs.want.refund[0] {
			t.Errorf("%s: возврат %v при флаге %v", cs.name, err, cs.want.refund[0])
		}
	}
	// Кассу звёзд отключили: у её платежей имя вместо названия, вернуть нечем.
	off := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{manual.New(e.cfg)}})
	page, err := off.Payments(ctx, core.AsActor(owner), core.PaymentFilter{Gateway: "stars"}, 0)
	if err != nil || len(page.Items) != 3 || len(page.Gateways) != 1 {
		t.Fatalf("отключённая касса: %+v %v", page, err)
	}
	for _, r := range page.Items {
		if r.GatewayTitle != "stars" || r.CanRefund || r.CanConfirm {
			t.Errorf("платёж отключённой кассы: %+v", r)
		}
	}
}
