package core

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxRejectReason это предел причины отказа по заявке на вывод, знаков.
const MaxRejectReason = 500

// WithdrawFilter это фильтр списка заявок на вывод. Нулевые поля не фильтруют. Number ищет и номер заявки,
// и Telegram ID абонента.
type WithdrawFilter struct {
	ID             int64 // только заявка с этим номером
	Status         WithdrawStatus
	Number         int64
	UsernamePrefix string // начало @username без @, без учёта регистра
	After          int64  // курсор: только заявки с id меньше
}

// WithdrawRow это заявка с абонентом для списка админки. В списке реквизиты маской (maskDetails).
type WithdrawRow struct {
	Withdrawal Withdrawal
	TgID       int64
	Username   string
	Email      string
}

// WithdrawCard это заявка для карточки админки: реквизиты целиком и деньги абонента за друзей.
type WithdrawCard struct {
	Row   WithdrawRow
	Money RefMoney
}

// maskDetails прячет реквизиты в списке: видны только последние 4 знака, по ним владелец узнаёт карту или телефон.
func maskDetails(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= 4 {
		return "••••"
	}
	return "•••• " + string(r[len(r)-4:])
}

// withdrawFilter разбирает фильтр админки: статус из известных, текст поиска числом (номер заявки или Telegram ID)
// или началом имени абонента.
func withdrawFilter(status, query string, cursor int64) (WithdrawFilter, error) {
	f := WithdrawFilter{Status: WithdrawStatus(status), After: cursor}
	switch f.Status {
	case "", WithdrawOpen, WithdrawPaid, WithdrawRejected, WithdrawCanceled:
	default:
		return f, ErrInvalid
	}
	q := strings.TrimSpace(query)
	if n, err := strconv.ParseInt(q, 10, 64); err == nil && n > 0 {
		f.Number = n
	} else if q != "" {
		f.UsernamePrefix = strings.ToLower(strings.TrimPrefix(q, "@"))
	}
	return f, nil
}

// Withdrawals отдаёт заявки на вывод страницами по PageSize, новые первыми, с фильтром по статусу и поиском.
// Нужно право grant: заявки это деньги и личные данные. Реквизиты в списке маской.
func (c *Core) Withdrawals(ctx context.Context, actor Actor, status, query string, cursor int64) (Page[WithdrawRow], error) {
	var page Page[WithdrawRow]
	if _, err := c.readAs(ctx, actor, PermGrant, "withdraw.list"); err != nil {
		return page, err
	}
	f, err := withdrawFilter(status, query, cursor)
	if err != nil {
		return page, err
	}
	rows, err := c.store.Withdrawals(ctx, f, PageSize+1)
	if err != nil {
		return page, err
	}
	if len(rows) > PageSize {
		rows = rows[:PageSize]
		page.Next = rows[PageSize-1].Withdrawal.ID
	}
	for i := range rows {
		rows[i].Withdrawal.Details = maskDetails(rows[i].Withdrawal.Details)
	}
	page.Items = rows
	return page, nil
}

// WithdrawalCard отдаёт заявку целиком, с реквизитами, и деньги абонента за друзей. Нужно право grant.
func (c *Core) WithdrawalCard(ctx context.Context, actor Actor, id int64) (WithdrawCard, error) {
	var card WithdrawCard
	if _, err := c.readAs(ctx, actor, PermGrant, "withdraw.card"); err != nil {
		return card, err
	}
	rows, err := c.store.Withdrawals(ctx, WithdrawFilter{ID: id}, 1)
	if err != nil {
		return card, err
	}
	if len(rows) == 0 {
		return card, ErrNotFound
	}
	card.Row = rows[0]
	card.Money, err = c.refMoney(ctx, card.Row.Withdrawal.UserID)
	return card, err
}

// TakeWithdraw берёт открытую заявку в выплату: дальше владелец переводит деньги вне бота, а абонент заявку уже
// не отменяет. Деньги не двигаются, заявка остаётся открытой до «Выплачено» или отказа. Уже взятая отдаётся как
// есть, решённая или отменённая даёт ErrWithdrawDecided. Право grant, журнал в той же транзакции без реквизитов.
func (c *Core) TakeWithdraw(ctx context.Context, actor Actor, id int64) (Withdrawal, error) {
	var out Withdrawal
	err := c.asAdmin(ctx, actor, PermGrant, "withdraw.take", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		w, err := tx.Withdrawal(id)
		if err != nil {
			return "", nil, err
		}
		if w.Status != WithdrawOpen {
			return "", nil, ErrWithdrawDecided
		}
		if w.TakenAt.IsZero() {
			ok, err := tx.TakeWithdrawal(id, now)
			if err != nil {
				return "", nil, err
			}
			if !ok {
				return "", nil, ErrWithdrawDecided
			}
			if w, err = tx.Withdrawal(id); err != nil {
				return "", nil, err
			}
		}
		out = w
		return userTarget(w.UserID), map[string]string{"id": itoa(w.ID), "amount": itoa(w.Amount)}, nil
	})
	return out, err
}

// PayWithdraw отмечает заявку выплаченной: владелец перевёл деньги вне бота, замороженная сумма уходит навсегда.
// Право grant, журнал в той же транзакции без реквизитов, абонент получает уведомление. Деньги двинул помощник:
// владелец получает тревогу, как при любом денежном действии помощника.
func (c *Core) PayWithdraw(ctx context.Context, actor Actor, id int64) (Withdrawal, error) {
	return c.decideWithdraw(ctx, actor, "withdraw.paid", Withdrawal{ID: id, Status: WithdrawPaid})
}

// RejectWithdraw отказывает по заявке с причиной (1..MaxRejectReason знаков): сумма возвращается на баланс строкой
// истории, абонент получает уведомление с причиной. Право и журнал как у PayWithdraw.
func (c *Core) RejectWithdraw(ctx context.Context, actor Actor, id int64, reason string) (Withdrawal, error) {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n == 0 || n > MaxRejectReason || !utf8.ValidString(reason) {
		return Withdrawal{}, ErrWithdrawNoReason
	}
	return c.decideWithdraw(ctx, actor, "withdraw.reject", Withdrawal{ID: id, Status: WithdrawRejected, Reason: reason})
}

// decideWithdraw закрывает заявку решением админа d (Status и Reason) и пишет журнал, уведомление абоненту
// и тревогу о деньгах помощника в одной транзакции.
func (c *Core) decideWithdraw(ctx context.Context, actor Actor, action string, d Withdrawal) (Withdrawal, error) {
	var out Withdrawal
	err := c.asAdmin(ctx, actor, PermGrant, action, func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		w, err := tx.Withdrawal(d.ID)
		if err != nil {
			return "", nil, err
		}
		w.Status, w.Reason, w.AdminTg, w.DecidedAt = d.Status, d.Reason, a.TgID, now
		if err := settleWithdrawal(tx, w, now); err != nil {
			return "", nil, err
		}
		out = w
		details := map[string]string{"id": itoa(w.ID), "amount": itoa(w.Amount)}
		if w.Reason != "" {
			details["reason"] = w.Reason
		}
		return userTarget(w.UserID), details, c.helperMoney(ctx, tx, a, action, w.UserID, w.Amount, now)
	})
	return out, err
}

// settleWithdrawal закрывает открытую заявку решением w (выплата или отказ с причиной) и пишет абоненту уведомление
// о решении. Решает админ (decideWithdraw) или возврат платежа без админа (rejectOpen).
func settleWithdrawal(tx Tx, w Withdrawal, now time.Time) error {
	if err := closeWithdrawal(tx, w, now); err != nil {
		return err
	}
	vars := map[string]string{"amount": itoa(w.Amount)}
	key := "notify.withdraw_paid"
	if w.Status == WithdrawRejected {
		key, vars["reason"] = "notify.withdraw_rejected", w.Reason
	}
	return enqueueNotify(tx, NotifyTask{UserID: w.UserID, Key: key, Vars: vars}, now)
}
