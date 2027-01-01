package core

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

// Credit и Debit открывают credit и debit для внешних тестов ядра (пакет core_test).
var (
	Credit = credit
	Debit  = debit
)

// Entry это движение денег для Credit и Debit.
type Entry = entry

// Repeat говорит, чем держится повтор вида движения денег.
type Repeat = repeatBy

const (
	RepeatRef = byRef
	RepeatKey = byKey
)

// MoneyRule это строка таблицы видов движений денег: причина и разрешённые стороны.
type MoneyRule struct {
	Reason        Reason
	Credit, Debit bool
	Repeat        Repeat
}

// MoneyRules открывает таблицу видов движений денег.
func MoneyRules() map[RefType]MoneyRule {
	out := map[RefType]MoneyRule{}
	for k, r := range moneyRules {
		out[k] = MoneyRule{Reason: r.reason, Credit: r.credit, Debit: r.debit, Repeat: r.repeat}
	}
	return out
}

// SyncSub открывает syncSub: тест зовёт синхронизацию повторно, как если бы ответ панели потерялся.
func (c *Core) SyncSub(ctx context.Context, subID int64) error { return c.syncSub(ctx, subID) }

// Backoff открывает backoff.
var Backoff = backoff

// MaxPromoMoney открывает предел суммы денежного промокода для тестов.
const MaxPromoMoney = maxPromoMoney

// ReadKeyInput открывает проверку имени и адреса ключа чтения для fuzz-теста.
var ReadKeyInput = readKeyInput

// AsActor собирает Actor из Telegram ID для внешних тестов ядра. В рабочем коде Actor выдают только входы ядра.
func AsActor(tg int64) Actor { return actorOf(tg) }

// testKeys нумерует ключи повтора для входов без ключа в тестах ядра.
var testKeys atomic.Int64

// testKey это новый ключ повтора: у каждого вызова свой, как у нового нажатия.
func testKey() string { return fmt.Sprintf("test-key-%012d", testKeys.Add(1)) }

// Buy покупает тариф с баланса как BuyOrRemember, но без цены с экрана и без корзины: денег не хватило,
// ошибка NeedMoney. Ключ повтора у каждого вызова новый. Рабочий код покупает только через BuyOrRemember.
func (c *Core) Buy(ctx context.Context, userID, tariffID int64, days int) (Subscription, error) {
	var out Subscription
	key := testKey()
	err := c.asUser(ctx, userID, userAct{kind: "buy", legal: true, active: true}, key, func(tx Tx, _ User, now time.Time) (bool, error) {
		var err error
		if out, err = c.buyTx(tx, userID, tariffID, days, requestKey("buy", key), now); err != nil {
			return false, err
		}
		if err := buyReceipt(tx, userID, days, out, now); err != nil {
			return false, err
		}
		return true, tx.DeletePendingBuy(userID)
	})
	return out, err
}

// BuyTraffic и BuyDevice это докупки с новым ключом повтора на каждый вызов. BuyTraffic платит цену пакета
// из настройки, которую сейчас показал бы экран.
func (c *Core) BuyTraffic(ctx context.Context, userID, gb int64) (Subscription, error) {
	sub, _, err := c.buyTraffic(ctx, userID, gb, trafficPacks(c.cfg.String("addons.traffic"))[gb], testKey())
	return sub, err
}

// BuyDevice платит за устройство цену, которую сейчас показал бы экран.
func (c *Core) BuyDevice(ctx context.Context, userID int64) (Subscription, error) {
	offer, err := c.Addons(ctx, userID)
	if err != nil {
		return Subscription{}, err
	}
	sub, _, err := c.buyDevice(ctx, userID, offer.DevicePrice, testKey())
	return sub, err
}

// CancelPlan отменяет ждущую смену тарифа с новым ключом повтора.
func (c *Core) CancelPlan(ctx context.Context, userID int64) error {
	_, err := c.CancelPlanOnce(ctx, userID, testKey())
	return err
}

// AdminAdjust и GrantDays это правка баланса и выдача дней с новым ключом повтора на каждый вызов.
func (c *Core) AdminAdjust(ctx context.Context, actor Actor, userID, amount int64, comment string) (LedgerEntry, error) {
	return c.adminAdjust(ctx, actor, userID, amount, comment, testKey())
}

func (c *Core) GrantDays(ctx context.Context, actor Actor, userID int64, days int) (Subscription, error) {
	return c.grantDays(ctx, actor, userID, days, testKey())
}

// ConfirmManual подтверждает ручной платёж, повтор молча ничего не делает.
func (c *Core) ConfirmManual(ctx context.Context, actor Actor, paymentID int64) error {
	err := c.ConfirmPayment(ctx, actor, paymentID)
	if errors.Is(err, ErrAlreadyPaid) {
		return nil
	}
	return err
}

// NotifyUser ставит абоненту уведомление по ключу так же, как его ставят сценарии ядра: в Telegram и письмом
// по выбору абонента.
func (c *Core) NotifyUser(ctx context.Context, userID int64, key string) error {
	return c.tx(ctx, func(tx Tx) error {
		return enqueueNotify(tx, NotifyTask{UserID: userID, Key: key}, c.clock.Now())
	})
}

// Seen и Claim открывают проверку и отметку ключа повтора.
var (
	Seen  = seen
	Claim = claim
)

// HSL открывает перевод #rrggbb в HSL для проверок палитры: тон в градусах, насыщенность и светлота от 0 до 1.
// Неразобранный цвет даёт нули.
func HSL(hex string) (h, s, l float64) {
	c, _ := parseHex(hex)
	x := c.hsl()
	return x.h, x.s, x.l
}
