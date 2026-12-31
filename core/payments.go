package core

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Invoice это счёт от кассы: ссылка на оплату или данные для счёта в Telegram.
type Invoice struct {
	ExternalID  string // номер платежа в кассе, если касса выдала его сразу
	URL         string // ссылка на оплату, пустая у Stars
	ExtAmount   int64  // сумма в валюте кассы
	ExtCurrency string
	Text        string // подсказка абоненту, например реквизиты у ручного зачисления
}

// GatewayEvent это проверенное сообщение кассы об оплате.
type GatewayEvent struct {
	PaymentID  int64  // наш номер платежа, если касса его вернула
	ExternalID string // номер платежа в кассе
	ExtAmount  int64  // сколько оплачено в валюте кассы
	// ExtCurrency это валюта ExtAmount, если касса её сообщает. Пусто: валюта счёта.
	ExtCurrency string
	// FeeInferred: ExtAmount это сумма счёта, выведенная по комиссии из суммы, которая пришла за её вычетом, а не сумма
	// от кассы. Если касса уже сообщала по платежу другую сумму, такая оплата не зачисляется.
	FeeInferred bool
	// ExtPaidAt это время оплаты у кассы, если касса сообщает его в уведомлении. Ноль: неизвестно.
	ExtPaidAt time.Time
	Status    PayStatus
	// Method это ссылка кассы на способ оплаты, который платёж сохранил для автоплатежа. Пусто, если не сохранён.
	Method string
	// Subscription это номер подписки в кассе, если уведомление о списании идёт от подписки, которую ведёт касса.
	Subscription string
	// SubState это перемена у подписки Subscription (отменена, не оформилась, списание просрочено): уведомление
	// о самой подписке, статуса и номеров платежа у него нет.
	SubState SubState
	// ChargedUnseen: сверка видит у подписки успешное списание, а уведомления о нём не было. Номера списания у сверки
	// нет, поэтому платёж не зачисляется, а админы получают одно сообщение.
	ChargedUnseen bool
	// Refunded это сумма возврата в валюте кассы, если касса сообщает её в уведомлении о возврате (PayRefunded):
	// всех возвратов по платежу (ЮKassa, Stripe) или одного возврата с номером RefundID (CloudPayments). Пока всего
	// вернули меньше суммы платежа, возврат частичный: зачисление не отменяется, сумма записывается у платежа
	// (см. reverse). 0: возврат целиком.
	Refunded int64
	// RefundID это номер возврата в кассе, когда касса шлёт возвраты по одному: Refunded тогда сумма этого возврата,
	// повтор уведомления с тем же номером не записывается второй раз. Пусто: Refunded это сумма всех возвратов.
	RefundID string
}

// Gateway это касса глазами ядра. Каждая касса лежит своим файлом в пакете pay.
type Gateway interface {
	Name() string
	// Configured говорит, что ключи кассы заполнены. Касса без ключей абоненту не видна.
	Configured() bool
	Create(ctx context.Context, p Payment) (Invoice, error)
	// Status спрашивает кассу о платеже, если вебхук не пришёл.
	Status(ctx context.Context, p Payment) (GatewayEvent, error)
}

// GatewayInfo это касса в списке для абонента.
type GatewayInfo struct {
	Name  string
	Title string
}

// LimitError это «сумма вне пределов кассы» с самими пределами.
type LimitError struct {
	Min, Max int64 // копейки, 0 значит без предела
}

func (e *LimitError) Error() string { return ErrAmountLimits.Error() }
func (e *LimitError) Unwrap() error { return ErrAmountLimits }

// Gateways отдаёт кассы, которые видит абонент: включены, ключи заполнены. Порядок из настроек.
func (c *Core) Gateways() []GatewayInfo {
	var out []GatewayInfo
	for _, g := range c.gateways {
		if c.visible(g) {
			out = append(out, GatewayInfo{Name: g.Name(), Title: c.cfg.String(g.Name() + ".title")})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return c.cfg.Int(out[i].Name+".sort") < c.cfg.Int(out[j].Name+".sort")
	})
	return out
}

// telegramOnly это кассы, которые знают плательщика только по Telegram: звёзды платятся в Telegram, а донат Tribute
// сопоставляется по Telegram ID. Абоненту без Telegram они не показываются и не создают платёж: деньги не нашли бы его.
var telegramOnly = map[string]bool{"stars": true, "tribute": true}

// GatewaysFor отдаёт кассы, доступные этому абоненту: все видимые, а абоненту без Telegram без касс, привязанных к Telegram.
func (c *Core) GatewaysFor(u User) []GatewayInfo {
	var out []GatewayInfo
	for _, g := range c.Gateways() {
		if u.TgID == 0 && telegramOnly[g.Name] {
			continue
		}
		out = append(out, g)
	}
	return out
}

func (c *Core) visible(g Gateway) bool {
	return c.cfg.Bool(g.Name()+".enabled") && g.Configured()
}

func (c *Core) gateway(name string) (Gateway, bool) {
	for _, g := range c.gateways {
		if g.Name() == name {
			return g, true
		}
	}
	return nil, false
}

// Предел счетов на абонента: не больше payTries за payWindow.
const (
	payTries  = 5
	payWindow = 10 * time.Minute
)

// CreatePayment создаёт платёж «ожидает» и счёт в кассе.
func (c *Core) CreatePayment(ctx context.Context, userID int64, gateway string, amount int64) (Payment, Invoice, error) {
	return c.CreatePaymentFrom(ctx, userID, gateway, amount, "")
}

// PaymentExternalID отдаёт номер счёта платежа в кассе (его вернула касса при создании). Неизвестный платёж: пусто.
func (c *Core) PaymentExternalID(ctx context.Context, id int64) string {
	ext := ""
	_ = c.store.Tx(ctx, func(tx Tx) error {
		if p, err := tx.Payment(id); err == nil {
			ext = p.ExternalID
		}
		return nil
	})
	return ext
}

// PaymentSource отдаёт, откуда создан платёж (см. Payment.Source). Неизвестный платёж: пусто.
func (c *Core) PaymentSource(ctx context.Context, id int64) string {
	src := ""
	_ = c.store.Tx(ctx, func(tx Tx) error {
		if p, err := tx.Payment(id); err == nil {
			src = p.Source
		}
		return nil
	})
	return src
}

// CreatePaymentFrom как CreatePayment, но запоминает источник платежа: по нему касса возвращает абонента туда, откуда он пришёл.
func (c *Core) CreatePaymentFrom(ctx context.Context, userID int64, gateway string, amount int64, source string) (Payment, Invoice, error) {
	return c.createPayment(ctx, userID, gateway, amount, source, nil)
}

// createPayment создаёт платёж и счёт в кассе. С offer касса просит сохранить способ оплаты, а согласие
// на автоплатёж запоминается рядом с платежом: оно вступит в силу, только когда оплата пройдёт.
func (c *Core) createPayment(ctx context.Context, userID int64, gateway string, amount int64, source string, offer *ConsentOffer) (Payment, Invoice, error) {
	if err := c.asUser(ctx, userID, userAct{legal: true}, "", nil); err != nil {
		return Payment{}, Invoice{}, err
	}
	if err := c.topupAllowed(ctx, userID, offer); err != nil {
		return Payment{}, Invoice{}, err
	}
	g, ok := c.gateway(gateway)
	if !ok || !c.visible(g) {
		return Payment{}, Invoice{}, ErrNoGateway
	}
	if telegramOnly[gateway] {
		if u, err := c.store.User(ctx, userID); err != nil || u.TgID == 0 {
			if err != nil {
				return Payment{}, Invoice{}, err
			}
			return Payment{}, Invoice{}, ErrNoGateway
		}
	}
	plan, err := planPayment(g, offer, amount)
	if err != nil {
		return Payment{}, Invoice{}, err
	}
	amount = plan.amount
	min, max := c.cfg.Int(gateway+".min"), c.cfg.Int(gateway+".max")
	if amount <= 0 || (min > 0 && amount < min) || (max > 0 && amount > max) {
		return Payment{}, Invoice{}, &LimitError{Min: min, Max: max}
	}
	p := Payment{UserID: userID, Gateway: gateway, Amount: amount, Recurring: plan.recurring, Status: PayPending,
		CreatedAt: c.clock.Now(), Source: source}
	var u User
	tariff := ""
	err = c.tx(ctx, func(tx Tx) error {
		var err error
		if u, err = activeUser(tx, userID); err != nil {
			return err
		}
		if plan.recurring { // подписке кассы нужно описание для формы оплаты
			t, err := tx.Tariff(offer.TariffID)
			if err != nil {
				return err
			}
			tariff = t.Name
		}
		// Счета в кассе без предела позволяли бы наплодить их тысячи, и касса ограничила бы магазин.
		if err := countTry(tx, "pay:"+itoa(userID), payTries, payWindow, p.CreatedAt); err != nil {
			return err
		}
		if p.ID, err = tx.CreatePayment(p); err != nil {
			return err
		}
		if offer != nil {
			o := *offer
			o.PaymentID, o.UserID, o.CreatedAt = p.ID, userID, p.CreatedAt
			if err := tx.SaveOffer(o); err != nil {
				return err
			}
			return agreePrice(tx, o)
		}
		return nil
	})
	if err != nil {
		return p, Invoice{}, err
	}

	// Покупатель и описание подписки уходят только в запрос к кассе: в базе и в ответе ядра их нет.
	req := p
	req.Buyer = buyerOf(u)
	if plan.recurring {
		req.Description = c.subDescription(u.Lang, tariff)
	}
	inv, err := plan.create(ctx, req)
	if err != nil {
		c.log.Warn("касса не создала счёт", "gateway", gateway, "payment", p.ID, "err", err)
		_ = c.tx(ctx, func(tx Tx) error { _, err := tx.SetPaymentStatus(p.ID, PayPending, PayFailed); return err })
		return p, Invoice{}, ErrGatewayDown
	}
	p.ExternalID, p.ExtAmount, p.ExtCurrency = inv.ExternalID, inv.ExtAmount, inv.ExtCurrency
	err = c.tx(ctx, func(tx Tx) error { return tx.SetPaymentExt(p.ID, p.ExternalID, p.ExtAmount, p.ExtCurrency) })
	return p, inv, err
}

// Credit зачисляет оплату ровно один раз. Повтор вебхука и одновременная сверка ничего не добавят:
// платёж переводится в «оплачен» условным обновлением, а строка истории денег уникальна для платежа.
// Возврат или оспаривание оплаты (PayRefunded) отменяет зачисление, частичный возврат только сообщается админам.
func (c *Core) Credit(ctx context.Context, gateway string, ev GatewayEvent) error {
	if ev.SubState != "" {
		return c.subscriptionState(ctx, gateway, ev)
	}
	if ev.Status == PayPaid && ev.Subscription != "" {
		if handled, err := c.subscriptionCharge(ctx, gateway, ev); handled {
			return err
		}
	}
	switch ev.Status {
	case PayPaid:
	case PayRefunded:
		return c.reverse(ctx, gateway, ev)
	default:
		return nil
	}
	var credited, seen Payment
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		credited, seen, err = c.creditTx(tx, gateway, ev, c.clock.Now())
		return err
	})
	return c.afterCredit(ctx, gateway, ev, credited, seen, err)
}

// afterCredit доводит зачисление после транзакции creditTx (её итог в credited, seen и err): повтор уведомления
// ошибкой не считается, другая сумма это тревога админам, сохранённый способ включает автоплатёж, зачисленный
// платёж продлевает по согласию и покупает запомненный выбор.
func (c *Core) afterCredit(ctx context.Context, gateway string, ev GatewayEvent, credited, seen Payment, err error) error {
	if errors.Is(err, ErrDuplicate) && c.paidAlready(ctx, gateway, ev) {
		return nil // платёж уже оплачен: второй вебхук ничего не меняет
	}
	if errors.Is(err, ErrAmountMismatch) && seen.ID != 0 {
		c.amountAlert(ctx, seen, ev)
	}
	if err != nil {
		return err
	}
	if ev.Method != "" {
		c.saveMethod(ctx, gateway, ev)
	}
	if credited.ID != 0 {
		c.log.Info("платёж зачислен", "payment", credited.ID, "gateway", gateway, "amount", credited.Amount)
		c.afterRecurringCredit(ctx, credited)
		c.buyFromCart(ctx, credited.UserID)
	}
	return nil
}

// creditTx зачисляет платёж внутри транзакции. Отдаёт зачисленный платёж (пустой, если зачислять нечего)
// и найденный платёж, чтобы при неверной сумме было кому прислать тревогу.
func (c *Core) creditTx(tx Tx, gateway string, ev GatewayEvent, now time.Time) (Payment, Payment, error) {
	p, err := findPayment(tx, gateway, ev)
	if err != nil {
		return Payment{}, Payment{}, err
	}
	if p.Status == PayPaid || p.Status == PayRefunded {
		if p.Status == PayRefunded && p.PaidAt.IsZero() && sameExt(p, ev) == nil {
			return Payment{}, p, paidAfterRefund(tx, p, now)
		}
		return Payment{}, p, nil
	}
	if err := sameExt(p, ev); err != nil {
		return Payment{}, p, err
	}
	if PaidBefore(ev.ExtPaidAt, p) {
		// Касса провела оплату до создания платежа: это другой счёт с тем же номером (база восстановлена из бэкапа
		// или касса повторила старое уведомление). Не зачисляем, платёж ждёт.
		return Payment{}, p, fmt.Errorf("оплата по платежу %d проведена у кассы до его создания: %w", p.ID, ErrInvalid)
	}
	if ev.FeeInferred && p.Status == PayReview {
		// Касса уже сообщала по платежу другую сумму: сумме, выведенной по комиссии, не верим, платёж ждёт админа.
		return Payment{}, p, fmt.Errorf("касса уже сообщала по платежу другую сумму: %w", ErrAmountMismatch)
	}
	// Сумму без записи о том, сколько ждём, не зачисляем: сверять было бы не с чем. Сумму в другой валюте,
	// чем выставлен счёт, тоже: её не сравнить с суммой счёта.
	if p.ExtAmount <= 0 || ev.ExtAmount != p.ExtAmount || !sameCurrency(p, ev) {
		c.log.Warn("сумма оплаты не совпала", "payment", p.ID, "want", p.ExtAmount, "got", ev.ExtAmount,
			"currency", ev.ExtCurrency)
		return Payment{}, p, ErrAmountMismatch
	}
	ok, err := tx.MarkPaid(p.ID, ev.ExternalID, now)
	if errors.Is(err, ErrDuplicate) {
		// Этот номер кассы уже у другого платежа: касса прислала чужой номер. Это не «уже зачислено».
		return Payment{}, p, fmt.Errorf("номер оплаты %q уже у другого платежа: %w", ev.ExternalID, ErrInvalid)
	}
	if err != nil || !ok {
		return Payment{}, p, err
	}
	if _, err := credit(tx, now, entry{UserID: p.UserID, Amount: p.Amount, Reason: ReasonTopup,
		Ref: RefPayment, RefID: p.ID}); err != nil {
		return Payment{}, p, err
	}
	if err := c.welcomeBonus(tx, p.UserID, now); err != nil {
		return Payment{}, p, err
	}
	return p, p, c.afterTopup(tx, p, now)
}

// paidAlready отличает повтор вебхука от сбоя внутри зачисления: «уже зачислено» значит платёж оплачен
// или возвращён. Иначе касса получит ошибку и пришлёт вебхук снова.
func (c *Core) paidAlready(ctx context.Context, gateway string, ev GatewayEvent) bool {
	paid := false
	_ = c.tx(ctx, func(tx Tx) error {
		p, err := findPayment(tx, gateway, ev)
		paid = err == nil && (p.Status == PayPaid || p.Status == PayRefunded)
		return nil
	})
	return paid
}

// sameExt проверяет, что касса говорит о том же платеже, который она выдала при создании счёта.
// Иначе старое настоящее уведомление можно приложить к новому платежу с тем же нашим номером
// (база откатилась из бэкапа или две копии бота работают на одной кассе).
func sameExt(p Payment, ev GatewayEvent) error {
	if p.ExternalID != "" && ev.ExternalID != "" && ev.ExternalID != p.ExternalID {
		return fmt.Errorf("номер оплаты %q не совпал с номером платежа: %w", ev.ExternalID, ErrInvalid)
	}
	return nil
}

// sameCurrency проверяет, что оплата пришла в валюте счёта. Валюту сверяем, только если её знают и счёт, и касса.
func sameCurrency(p Payment, ev GatewayEvent) bool {
	return ev.ExtCurrency == "" || p.ExtCurrency == "" || strings.EqualFold(ev.ExtCurrency, p.ExtCurrency)
}

// amountAlert ставит платёж, оплаченный не на ту сумму, на проверку (PayReview) и сообщает о нём админам. Касса будет
// повторять уведомление, поэтому тревога уходит один раз на платёж. Пришедшая сумма пишется в валюте оплаты, если
// касса её сообщила. Сумма меньше нуля значит, что касса сумму не подтвердила: тревога говорит об этом и называет
// только ожидаемую сумму, а платёж ждёт дальше, сверка спросит о нём кассу. Ждёт и платёж, у которого ещё нет суммы
// счёта: сравнивать было не с чем.
func (c *Core) amountAlert(ctx context.Context, p Payment, ev GatewayEvent) {
	cur := p.ExtCurrency
	if ev.ExtCurrency != "" {
		cur = strings.ToUpper(ev.ExtCurrency)
	}
	now := c.clock.Now()
	_ = c.tx(ctx, func(tx Tx) error {
		if ev.ExtAmount >= 0 && p.ExtAmount > 0 {
			if _, err := tx.MarkReview(p.ID); err != nil {
				return err
			}
		}
		first, err := tx.AddNotice(p.UserID, "amount_mismatch", itoa(p.ID), now)
		if err != nil || !first {
			return err
		}
		key, vars := "admin.amount_mismatch", map[string]string{"payment": itoa(p.ID), "user_id": itoa(p.UserID),
			"gateway": p.Gateway, "want": extMoney(p.ExtAmount, p.ExtCurrency)}
		if ev.ExtAmount < 0 {
			key = "admin.amount_unconfirmed"
		} else {
			vars["got"] = extMoney(ev.ExtAmount, cur)
		}
		err = enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: key, Vars: vars}, now)
		if err != nil {
			return err
		}
		// Абонент тоже узнаёт, что платёж не потерялся, а ждёт проверки админом.
		return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.pay_review",
			Vars: map[string]string{"payment_id": itoa(p.ID), "gateway": p.Gateway}}, now)
	})
}

func findPayment(tx Tx, gateway string, ev GatewayEvent) (Payment, error) {
	if ev.PaymentID != 0 {
		p, err := tx.Payment(ev.PaymentID)
		if err == nil && p.Gateway != gateway {
			return p, ErrNotFound
		}
		return p, err
	}
	if ev.ExternalID == "" {
		return Payment{}, ErrNotFound
	}
	return tx.PaymentByExt(gateway, ev.ExternalID)
}

// afterTopup сообщает абоненту и админам о пополнении. Деньги списания автоплатежа сразу идут на продление:
// абонент узнаёт о нём сообщением о продлении или о том, что продлить не вышло (renewAttempt, renewSubscription).
// У первого платежа подписки кассы та же отметка, «Баланс пополнен» о нём пишет firstChargeTx.
func (c *Core) afterTopup(tx Tx, p Payment, now time.Time) error {
	amount := strconv.FormatInt(p.Amount, 10)
	if !p.Recurring {
		if err := enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.topup", Vars: map[string]string{"amount": amount}}, now); err != nil {
			return err
		}
	}
	return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.payment",
		Vars: map[string]string{"user_id": strconv.FormatInt(p.UserID, 10), "amount": amount, "gateway": p.Gateway}}, now)
}

// keptOnBalance говорит абоненту, что деньги списания автоплатежа остались на балансе: подписку уже продлили
// другим путём. О списании без отметки автоплатежа абонент уже узнал как о пополнении (afterTopup).
func keptOnBalance(tx Tx, paymentID int64, now time.Time) error {
	p, err := tx.Payment(paymentID)
	if err != nil || !p.Recurring {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.topup",
		Vars: map[string]string{"amount": strconv.FormatInt(p.Amount, 10)}}, now)
}

// ReconcilePayments сверяет зависшие платежи с кассами: оплаченный зачисляется, просроченный помечается «истёк».
// Срок жизни платежа в часах берётся из настройки pay.pending_hours. Оплаченный не на ту сумму уходит на проверку
// (amountAlert), и сверка его больше не видит. Платёж подписки кассы, по которой касса уже списала без уведомления,
// истекает без сообщения абоненту: деньги у него списаны, админы об этом знают (subPaymentSeen), а позднее
// уведомление его зачислит. Потом ищет потерянные уведомления о продлении подписок, которые ведёт касса
// (reconcileSubs). Касса на вопрос о просроченном платеже не ответила: он ждёт её ещё lastAskWait, деньги важнее срока.
func (c *Core) ReconcilePayments(ctx context.Context) (int, error) {
	now := c.clock.Now()
	list, err := c.store.PendingPayments(ctx, now.Add(-time.Minute))
	if err != nil {
		return 0, err
	}
	ttl := time.Duration(c.cfg.Int("pay.pending_hours")) * time.Hour
	credited := 0
	for _, p := range list {
		charged, silent := false, false
		g, ok := c.gateway(p.Gateway)
		if ok && p.ExternalID != "" {
			ev, err := g.Status(ctx, p)
			switch {
			case err != nil:
				c.statusFailed("касса не ответила на сверку", p, err)
				silent = !errors.Is(err, ErrOtherInvoice)
			case c.subPayment(p):
				if c.subPaymentSeen(ctx, p, ev, true) {
					continue
				}
				charged = ev.ChargedUnseen || ev.Status == PayPaid
			case ev.Status == PayPaid:
				ev.PaymentID = p.ID
				if err := c.Credit(ctx, p.Gateway, ev); err != nil {
					c.log.Warn("сверка не зачислила", "payment", p.ID, "err", err)
					continue
				}
				credited++
				continue
			}
		}
		if ttl > 0 && now.Sub(p.CreatedAt) > ttl {
			if err := c.tx(ctx, func(tx Tx) error {
				if silent {
					if wait, err := askAgain(tx, p.ID, now); err != nil || wait {
						return err
					}
				}
				return c.expirePayment(tx, p, !charged, now)
			}); err != nil {
				return credited, err
			}
		}
	}
	c.reconcileSubs(ctx)
	return credited, nil
}

// lastAskWait это сколько платёж после своего срока ждёт кассу, которая не отвечает. Бот мог простоять дольше срока,
// а абонент заплатить. Дольше не ждём: у кассы может вовсе не быть ключа для проверки.
const lastAskWait = 24 * time.Hour

// askAgain говорит, что просроченный платёж ещё ждёт ответа кассы. Отсчёт идёт с первого вопроса без ответа после срока.
func askAgain(tx Tx, paymentID int64, now time.Time) (bool, error) {
	key := "paylast:" + itoa(paymentID)
	_, until, err := tx.Limit(key)
	if err != nil {
		return false, err
	}
	if until.IsZero() {
		return true, tx.SetLimit(key, 1, now.Add(lastAskWait))
	}
	return now.Before(until), nil
}

// expirePayment помечает платёж «истёк», а с notify говорит об этом абоненту, чтобы он не ждал зачисления молча.
func (c *Core) expirePayment(tx Tx, p Payment, notify bool, now time.Time) error {
	changed, err := tx.SetPaymentStatus(p.ID, PayPending, PayExpired)
	if err != nil || !changed || !notify {
		return err
	}
	vars := map[string]string{"amount": strconv.FormatInt(p.Amount, 10), "gateway": p.Gateway, "payment_id": strconv.FormatInt(p.ID, 10)}
	return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.pay_expired", Vars: vars}, now)
}

// CheckPayment проверяет платёж перед оплатой, когда касса спрашивает «можно?» (pre_checkout_query у Stars):
// платёж наш, ещё ожидает и сумма та.
func (c *Core) CheckPayment(ctx context.Context, userID int64, gateway string, paymentID, extAmount int64) error {
	var p Payment
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		p, err = tx.Payment(paymentID)
		return err
	})
	if err != nil {
		return err
	}
	if p.UserID != userID || p.Gateway != gateway || p.Status != PayPending {
		return ErrNotFound
	}
	if p.ExtAmount != extAmount {
		return ErrAmountMismatch
	}
	return nil
}

// ConfirmPayment подтверждает ручной платёж от имени админа: деньги пришли на реквизиты. Работает только для ручной
// кассы, платежи настоящих касс зачисляет сама касса. Право проверяется в той же транзакции, что и зачисление:
// отключённый помощник не успеет зачислить. Повтор держит номер платежа: деньги зачисляются ровно один раз,
// на повторное нажатие ErrAlreadyPaid (админка говорит «уже зачислен»), в журнал повтор не пишется.
func (c *Core) ConfirmPayment(ctx context.Context, actor Actor, paymentID int64) error {
	var credited Payment
	err := c.asAdmin(ctx, actor, PermGrant, "payment.confirm", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		p, err := tx.Payment(paymentID)
		if err != nil {
			return "", nil, err
		}
		if p.Gateway != "manual" {
			return "", nil, ErrForbidden
		}
		if credited, _, err = c.creditTx(tx, "manual", GatewayEvent{PaymentID: p.ID, ExtAmount: p.ExtAmount, Status: PayPaid}, now); err != nil {
			return "", nil, err
		}
		if credited.ID == 0 {
			return "", nil, ErrAlreadyPaid
		}
		if err := c.helperMoney(ctx, tx, a, "payment.confirm", p.UserID, p.Amount, now); err != nil {
			return "", nil, err
		}
		return itoa(p.ID), map[string]string{"amount": itoa(p.Amount)}, nil
	})
	if errors.Is(err, ErrDuplicate) {
		return ErrAlreadyPaid
	}
	if err == nil {
		c.buyFromCart(ctx, credited.UserID)
	}
	return err
}

// CreditOwn зачисляет оплату, которую абонент прислал сам (Stars через бота): платёж должен быть его.
func (c *Core) CreditOwn(ctx context.Context, userID int64, gateway string, ev GatewayEvent) error {
	if err := c.ownPayment(ctx, userID, ev.PaymentID); err != nil {
		return err
	}
	return c.Credit(ctx, gateway, ev)
}

// ownPayment проверяет, что платёж принадлежит абоненту. Чужой выглядит как несуществующий.
func (c *Core) ownPayment(ctx context.Context, userID, paymentID int64) error {
	return c.store.Tx(ctx, func(tx Tx) error {
		p, err := tx.Payment(paymentID)
		if err != nil || p.UserID != userID {
			return ErrNotFound
		}
		return nil
	})
}

// topupAllowed пропускает пополнение при выключенном балансе только под покупку: есть запомненный выбор или это
// автоплатёж. Пополнять баланс на свою сумму без раздела баланса нельзя.
func (c *Core) topupAllowed(ctx context.Context, userID int64, offer *ConsentOffer) error {
	if offer != nil || c.Feature(FeatureBalance) {
		return nil
	}
	return c.store.Tx(ctx, func(tx Tx) error {
		_, err := tx.PendingBuy(userID)
		if errors.Is(err, ErrNotFound) {
			return ErrFeatureOff
		}
		return err
	})
}
