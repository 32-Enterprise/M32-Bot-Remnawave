package core

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
)

// AdminAdjustOnce начисляет (плюс) или списывает (минус) деньги абоненту от имени админа по ключу повтора из админки:
// повтор с тем же ключом ничего не двигает и не пишет в журнал, replayed true. Комментарий обязателен: в истории
// видно, кто и почему. Когда деньги двигает помощник, владелец получает тревогу: угнанная сессия помощника
// не начислит себе тихо.
func (c *Core) AdminAdjustOnce(ctx context.Context, actor Actor, userID, amount int64, comment, key string) (LedgerEntry, bool, error) {
	if err := CheckRequestKey(key); err != nil {
		return LedgerEntry{}, false, err
	}
	out, err := c.adminAdjust(ctx, actor, userID, amount, comment, key)
	return out, errors.Is(err, errReplayed), swallowReplay(err)
}

// MaxAdjustBalance это потолок баланса после ручной правки: 100 миллионов рублей в копейках. Опечатка в сумме не
// создаёт деньги без предела. Пополнения через кассу потолок не держит, списание правкой с баланса выше него проходит.
const MaxAdjustBalance int64 = 100_000_000 * 100

// errAboveCap это отказ правки, после которой баланс стал бы выше потолка, с пояснением для админа.
var errAboveCap = WithDetail(ErrInvalid, "баланс после правки больше 100 000 000 ₽")

// checkAdjustCap отклоняет прибавку, после которой баланс абонента стал бы выше MaxAdjustBalance. Баланс не бывает
// отрицательным, поэтому разность не переполняется.
func checkAdjustCap(tx Tx, userID, amount int64) error {
	if amount <= 0 {
		return nil
	}
	u, err := tx.User(userID)
	if err != nil {
		return err
	}
	if amount > MaxAdjustBalance-u.Balance {
		return errAboveCap
	}
	return nil
}

// adjustMoney проводит правку админа: плюс зачислением, минус списанием той же суммы. Ключ повтора это ключ запроса.
func adjustMoney(tx Tx, now time.Time, userID, adminID, amount int64, comment, key string) (LedgerEntry, error) {
	e := entry{UserID: userID, Amount: amount, Reason: ReasonAdmin, Ref: RefAdmin, AdminID: adminID, Comment: comment,
		Key: requestKey("adjust", key)}
	if amount >= 0 {
		return credit(tx, now, e)
	}
	if amount == math.MinInt64 {
		return LedgerEntry{}, ErrNotEnoughMoney // модуль не помещается в int64, а такого баланса не бывает
	}
	e.Amount = -amount
	return debit(tx, now, e)
}

func (c *Core) adminAdjust(ctx context.Context, actor Actor, userID, amount int64, comment, key string) (LedgerEntry, error) {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return LedgerEntry{}, ErrNeedComment
	}
	var out LedgerEntry
	err := c.asAdmin(ctx, actor, PermGrant, "balance.adjust", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if err := seen(tx, userID, "adjust", key); err != nil {
			return "", nil, err
		}
		if err := checkAdjustCap(tx, userID, amount); err != nil {
			return "", nil, err
		}
		var err error
		if out, err = adjustMoney(tx, now, userID, actor.tg, amount, comment, key); err != nil {
			return "", nil, err
		}
		if err := claim(tx, userID, "adjust", key, now); err != nil {
			return "", nil, err
		}
		details := map[string]string{"amount": itoa(amount), "comment": comment}
		return userTarget(userID), details, c.helperMoney(ctx, tx, a, "balance.adjust", userID, amount, now)
	})
	return out, err
}

// ownerWeb шлёт владельцу уведомление о действии, которое он сделал из веб-админки (есть адрес сессии): деньги, дни,
// цены. Угнанная сессия владельца так видна. Из бота и с сервера адреса нет, уведомления тоже.
func (c *Core) ownerWeb(ctx context.Context, tx Tx, a Admin, action, details string, now time.Time) error {
	return c.ownerWebAlert(ctx, tx, a, "admin.owner_web_action", map[string]string{"action": action, "details": details}, now)
}

// ownerWebAlert это уведомление ownerWeb со своим текстом key и подстановками vars, к ним добавляется адрес сессии.
func (c *Core) ownerWebAlert(ctx context.Context, tx Tx, a Admin, key string, vars map[string]string, now time.Time) error {
	ip := ipOf(ctx)
	if !a.Owner || ip == "" {
		return nil
	}
	vars["ip"] = ip
	return c.alert(tx, key, vars, now)
}

// helperMoney шлёт владельцу тревогу, если деньги двинул помощник. Деньги самого владельца из бота и с сервера не шумят,
// а из веб-админки приходит уведомление с адресом сессии.
func (c *Core) helperMoney(ctx context.Context, tx Tx, a Admin, action string, userID, amount int64, now time.Time) error {
	if a.Owner {
		// Деньги из веб-админки владелец тоже видит: угнанная сессия не двинет их тихо. Из бота и с сервера адреса нет.
		if ip := ipOf(ctx); ip != "" {
			return c.alert(tx, "admin.owner_money_web", map[string]string{
				"action": action, "user_id": itoa(userID), "amount": itoa(amount), "ip": ip}, now)
		}
		return nil
	}
	return c.alert(tx, "admin.helper_money", map[string]string{
		"admin": itoa(a.TgID), "action": action, "user_id": itoa(userID), "amount": itoa(amount)}, now)
}
