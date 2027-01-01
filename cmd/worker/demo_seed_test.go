//go:build demo

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
)

// Наполнение витрины идёт через функции ядра, а не SQL: второе ядро на той же базе с часами, которые витрина
// переводит в прошлое, чтобы регистрации, платежи и подписки легли на последние полтора месяца. Кассы у него
// фейковые, но с именами настоящих: в списке платежей видно ЮKassa, Cryptomus, Stars, ручную оплату.

// demoClock это часы, которые наполнение ставит на нужный момент.
type demoClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *demoClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *demoClock) set(t time.Time) {
	c.mu.Lock()
	c.t = t
	c.mu.Unlock()
}

// demoConfig это настройки процесса, в которых фейковые кассы наполнения включены. Правка настроек идёт в те же
// настройки процесса: наполнение меняет их, как владелец в админке.
type demoConfig struct {
	*settings.Settings
	on map[string]bool
}

func (d demoConfig) Bool(key string) bool { return d.on[key] || d.Settings.Bool(key) }

// demoGateway это касса наполнения: счёт создаётся всегда, кроме случая, когда наполнение просит сбой.
type demoGateway struct {
	name string
	fail bool
}

func (g *demoGateway) Name() string     { return g.name }
func (g *demoGateway) Configured() bool { return true }
func (g *demoGateway) Create(_ context.Context, p core.Payment) (core.Invoice, error) {
	if g.fail {
		return core.Invoice{}, errors.New("касса недоступна")
	}
	// Номер в кассе пустой: иначе сверка платежей процесса спросила бы о нём настоящую кассу по сети.
	return core.Invoice{URL: "https://pay.example.com/" + strconv.FormatInt(p.ID, 10), ExtAmount: p.Amount, ExtCurrency: "RUB"}, nil
}
func (g *demoGateway) Status(context.Context, core.Payment) (core.GatewayEvent, error) {
	return core.GatewayEvent{Status: core.PayPending}, nil
}

var demoGateways = []string{"yookassa", "cryptomus", "stars", "manual", "yoomoney", "platega"}

// seeder наполняет базу витрины. Шаги копятся с моментами и выполняются по времени.
type seeder struct {
	ctx     context.Context
	c       *core.Core
	db      *store.DB
	clock   *demoClock
	owner   core.Actor
	now     time.Time
	gws     map[string]*demoGateway
	people  []demoPerson
	users   map[int64]core.User // по Telegram ID
	tariffs []core.Tariff
	steps   []demoStep
	skipped []string
	key     int
}

type demoStep struct {
	at   time.Time
	what string
	do   func() error
}

func newSeeder(ctx context.Context, a *app, panelURL string) *seeder {
	now := time.Now().Truncate(time.Minute)
	sd := &seeder{ctx: ctx, db: a.db, clock: &demoClock{t: now}, now: now, gws: map[string]*demoGateway{}, users: map[int64]core.User{},
		people: demoPeople}
	on := map[string]bool{}
	var gws []core.Gateway
	for _, name := range demoGateways {
		g := &demoGateway{name: name}
		sd.gws[name] = g
		gws = append(gws, g)
		on[name+".enabled"] = true
	}
	sd.c = core.New(core.Deps{Store: store.NewCoreStore(a.db), Clock: sd.clock, Config: demoConfig{Settings: a.cfg, on: on},
		Panel:    panel.CoreAdapter{Client: panel.New(panelURL, paneltest.Token, nil)},
		Gateways: gws, OwnerID: demoOwner, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	sd.owner = sd.c.ConsoleActor()
	return sd
}

func (sd *seeder) skip(what string) { sd.skipped = append(sd.skipped, what) }

// at добавляет шаг на момент daysAgo дней назад.
func (sd *seeder) at(daysAgo float64, what string, do func() error) {
	sd.steps = append(sd.steps, demoStep{at: sd.now.Add(-time.Duration(daysAgo * float64(24*time.Hour))), what: what, do: do})
}

// run выполняет шаги по времени. Шаг с ошибкой пропускается и попадает в отчёт: витрина нужна и без него.
func (sd *seeder) run() {
	sd.plan()
	sort.SliceStable(sd.steps, func(i, j int) bool { return sd.steps[i].at.Before(sd.steps[j].at) })
	for _, s := range sd.steps {
		sd.clock.set(s.at)
		if err := s.do(); err != nil {
			sd.skip(fmt.Sprintf("%s: %v", s.what, err))
		}
	}
	sd.clock.set(sd.now)
	// Уведомления за прошлые месяцы не нужны: они заняли бы очередь Telegram, и вход владельца ждал бы за ними.
	if _, err := sd.db.W.ExecContext(sd.ctx, "UPDATE outbox SET done_at = created_at WHERE done_at IS NULL AND kind LIKE 'notify.%'"); err != nil {
		sd.skip("старые уведомления: " + err.Error())
	}
	if _, err := sd.c.ExpireDue(sd.ctx); err != nil {
		sd.skip("окончание подписок: " + err.Error())
	}
	if _, err := sd.c.ReconcilePayments(sd.ctx); err != nil {
		sd.skip("истёкшие платежи: " + err.Error())
	}
}

func (sd *seeder) nextKey(prefix string) string {
	sd.key++
	return fmt.Sprintf("demo-%s-%010d", prefix, sd.key)
}

func (sd *seeder) user(tgID int64) int64 { return sd.users[tgID].ID }

// pay создаёт платёж и доводит его до статуса: paid, pending, failed, refunded. Оплаченный ручной платёж
// подтверждает владелец, как в админке, остальные зачисляет «касса».
func (sd *seeder) pay(tgID int64, gw string, amount int64, status core.PayStatus) error {
	g := sd.gws[gw]
	g.fail = status == core.PayFailed
	defer func() { g.fail = false }()
	p, _, err := sd.c.CreatePaymentFrom(sd.ctx, sd.user(tgID), gw, amount, "")
	if status == core.PayFailed && errors.Is(err, core.ErrGatewayDown) {
		return nil
	}
	if err != nil || status == core.PayPending {
		return err
	}
	if gw == "manual" {
		err = sd.c.ConfirmPayment(sd.ctx, sd.owner, p.ID)
	} else {
		err = sd.c.Credit(sd.ctx, gw, core.GatewayEvent{PaymentID: p.ID, ExternalID: "demo-" + strconv.FormatInt(p.ID, 10), ExtAmount: amount, Status: core.PayPaid})
	}
	if err != nil || status != core.PayRefunded {
		return err
	}
	return sd.c.Credit(sd.ctx, gw, core.GatewayEvent{PaymentID: p.ID, ExternalID: "demo-" + strconv.FormatInt(p.ID, 10), ExtAmount: amount, Status: core.PayRefunded})
}

// buy пополняет баланс ценой периода и покупает тариф, как абонент, который платит за выбранный тариф: цена
// из Quote, как на экране, доплата той кассой, которой он платит.
func (sd *seeder) buy(tgID int64, gw string, tariff, days int) error {
	t := sd.tariffs[tariff]
	q, err := sd.c.Quote(sd.ctx, sd.user(tgID), t.ID, days)
	if err != nil {
		return err
	}
	if q.Missing > 0 {
		if err := sd.pay(tgID, gw, q.Missing, core.PayPaid); err != nil {
			return err
		}
	}
	out, err := sd.c.BuyOrRemember(sd.ctx, sd.user(tgID), t.ID, days, q.Price, sd.nextKey("buy"))
	if err == nil && out.Short != nil {
		err = fmt.Errorf("не хватило %d коп.", out.Short.Missing)
	}
	return err
}

// setting меняет настройку от владельца и отвечает «Да», если она денежная.
func (sd *seeder) setting(key, value string) error {
	res, err := sd.c.SetSetting(sd.ctx, sd.owner, key, value)
	if err == nil && res.Pending {
		err = sd.c.AnswerConfirm(sd.ctx, res.ConfirmID, demoOwner, true)
	}
	return err
}

// confirm отвечает «Да» владельца на заявку, как кнопка в Telegram.
func (sd *seeder) confirm(p core.Pending, err error) error {
	if err != nil {
		return err
	}
	return sd.c.AnswerConfirm(sd.ctx, p.ID, demoOwner, true)
}
