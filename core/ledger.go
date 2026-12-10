package core

import (
	"fmt"
	"time"
)

// RefType это вид события, к которому привязано движение денег. Бывают только константы ниже: вид, которого нет
// в moneyRules, credit и debit не пропускают.
type RefType string

const (
	RefPayment    RefType = "payment"     // пополнение кассой, RefID платёж
	RefRefund     RefType = "refund"      // возврат платежа кассой забирает деньги с баланса, RefID платёж
	RefGift       RefType = "gift"        // покупка подарка, RefID подарок
	RefGiftRefund RefType = "gift_refund" // цена подарка обратно покупателю, RefID подарок
	RefRefWelcome RefType = "ref_welcome" // бонус приглашённому, RefID он сам
	RefRefBuy     RefType = "ref_buy"     // процент пригласившему с покупки, RefID строка покупки
	RefRefGift    RefType = "ref_gift"    // процент пригласившему с подарка, RefID подарок
	RefTariff     RefType = "tariff"      // покупка срока тарифа
	RefTrial      RefType = "trial"       // платный пробный период
	RefDevice     RefType = "device"      // докупка устройства
	RefTraffic    RefType = "traffic"     // докупка трафика
	RefPromo      RefType = "promo"       // денежный промокод
	RefPlanCancel RefType = "plan_cancel" // возврат за отменённую смену тарифа
	RefAdmin      RefType = ""            // ручная правка админа: так она записана в истории с самого начала
	RefImport     RefType = "import"      // баланс из чужого бота при переезде, ключ bot:<бот>:<исходный id>
	// Заявка на вывод денег за друзей списывает сумму с баланса (заморозка), отмена или отказ возвращают её.
	// RefID у обоих заявка, поэтому деньги заявки уходят и возвращаются по одному разу.
	RefWithdraw     RefType = "withdraw"
	RefWithdrawBack RefType = "withdraw_back"
	// Возврат платежа друга снимает с пригласившего бонус за этот платёж, RefID платёж друга.
	RefRefBack RefType = "ref_back"
	// Возврат платежа приглашённого, после которого его оплаты ниже порога, снимает его приветственный бонус,
	// RefID он сам: снимается один раз, как и начисляется.
	RefRefWelcomeBack RefType = "ref_welcome_back"
)

// repeatBy это чем у вида движения держится «ровно один раз».
type repeatBy int

const (
	// byRef: номер события RefID, уникальный индекс ledger_ref. Без номера запись не проходит.
	byRef repeatBy = iota + 1
	// byKey: ключ Key у абонента, уникальный индекс ledger_key: ключ запроса или событие, которое вызвало покупку.
	// Без ключа запись не проходит.
	byKey
)

// moneyRule говорит, с какой причиной и в какую сторону бывает движение этого вида и чем держится его повтор.
type moneyRule struct {
	reason        Reason
	credit, debit bool
	repeat        repeatBy
}

// moneyRules это все виды движений денег. Знак у каждого один, кроме правки админа: её направление выбирает админ.
var moneyRules = map[RefType]moneyRule{
	RefPayment:    {reason: ReasonTopup, credit: true, repeat: byRef},
	RefRefund:     {reason: ReasonRefund, debit: true, repeat: byRef},
	RefGift:       {reason: ReasonBuy, debit: true, repeat: byRef},
	RefGiftRefund: {reason: ReasonRefund, credit: true, repeat: byRef},
	RefRefWelcome: {reason: ReasonReferral, credit: true, repeat: byRef},
	RefRefBuy:     {reason: ReasonReferral, credit: true, repeat: byRef},
	RefRefGift:    {reason: ReasonReferral, credit: true, repeat: byRef},
	RefTariff:     {reason: ReasonBuy, debit: true, repeat: byKey},
	RefTrial:      {reason: ReasonBuy, debit: true, repeat: byKey},
	RefDevice:     {reason: ReasonBuy, debit: true, repeat: byKey},
	RefTraffic:    {reason: ReasonBuy, debit: true, repeat: byKey},
	RefPromo:      {reason: ReasonPromo, credit: true, repeat: byKey},
	RefPlanCancel: {reason: ReasonRefund, credit: true, repeat: byKey},
	RefAdmin:      {reason: ReasonAdmin, credit: true, debit: true, repeat: byKey},
	RefImport:     {reason: ReasonImport, credit: true, repeat: byKey},

	RefWithdraw:     {reason: ReasonWithdraw, debit: true, repeat: byRef},
	RefWithdrawBack: {reason: ReasonRefund, credit: true, repeat: byRef},
	RefRefBack:      {reason: ReasonRefBack, debit: true, repeat: byRef},

	RefRefWelcomeBack: {reason: ReasonRefund, debit: true, repeat: byRef},
}

// Ключи повтора видов без номера события. Ключ живёт у абонента: у разных абонентов он может совпадать.
const (
	keyPaidTrial  = "paid"        // платный пробный один на абонента
	keyAfterTrial = "after_trial" // тариф после платного пробного включается один раз
)

// idKey это ключ движения по номеру записи. Нулевой номер даёт пустой ключ: такая запись не пройдёт.
func idKey(id int64) string {
	if id == 0 {
		return ""
	}
	return itoa(id)
}

// requestKey это ключ движения по ключу запроса kind (как у seen и claim). Пустой ключ запроса даёт пустой ключ:
// такая запись не пройдёт.
func requestKey(kind, key string) string {
	if key == "" {
		return ""
	}
	return kind + ":" + key
}

// entry это движение денег для credit и debit. Сумма всегда больше нуля: знак задаёт функция.
type entry struct {
	UserID  int64
	Amount  int64
	Reason  Reason
	Ref     RefType
	RefID   int64
	AdminID int64
	Key     string
	Comment string
}

// credit зачисляет деньги на баланс и пишет строку истории в той же транзакции.
func credit(tx Tx, now time.Time, e entry) (LedgerEntry, error) {
	return post(tx, now, e, false)
}

// debit списывает деньги с баланса и пишет строку истории в той же транзакции. Денег меньше суммы: ErrNotEnoughMoney.
func debit(tx Tx, now time.Time, e entry) (LedgerEntry, error) {
	return post(tx, now, e, true)
}

// post это единственное место, которое пишет историю денег и меняет баланс. Сначала сверяет запись с moneyRules:
// неверная причина, знак или ключ это ошибка в коде ядра, а не в данных, поэтому ErrInternal.
func post(tx Tx, now time.Time, e entry, out bool) (LedgerEntry, error) {
	if e.Amount == 0 {
		return LedgerEntry{}, ErrZeroAmount
	}
	if err := checkRule(e, out); err != nil {
		return LedgerEntry{}, err
	}
	amount := e.Amount
	if out {
		amount = -amount
	}
	u, err := tx.User(e.UserID)
	if err != nil {
		return LedgerEntry{}, err
	}
	if u.Balance+amount < 0 {
		return LedgerEntry{}, ErrNotEnoughMoney
	}
	l := LedgerEntry{UserID: e.UserID, Amount: amount, Reason: e.Reason, RefType: e.Ref, RefID: e.RefID,
		AdminID: e.AdminID, Key: e.Key, Comment: e.Comment, CreatedAt: now}
	if l.ID, err = tx.AddLedger(l); err != nil {
		return LedgerEntry{}, err
	}
	return l, nil
}

func checkRule(e entry, out bool) error {
	r, ok := moneyRules[e.Ref]
	dir := "зачисление"
	if out {
		dir = "списание"
	}
	switch {
	case !ok:
		return fmt.Errorf("деньги: вида %q нет: %w", e.Ref, ErrInternal)
	case e.Amount < 0:
		return fmt.Errorf("деньги: %s %q с отрицательной суммой: %w", dir, e.Ref, ErrInternal)
	case e.Reason != r.reason:
		return fmt.Errorf("деньги: у вида %q причина %q, а не %q: %w", e.Ref, r.reason, e.Reason, ErrInternal)
	case out && !r.debit, !out && !r.credit:
		return fmt.Errorf("деньги: %s %q не бывает: %w", dir, e.Ref, ErrInternal)
	case r.repeat == byRef && (e.RefID == 0 || e.Key != ""):
		return fmt.Errorf("деньги: %q держит повтор номером события, а не ключом: %w", e.Ref, ErrInternal)
	case r.repeat != byRef && e.RefID != 0:
		return fmt.Errorf("деньги: %q держит повтор ключом, а не номером: %w", e.Ref, ErrInternal)
	case r.repeat == byKey && e.Key == "":
		return fmt.Errorf("деньги: %q без ключа повтора: %w", e.Ref, ErrInternal)
	}
	return nil
}
