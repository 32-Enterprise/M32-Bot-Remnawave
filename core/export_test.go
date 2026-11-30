package core

import "context"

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
	RepeatRef     = byRef
	RepeatKey     = byKey
	RepeatRequest = byRequest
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

// AsActor собирает Actor из Telegram ID для внешних тестов ядра. В рабочем коде Actor выдают только входы ядра.
func AsActor(tg int64) Actor { return actorOf(tg) }
