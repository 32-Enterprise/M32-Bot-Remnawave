package core_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// hookState проводит подписанное уведомление кассы о перемене у подписки sub.
func (e *subEnv) hookState(sub, state string) error {
	ev, err := e.sg.Verify(e.sg.HookState(sub, state))
	if err != nil {
		return err
	}
	return e.c.Credit(context.Background(), "fake", ev)
}

// lastConsent отдаёт последнее согласие абонента, отозванное тоже. Нет согласий: пустое.
func (e *subEnv) lastConsent(t *testing.T) core.Consent {
	t.Helper()
	list, err := e.c.Consents(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	var last core.Consent
	for _, cs := range list {
		if cs.ID > last.ID {
			last = cs
		}
	}
	return last
}

// adminSent считает сообщения админам с ключом key.
func (e *subEnv) adminSent(key string) []core.AdminTask {
	var out []core.AdminTask
	for _, a := range e.notes.ToAdmins {
		if a.Key == key {
			out = append(out, a)
		}
	}
	return out
}

// Касса сообщает о конце подписки: отмена выключает согласие без запроса отмены в кассу, неудачная привязка
// закрывает ждущий платёж, просроченное списание присылает абоненту одно сообщение, согласие остаётся.
// Повтор уведомления ничего не меняет, денег эти уведомления не двигают.
func TestSubscriptionEndAtGateway(t *testing.T) {
	cases := []struct {
		name    string
		charged bool // первое списание уже прошло: согласие есть
		state   string
		consent core.ConsentStatus // пусто: согласия нет; отозванное до первого списания хранит номер подписки
		pay     core.PayStatus     // платёж подписки после уведомления
		notice  string             // одно сообщение абоненту; пусто: никаких
	}{
		{"абонент отменил подписку", true, "cancelled", core.ConsentRevoked, core.PayPaid, "notify.recurring_off_gateway"},
		{"списание не прошло", true, "past_due", core.ConsentActive, core.PayPaid, "notify.recurring_past_due"},
		{"подписка оформлена", true, "activated", core.ConsentActive, core.PayPaid, ""},
		{"привязка не прошла", false, "failed", "", core.PayFailed, ""},
		{"неудача после первого списания", true, "failed", core.ConsentActive, core.PayPaid, ""},
		{"неизвестное состояние", true, "frozen", core.ConsentActive, core.PayPaid, ""},
		{"отмена до первого списания", false, "cancelled", core.ConsentRevoked, core.PayPending, ""},
		{"просрочка без согласия", false, "past_due", "", core.PayPending, ""},
	}
	keys := []string{"notify.recurring_off_gateway", "notify.recurring_past_due"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSubEnv(t)
			p, sub := e.firstSub(t)
			if tc.charged {
				if err := e.hookCharge(sub, "charge-1", price); err != nil {
					t.Fatal(err)
				}
			}
			e.process(t)
			money := moneyState(t, e.st)
			for range 2 {
				if err := e.hookState(sub, tc.state); err != nil {
					t.Fatal(err)
				}
			}
			e.process(t)
			if got := moneyState(t, e.st); got != money {
				t.Fatalf("уведомление о подписке двинуло деньги или срок:\n%s\nбыло\n%s", got, money)
			}
			if got := e.lastConsent(t).Status; got != tc.consent {
				t.Fatalf("согласие %q, ждали %q", got, tc.consent)
			}
			if got := e.st.Payment(p.ID).Status; got != tc.pay {
				t.Fatalf("платёж подписки %s, ждали %s", got, tc.pay)
			}
			for _, k := range keys {
				want := 0
				if k == tc.notice {
					want = 1
				}
				if got := e.sent(k); got != want {
					t.Fatalf("%s: %d сообщений, ждали %d", k, got, want)
				}
			}
			if got := e.sg.Revoked(); len(got) != 0 {
				t.Fatalf("запрос отмены ушёл в кассу: %v", got)
			}
		})
	}
}

// Касса отменила подписку до того, как дошло уведомление о первом списании: деньги зачисляются, тариф куплен,
// а автоплатёж не включается, иначе он висел бы включённым без подписки у кассы.
func TestSubscriptionCancelledBeforeFirstCharge(t *testing.T) {
	e := newSubEnv(t)
	p, sub := e.firstSub(t)
	if err := e.hookState(sub, "cancelled"); err != nil {
		t.Fatal(err)
	}
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := e.st.Payment(p.ID); got.Status != core.PayPaid || topups(e.st, p.ID) != 1 {
		t.Fatalf("первое списание: %s, зачислений %d", got.Status, topups(e.st, p.ID))
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) || e.sent("notify.recurring_on") != 0 {
		t.Fatalf("автоплатёж включён без подписки у кассы: %v", err)
	}
	if e.sub(t).Status != core.SubActive {
		t.Fatal("тариф из выбора не куплен")
	}
}

// Отмена согласия у нас: касса подтверждает отмену своим уведомлением, оно ничего не меняет и сообщения
// «отключено в банке» абонент не получает.
func TestSubscriptionCancelEchoAfterDisable(t *testing.T) {
	e := newSubEnv(t)
	_, sub := e.firstSub(t)
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
		t.Fatal(err)
	}
	if got := e.sg.Revoked(); len(got) != 1 || got[0] != sub {
		t.Fatalf("отмена у кассы: %v", got)
	}
	if err := e.hookState(sub, "cancelled"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := e.sent("notify.recurring_off_gateway"); got != 0 {
		t.Fatalf("эхо отмены прислало абоненту %d сообщений", got)
	}
}

// Просрочка приходит раз в период: за следующий период абонент получает новое сообщение, повтор в том же
// периоде молчит.
func TestSubscriptionPastDueOncePerPeriod(t *testing.T) {
	e := newSubEnv(t)
	_, sub := e.firstSub(t)
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	for i, step := range []struct {
		charge string // списание перед просрочкой: продление на новый период
		want   int
	}{{"", 1}, {"", 1}, {"charge-2", 2}} {
		if step.charge != "" {
			if err := e.hookCharge(sub, step.charge, price); err != nil {
				t.Fatal(err)
			}
		}
		e.clock.Add(time.Hour)
		if err := e.hookState(sub, "past_due"); err != nil {
			t.Fatal(err)
		}
		e.process(t)
		if got := e.sent("notify.recurring_past_due"); got != step.want {
			t.Fatalf("шаг %d: сообщений о просрочке %d, ждали %d", i, got, step.want)
		}
	}
	if e.consent(t).Status != core.ConsentActive {
		t.Fatal("просрочка выключила согласие")
	}
}

// Списание не прошло, абонент по просьбе продлил подписку сам, а касса списала позже: срок уже покрывает период
// этого списания, деньги остаются на балансе, второй срок не покупается, автоплатёж остаётся. Без ручного
// продления позднее списание продлевает, как обычно. Следующее списание после этого продлевает тоже.
func TestSubscriptionPastDueThenLateCharge(t *testing.T) {
	for _, manual := range []bool{true, false} {
		t.Run(map[bool]string{true: "продлил сам", false: "не продлевал"}[manual], func(t *testing.T) {
			e := newSubEnv(t)
			ctx := context.Background()
			e.subscribe(t)
			end := e.sub(t).ExpiresAt
			e.clock.Add(end.Sub(e.clock.Now()) + time.Minute)
			if err := e.hookState(subRef, "past_due"); err != nil {
				t.Fatal(err)
			}
			if manual {
				e.topup(t, price)
				if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
					t.Fatal(err)
				}
			}
			before := e.sub(t).ExpiresAt
			e.clock.Add(time.Hour)
			if err := e.renewal("charge-late", price); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			want, balance, covered := e.clock.Now().Add(month), int64(0), 0
			if manual {
				want, balance, covered = before, price, 1
			}
			if got := e.sub(t).ExpiresAt; !got.Equal(want) {
				t.Fatalf("срок после позднего списания %v, ждали %v", got, want)
			}
			if got := e.balance(t); got != balance {
				t.Fatalf("баланс %d, ждали %d", got, balance)
			}
			if got := e.sent("notify.recurring_sub_covered"); got != covered {
				t.Fatalf("сообщений «уже продлена» %d, ждали %d", got, covered)
			}
			if e.consent(t).Status != core.ConsentActive {
				t.Fatal("позднее списание выключило автоплатёж")
			}
			next := e.sub(t).ExpiresAt
			e.clock.Add(next.Sub(e.clock.Now()))
			if err := e.renewal("charge-next", price); err != nil {
				t.Fatal(err)
			}
			if got := e.sub(t).ExpiresAt; !got.Equal(next.Add(month)) {
				t.Fatalf("следующее списание: срок %v, ждали %v", got, next.Add(month))
			}
		})
	}
}

// Касса не списала в конце срока (просрочка), абонент продлил подписку сам, а касса списала в следующий плановый
// день: это продление следующего срока, а не позднее списание за просроченный. Срок покупается, отметка просрочки
// снимается, сообщения «уже продлена» нет.
func TestSubscriptionPlannedChargeAfterPastDue(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.subscribe(t)
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()) + time.Minute)
	if err := e.hookState(subRef, "past_due"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	manual := e.sub(t).ExpiresAt
	e.clock.Add(end.Add(month).Sub(e.clock.Now()))
	if err := e.renewal("charge-planned", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(manual.Add(month)) {
		t.Fatalf("плановое списание после просрочки: срок %v, ждали %v", got, manual.Add(month))
	}
	if n := e.sent("notify.recurring_sub_covered"); n != 0 || e.balance(t) != 0 || e.consent(t).Fails != 0 {
		t.Fatalf("плановое списание принято за позднее: «уже продлена» %d, баланс %d, отметка %d", n, e.balance(t), e.consent(t).Fails)
	}
}

// Позднее списание за просроченный срок, который абонент уже оплатил сам, уходит на баланс, а отметка просрочки
// остаётся: к концу оплаченного срока подписка продлевается с баланса, не дожидаясь кассы.
func TestSubscriptionCoveredKeepsOverdue(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.subscribe(t)
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()) + time.Minute)
	if err := e.hookState(subRef, "past_due"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	manual := e.sub(t).ExpiresAt
	e.clock.Add(48 * time.Hour)
	if err := e.renewal("charge-late", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if e.balance(t) != price || e.sent("notify.recurring_sub_covered") != 1 {
		t.Fatalf("позднее списание: баланс %d, «уже продлена» %d", e.balance(t), e.sent("notify.recurring_sub_covered"))
	}
	e.clock.Add(manual.Sub(e.clock.Now()) - 12*time.Hour)
	if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 || !e.sub(t).ExpiresAt.Equal(manual.Add(month)) {
		t.Fatalf("продление с баланса после позднего списания: %d (%v), срок %v", n, err, e.sub(t).ExpiresAt)
	}
}

// Касса не списала в конце срока, и подписка истекла. После отметки просрочки (уведомление о просрочке или сверка
// без продления через 35 минут) подписка с автопродлением продлевается с баланса, как продлилась бы без
// автоплатежа: окно до конца срока держало согласие, такое же окно даётся после конца. Денег не хватило: одно
// сообщение о недостаче, после пополнения в окне подписка продлевается; после окна нет.
func TestSubscriptionOverdueRenewsFromBalance(t *testing.T) {
	for _, via := range []string{"уведомление о просрочке", "сверка без уведомления"} {
		t.Run(via, func(t *testing.T) {
			e := newSubEnv(t)
			ctx := context.Background()
			e.subscribe(t)
			if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
				t.Fatal(err)
			}
			end := e.sub(t).ExpiresAt
			e.clock.Add(end.Sub(e.clock.Now()) + time.Minute)
			if _, err := e.c.ExpireDue(ctx); err != nil || e.sub(t).Status != core.SubExpired {
				t.Fatalf("подписка не истекла: %v", err)
			}
			if via == "уведомление о просрочке" {
				if err := e.hookState(subRef, "past_due"); err != nil {
					t.Fatal(err)
				}
			} else {
				e.clock.Add(40 * time.Minute)
				if _, err := e.c.ReconcilePayments(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 0 {
				t.Fatalf("продление без денег: %d (%v)", n, err)
			}
			e.process(t)
			if got := e.sent("notify.autorenew_fail"); got != 1 {
				t.Fatalf("сообщений о недостаче %d", got)
			}
			e.clock.Add(time.Hour)
			e.topup(t, price)
			if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
				t.Fatalf("продление с баланса после просрочки кассы: %d (%v)", n, err)
			}
			if sub := e.sub(t); sub.Status != core.SubActive || !sub.ExpiresAt.Equal(e.clock.Now().Add(month)) || e.balance(t) != 0 {
				t.Fatalf("подписка после продления: %+v, баланс %d", sub, e.balance(t))
			}
		})
	}
	t.Run("после окна", func(t *testing.T) {
		e := newSubEnv(t)
		ctx := context.Background()
		e.subscribe(t)
		if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Minute)
		if err := e.hookState(subRef, "past_due"); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(25 * time.Hour)
		e.topup(t, price)
		if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 0 || e.balance(t) != price {
			t.Fatalf("продление через сутки после конца срока: %d (%v)", n, err)
		}
	})
}

// Сверка платежа подписки его не зачисляет: номера списания у неё нет. Подписка не оформилась: платёж закрыт как
// неудачный, это делают и сверка, и проверка абонентом. Списание есть, а уведомления не было: админы получают одно
// сообщение с номером платежа, но только от сверки и не раньше чем через 65 минут после создания платежа: абонент
// подтверждает подписку в банке до получаса, касса досылает уведомление ещё до получаса, а проверка абонентом
// раз в 3 секунды тревоги не поднимает.
func TestSubscriptionReconcile(t *testing.T) {
	cases := []struct {
		name   string
		ev     core.GatewayEvent // ответ кассы на сверку
		pay    core.PayStatus
		alerts int // тревог от сверки после 65 минут
	}{
		{"привязка не прошла", core.GatewayEvent{Status: core.PayFailed}, core.PayFailed, 0},
		{"списание без уведомления", core.GatewayEvent{Status: core.PayPending, ChargedUnseen: true}, core.PayPending, 1},
		{"касса считает платёж оплаченным", core.GatewayEvent{Status: core.PayPaid}, core.PayPending, 1},
		{"подписка ждёт подтверждения", core.GatewayEvent{Status: core.PayPending}, core.PayPending, 0},
	}
	for _, tc := range cases {
		for _, by := range []string{"сверка", "абонент"} {
			t.Run(tc.name+", "+by, func(t *testing.T) {
				e := newSubEnv(t)
				ctx := context.Background()
				p, sub := e.firstSub(t)
				ev := tc.ev
				ev.ExtAmount = price
				e.sg.Sub[sub] = ev
				start := e.clock.Now()
				for _, at := range []time.Duration{2 * time.Minute, 34 * time.Minute, 36 * time.Minute, 64 * time.Minute, 66 * time.Minute, 68 * time.Minute} {
					e.clock.Add(start.Add(at).Sub(e.clock.Now()))
					var err error
					if by == "сверка" {
						_, err = e.c.ReconcilePayments(ctx)
					} else {
						_, err = e.c.MyPayment(ctx, e.user.ID, p.ID)
					}
					if err != nil {
						t.Fatal(err)
					}
					e.process(t)
					want := 0
					if by == "сверка" && at >= 65*time.Minute {
						want = tc.alerts
					}
					alerts := e.adminSent("admin.sub_charge_unseen")
					if len(alerts) != want {
						t.Fatalf("через %v сообщений админам %d, ждали %d", at, len(alerts), want)
					}
					if len(alerts) == 1 && alerts[0].Vars["payment"] != strconv.FormatInt(p.ID, 10) {
						t.Fatalf("в сообщении нет номера платежа: %v", alerts[0].Vars)
					}
				}
				if err := moneyOK(t, e.st); err != nil {
					t.Fatal(err)
				}
				if got := e.st.Payment(p.ID); got.Status != tc.pay || got.ExternalID != sub || e.balance(t) != 0 {
					t.Fatalf("платёж %s с номером %q, баланс %d", got.Status, got.ExternalID, e.balance(t))
				}
			})
		}
	}
}

// Касса списала первый платёж подписки, а уведомления так и нет: по сроку жизни платежа сверка закрывает его как
// истёкший без сообщения абоненту «платёж истёк» (деньги у абонента списаны, админы о списании знают), а уведомление,
// которое пришло потом, зачисляет его. Подписка, которую абонент не подтвердил, истекает с сообщением, как платёж.
func TestSubscriptionChargedUnseenExpiresQuietly(t *testing.T) {
	for _, charged := range []bool{true, false} {
		t.Run(strconv.FormatBool(charged), func(t *testing.T) {
			e := newSubEnv(t)
			ctx := context.Background()
			p, sub := e.firstSub(t)
			e.sg.Sub[sub] = core.GatewayEvent{Status: core.PayPending, ChargedUnseen: charged}
			e.clock.Add(25 * time.Hour)
			if _, err := e.c.ReconcilePayments(ctx); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			want := 1
			if charged {
				want = 0
			}
			if got := e.st.Payment(p.ID).Status; got != core.PayExpired || e.sent("notify.pay_expired") != want {
				t.Fatalf("платёж %s, сообщений «платёж истёк» %d, ждали %d", got, e.sent("notify.pay_expired"), want)
			}
			if !charged {
				return
			}
			if err := e.hookCharge(sub, "charge-1", price); err != nil {
				t.Fatal(err)
			}
			if got := e.st.Payment(p.ID).Status; got != core.PayPaid || topups(e.st, p.ID) != 1 {
				t.Fatalf("позднее уведомление: платёж %s, зачислений %d", got, topups(e.st, p.ID))
			}
		})
	}
}

// Касса не отвечает на сверку подписки: сверка спрашивает её каждую минуту, но не дольше часа после положенного
// вопроса, потом запоминает просрочку без вопроса и без тревоги админам, больше кассу не спрашивает, и подписка
// с автопродлением продлевается с баланса.
func TestSubscriptionCheckGivesUp(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.subscribe(t)
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.sg.CheckDown = true
	end := e.sub(t).ExpiresAt
	steps := []struct {
		after  time.Duration // от конца срока
		asked  int
		marked bool
	}{{36 * time.Minute, 1, false}, {94 * time.Minute, 2, false}, {96 * time.Minute, 3, true}, {97 * time.Minute, 3, true}}
	for _, st := range steps {
		e.clock.Add(end.Add(st.after).Sub(e.clock.Now()))
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		if got, marked := len(e.sg.Asked()), e.consent(t).Fails > 0; got != st.asked || marked != st.marked {
			t.Fatalf("через %v после конца срока: вопросов кассе %d, просрочка %v", st.after, got, marked)
		}
	}
	e.process(t)
	if n := len(e.adminSent("admin.sub_renewal_unseen")); n != 0 {
		t.Fatalf("тревог о потерянном уведомлении %d", n)
	}
	e.topup(t, price)
	if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
		t.Fatalf("продление с баланса: %d (%v)", n, err)
	}
}

// Уведомление о продлении подписки кассы потерялось: после конца срока сверка спрашивает кассу о подписке, и
// списание без уведомления даёт админам одну тревогу за период. До конца срока и в первые 35 минут после него
// тревоги нет, повторы сверки и задача списаний второй не дают, деньги и срок не двигаются.
func TestSubscriptionRenewalUnseen(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.subscribe(t)
	e.sg.Sub[subRef] = core.GatewayEvent{ChargedUnseen: true}
	end := e.sub(t).ExpiresAt
	for _, at := range []time.Duration{-time.Hour, 10 * time.Minute, time.Hour, 2 * time.Hour, 3 * time.Hour} {
		e.clock.Add(end.Add(at).Sub(e.clock.Now()))
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		e.charge(t)
		want := 0
		if at >= 35*time.Minute {
			want = 1
		}
		alerts := e.adminSent("admin.sub_renewal_unseen")
		if len(alerts) != want {
			t.Fatalf("через %v после конца срока тревог %d, ждали %d", at, len(alerts), want)
		}
		if want == 1 && alerts[0].Vars["user_id"] != strconv.FormatInt(e.user.ID, 10) {
			t.Fatalf("в тревоге нет абонента: %v", alerts[0].Vars)
		}
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
	if !e.sub(t).ExpiresAt.Equal(end) || e.balance(t) != 0 {
		t.Fatalf("сверка подписки двинула срок или деньги: %v, баланс %d", e.sub(t).ExpiresAt, e.balance(t))
	}
}

// Продления по подписке кассы нет и касса не списывала: тревоги нет, но продление с баланса больше не ждёт кассу.
// Абонент продлил подписку сам, и к следующему концу срока она продлевается с баланса, как без автоплатежа.
func TestSubscriptionOverdueBalanceRenews(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.subscribe(t)
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Hour)
	if _, err := e.c.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if n := len(e.adminSent("admin.sub_renewal_unseen")); n != 0 {
		t.Fatalf("тревог %d без списания у кассы", n)
	}
	e.topup(t, 2*price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	next := e.sub(t).ExpiresAt
	e.clock.Add(next.Sub(e.clock.Now()) - 12*time.Hour)
	if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 || !e.sub(t).ExpiresAt.Equal(next.Add(month)) {
		t.Fatalf("продление с баланса ждёт подписку кассы, которая не продлила прошлый срок: %d (%v)", n, err)
	}
	if e.consent(t).Status != core.ConsentActive {
		t.Fatal("автоплатёж выключен")
	}
}

// Сверка подписки спрашивает кассу о списаниях после прошлого известного списания, но не раньше начала прошедшего
// срока. Абонент оформил подписку с остатком срока: начало срока. Касса списала позже конца срока, а продление
// в мягком доступе шло от конца срока: момент этого списания, иначе оно показалось бы потерянным.
func TestSubscriptionRenewalCheckSince(t *testing.T) {
	ctx := context.Background()
	t.Run("остаток срока", func(t *testing.T) {
		e := newSubEnv(t)
		e.topup(t, price)
		if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(10 * 24 * time.Hour)
		e.subscribe(t)
		end := e.sub(t).ExpiresAt
		e.clock.Add(end.Sub(e.clock.Now()) + time.Hour)
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		if got := e.sg.Asked(); len(got) != 1 || !got[0].Equal(end.Add(-month)) {
			t.Fatalf("касса спрошена с %v, ждали начало срока %v", got, end.Add(-month))
		}
	})
	t.Run("позднее списание в мягком доступе", func(t *testing.T) {
		e := newSubEnv(t)
		graceOn(t, e.env)
		e.subscribe(t)
		end := e.sub(t).ExpiresAt
		e.clock.Add(end.Sub(e.clock.Now()) + time.Hour)
		if _, err := e.c.ExpireDue(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(time.Hour)
		late := e.clock.Now()
		if err := e.renewal("charge-late", price); err != nil {
			t.Fatal(err)
		}
		e.process(t)
		if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
			t.Fatalf("продление в мягком доступе до %v, ждали %v", got, end.Add(month))
		}
		e.clock.Add(end.Add(month).Sub(e.clock.Now()) + time.Hour)
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		if got := e.sg.Asked(); len(got) != 2 || !got[1].Equal(late) {
			t.Fatalf("касса спрошена с %v, ждали момент позднего списания %v", got, late)
		}
	})
}

// Уведомление о подписке, которое не к чему приложить (нет номера, чужая подписка, касса без подписок), ничего
// не меняет и ошибкой не считается: повтор кассы ничего бы не исправил.
func TestSubscriptionStateIgnored(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	_, sub := e.firstSub(t)
	before := e.st.Fingerprint()
	for _, ev := range []core.GatewayEvent{
		{SubState: core.SubStateCancelled},
		{SubState: core.SubStateCancelled, Subscription: "чужая"},
		{SubState: core.SubStateFailed, Subscription: "чужая"},
		{SubState: core.SubStatePastDue, Subscription: "чужая"},
	} {
		if err := e.c.Credit(ctx, "fake", ev); err != nil {
			t.Fatalf("%+v: %v", ev, err)
		}
	}
	if e.st.Fingerprint() != before {
		t.Fatal("уведомление о чужой подписке что-то изменило")
	}
	r := newRecEnv(t)
	before = r.st.Fingerprint()
	if err := r.c.Credit(ctx, "fake", core.GatewayEvent{SubState: core.SubStateCancelled, Subscription: sub}); err != nil {
		t.Fatal(err)
	}
	if r.st.Fingerprint() != before {
		t.Fatal("касса без подписок отменила подписку")
	}
}
