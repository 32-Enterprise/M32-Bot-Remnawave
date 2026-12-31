package core

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxDetails это предел реквизитов в заявке на вывод, знаков после обрезки пробелов по краям.
const MaxDetails = 200

// WithdrawOn говорит, что абоненты могут выводить деньги за друзей: приглашения включены, бонус за друга деньгами
// и владелец включил ref.withdraw.
func (c *Core) WithdrawOn() bool {
	return c.Feature(FeatureReferrals) && c.RefReward() == RefRewardMoney && c.cfg.Bool("ref.withdraw")
}

// WithdrawMin это наименьшая сумма вывода, копейки. Меньше копейки не бывает.
func (c *Core) WithdrawMin() int64 { return max(c.cfg.Int("ref.withdraw_min"), 1) }

// CleanDetails обрезает реквизиты абонента по краям и проверяет их: 1..MaxDetails знаков UTF-8 без управляющих
// и невидимых знаков (кроме перевода строки), чтобы владелец видел ровно то, что написано. Иначе ErrWithdrawDetails.
// Бот проверяет реквизиты этим же правилом до подтверждения заявки.
func CleanDetails(raw string) (string, error) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	n := utf8.RuneCountInString(s)
	if !utf8.ValidString(s) || n < 1 || n > MaxDetails || strings.ContainsFunc(s, hiddenRune) {
		return "", ErrWithdrawDetails
	}
	return s, nil
}

// hiddenRune это знак, которого не видно в тексте: управляющий (кроме перевода строки) или форматный, например
// смена направления письма.
func hiddenRune(r rune) bool {
	return r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r))
}

// RequestWithdraw оставляет заявку абонента на вывод amount копеек на реквизиты details по ключу повтора. Сумма
// не меньше порога и не больше того, что можно вывести (RefMoney.Available). В той же транзакции сумма списывается
// с баланса строкой «заявка на вывод»: до решения её нельзя потратить. Открытая заявка у абонента одна. Владелец
// узнаёт о заявке в теме платежей, реквизиты в событие не идут. Повтор с тем же ключом отдаёт ту же заявку.
func (c *Core) RequestWithdraw(ctx context.Context, userID, amount int64, details, key string) (Withdrawal, error) {
	if !c.WithdrawOn() {
		return Withdrawal{}, ErrWithdrawOff
	}
	details, err := CleanDetails(details)
	if err != nil {
		return Withdrawal{}, err
	}
	if amount < c.WithdrawMin() {
		return Withdrawal{}, ErrWithdrawMin
	}
	var out Withdrawal
	err = c.asUser(ctx, userID, userAct{kind: "withdraw", active: true}, key, func(tx Tx, u User, now time.Time) (bool, error) {
		if _, err := tx.OpenWithdrawal(userID); err == nil {
			return false, ErrWithdrawOpen
		} else if !errors.Is(err, ErrNotFound) {
			return false, err
		}
		m, err := c.refMoneyTx(tx, userID, now)
		if err != nil {
			return false, err
		}
		if amount > m.Available {
			return false, ErrWithdrawTooMuch
		}
		out = Withdrawal{UserID: userID, Amount: amount, Details: details, Status: WithdrawOpen, CreatedAt: now}
		if out.ID, err = tx.CreateWithdrawal(out); errors.Is(err, ErrDuplicate) {
			return false, ErrWithdrawOpen
		} else if err != nil {
			return false, err
		}
		if _, err := debit(tx, now, entry{UserID: userID, Amount: amount, Reason: ReasonWithdraw, Ref: RefWithdraw,
			RefID: out.ID}); err != nil {
			return false, err
		}
		return true, enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.withdraw_new",
			Vars: withdrawVars(u, out)}, now)
	})
	if errors.Is(err, errReplayed) {
		return c.lastWithdrawal(ctx, userID)
	}
	return out, err
}

// WithdrawHistory это сколько последних заявок видит абонент в «Друзьях».
const WithdrawHistory = 5

// UserWithdraw это вывод денег за друзей глазами абонента. On: можно оставить заявку. Open: открытая заявка,
// её можно отменить и при выключенном выводе. History: последние заявки, новые первыми, с открытой. Реквизиты
// в заявках маской из последних 4 знаков: по ним абонент узнаёт карту, целиком они нужны только владельцу.
type UserWithdraw struct {
	On      bool
	Min     int64
	Money   RefMoney
	Open    *Withdrawal
	History []Withdrawal
}

// Show говорит, показывать ли абоненту вывод: он включён или осталась открытая заявка.
func (w UserWithdraw) Show() bool { return w.On || w.Open != nil }

// UserWithdraw отдаёт вывод денег за друзей для «Друзей» абонента.
func (c *Core) UserWithdraw(ctx context.Context, userID int64) (UserWithdraw, error) {
	if err := c.Need(FeatureReferrals); err != nil {
		return UserWithdraw{}, err
	}
	out := UserWithdraw{On: c.WithdrawOn(), Min: c.WithdrawMin()}
	m, err := c.refMoney(ctx, userID)
	if err != nil {
		return out, err
	}
	out.Money = m
	if out.History, err = c.store.UserWithdrawals(ctx, userID, WithdrawHistory); err != nil {
		return out, err
	}
	for i := range out.History {
		w := &out.History[i]
		w.Details = maskDetails(w.Details)
		if w.Status == WithdrawOpen {
			out.Open = w
		}
	}
	return out, nil
}

// lastWithdrawal отдаёт последнюю заявку абонента: её создал запрос, который сейчас повторили.
func (c *Core) lastWithdrawal(ctx context.Context, userID int64) (Withdrawal, error) {
	list, err := c.store.UserWithdrawals(ctx, userID, 1)
	if err != nil {
		return Withdrawal{}, err
	}
	if len(list) == 0 {
		return Withdrawal{}, ErrNotFound
	}
	return list[0], nil
}

// withdrawVars это подстановки события о заявке для темы платежей: абонент, сумма и номер. Реквизитов нет:
// группа уведомлений это не место для личных данных.
func withdrawVars(u User, w Withdrawal) map[string]string {
	vars := userVars(u)
	vars["amount"], vars["id"] = itoa(w.Amount), itoa(w.ID)
	return vars
}

// CancelWithdraw отменяет открытую заявку абонента: сумма возвращается на баланс строкой истории, владелец узнаёт
// об отмене в теме платежей. Отменить можно и при выключенном выводе, чтобы деньги не застряли. Чужая заявка
// выглядит несуществующей, решённая даёт ErrWithdrawDecided. Заявку, которую владелец взял в выплату (TakeWithdraw),
// абонент не отменяет: ErrWithdrawTaken. Взятие и отмена проверяют заявку в своей транзакции, проходит одно из них.
func (c *Core) CancelWithdraw(ctx context.Context, userID, id int64) (Withdrawal, error) {
	var out Withdrawal
	err := c.asUser(ctx, userID, userAct{}, "", func(tx Tx, u User, now time.Time) (bool, error) {
		w, err := tx.Withdrawal(id)
		if err != nil {
			return false, err
		}
		if w.UserID != userID {
			return false, ErrNotFound
		}
		if w.Status == WithdrawOpen && !w.TakenAt.IsZero() {
			return false, ErrWithdrawTaken
		}
		w.Status, w.DecidedAt = WithdrawCanceled, now
		if err := closeWithdrawal(tx, w, now); err != nil {
			return false, err
		}
		out = w
		return true, enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.withdraw_canceled",
			Vars: withdrawVars(u, w)}, now)
	})
	return out, err
}

// closeWithdrawal закрывает открытую заявку решением w.Status. Отмена и отказ возвращают сумму на баланс строкой
// истории, выплата оставляет её списанной навсегда. Заявка уже не открыта: ErrWithdrawDecided.
func closeWithdrawal(tx Tx, w Withdrawal, now time.Time) error {
	ok, err := tx.CloseWithdrawal(w)
	if err != nil {
		return err
	}
	if !ok {
		return ErrWithdrawDecided
	}
	if w.Status == WithdrawPaid {
		return nil
	}
	_, err = credit(tx, now, entry{UserID: w.UserID, Amount: w.Amount, Reason: ReasonRefund, Ref: RefWithdrawBack, RefID: w.ID})
	return err
}
