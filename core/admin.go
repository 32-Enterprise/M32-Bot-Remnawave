package core

import (
	"context"
	"errors"
	"strings"
	"time"
)

// AdminAdjust начисляет (плюс) или списывает (минус) деньги абоненту от имени админа.
// Комментарий обязателен: в истории видно, кто и почему. Когда деньги двигает помощник,
// владелец получает тревогу: угнанная сессия помощника не начислит себе тихо.
func (c *Core) AdminAdjust(ctx context.Context, adminID, userID, amount int64, comment string) (LedgerEntry, error) {
	return c.adminAdjust(ctx, adminID, userID, amount, comment, "")
}

// AdminAdjustOnce это AdminAdjust по ключу повтора из админки: повтор с тем же ключом ничего не двигает и не пишет
// в журнал, replayed true.
func (c *Core) AdminAdjustOnce(ctx context.Context, adminID, userID, amount int64, comment, key string) (LedgerEntry, bool, error) {
	if err := CheckRequestKey(key); err != nil {
		return LedgerEntry{}, false, err
	}
	out, err := c.adminAdjust(ctx, adminID, userID, amount, comment, key)
	return out, errors.Is(err, errReplayed), swallowReplay(err)
}

func (c *Core) adminAdjust(ctx context.Context, adminID, userID, amount int64, comment, key string) (LedgerEntry, error) {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return LedgerEntry{}, ErrNeedComment
	}
	var out LedgerEntry
	err := c.asAdmin(ctx, adminID, PermGrant, "balance.adjust", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if err := seen(tx, userID, "adjust", key); err != nil {
			return "", nil, err
		}
		var err error
		out, err = move(tx, now, LedgerEntry{UserID: userID, Amount: amount, Reason: ReasonAdmin, AdminID: adminID, Comment: comment})
		if err != nil {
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
	ip := ipOf(ctx)
	if !a.Owner || ip == "" {
		return nil
	}
	return c.alert(tx, "admin.owner_web_action", map[string]string{"action": action, "details": details, "ip": ip}, now)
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
