package core

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Защита от перебора промокодов: не больше promoTries несуществующих кодов за promoWindow с одного абонента
// и не больше promoAllTries со всех вместе, чтобы перебор с пачки аккаунтов тоже упёрся в предел.
const (
	promoTries    = 10
	promoAllTries = 300
	promoWindow   = 10 * time.Minute
	promoAllKey   = "promo:all"
)

// promoCodeRe это вид кода. Не короче 6 знаков: короткий код подбирается перебором.
var promoCodeRe = regexp.MustCompile(`^[A-Z0-9_-]{6,32}$`)

// promoLookRe это вид введённого кода. Коды до 25.11.2026 бывали от 3 знаков, поэтому здесь не 6.
// Текст не такого вида кодом быть не может: он сразу «не найден» и не тратит попытку.
var promoLookRe = regexp.MustCompile(`^[A-Z0-9_-]{3,32}$`)

// normCode приводит код к виду из базы: без пробелов по краям, заглавными.
func normCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// SavePromo создаёт или меняет промокод от имени админа с правом «промокоды». Правка несёт версию формы
// (Promo.Version, прочитанную вместе с кодом): код успели изменить после чтения, и правка отказывает ErrPromoChanged,
// так что форма, открытая до чужого выключения, код снова не включает. Отдаёт код с новой версией.
func (c *Core) SavePromo(ctx context.Context, actor Actor, p Promo) (Promo, error) {
	p.Code = normCode(p.Code)
	if !promoCodeRe.MatchString(p.Code) || p.Value <= 0 || p.MaxUses < 0 ||
		(p.Kind != PromoMoney && p.Kind != PromoDays) || (p.Kind == PromoMoney && p.TariffID != 0) {
		return p, ErrInvalid
	}
	if p.ID == 0 {
		p.CreatedAt = c.clock.Now()
	}
	err := c.asAdmin(ctx, actor, PermPromo, "promo.save", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if p.ID != 0 {
			old, err := tx.PromoByID(p.ID)
			if err != nil {
				return "", nil, err
			}
			if promoPrint(old) != p.Version {
				return "", nil, ErrPromoChanged
			}
		}
		return c.savePromoTx(ctx, tx, a, &p, now)
	})
	if err != nil {
		return p, err
	}
	p.Version = promoPrint(p)
	return p, nil
}

// promoPrint это версия промокода для формы правки: отпечаток полей, которые меняет админ. Число активаций и время
// создания в неё не входят: активации идут сами, и форма от них не устаревает.
func promoPrint(p Promo) string {
	var until int64
	if !p.ExpiresAt.IsZero() {
		until = p.ExpiresAt.Unix()
	}
	return fingerprint([]any{p.ID, p.Code, p.Kind, p.Value, p.TariffID, p.MaxUses, p.NewOnly, until, p.Active})
}

// maxPromoMoney это самая большая сумма денежного промокода: 10 000 ₽ в копейках.
const maxPromoMoney = 1_000_000

// savePromoTx сохраняет промокод внутри транзакции действия админа. Промокод на деньги и на дни это ценность
// абонентам, поэтому его заводит и включает только админ с правом grant, а помощник так начисляющий шлёт владельцу тревогу.
// Предел активаций обязателен: без него код не сохраняется и не включается (новые аккаунты Telegram бесплатны,
// а деньги с баланса уходят на другой аккаунт подарком). У промокода на дни он не больше promo.days_max_uses.
func (c *Core) savePromoTx(ctx context.Context, tx Tx, a Admin, p *Promo, now time.Time) (string, map[string]string, error) {
	if permits(a, PermGrant) != nil {
		// Второе право решает вид промокода: отказ пишется в журнал с видом, транзакция откатывается.
		return "", nil, refuse("promo.save."+string(p.Kind), ErrForbidden)
	}
	if p.MaxUses == 0 {
		return "", nil, WithDetail(ErrInvalid, "промокоду нужен лимит активаций, от 1")
	}
	if p.Kind == PromoMoney {
		if err := c.helperMoney(ctx, tx, a, "promo.save", 0, p.Value, now); err != nil {
			return "", nil, err
		}
	}
	if p.Kind == PromoDays {
		if limit := c.cfg.Int("promo.days_max_uses"); int64(p.MaxUses) > limit {
			return "", nil, WithDetail(ErrInvalid, "активаций у промокода на дни не больше "+itoa(limit)+" (настройка promo.days_max_uses)")
		}
		if err := c.ownerWeb(ctx, tx, a, "promo.days", p.Code+", "+itoa(p.Value)+" дн., активаций "+itoa(int64(p.MaxUses)), now); err != nil {
			return "", nil, err
		}
		if !a.Owner {
			if err := c.alert(tx, "admin.helper_promo", map[string]string{"admin": itoa(a.TgID), "code": p.Code,
				"days": itoa(p.Value), "max_uses": itoa(int64(p.MaxUses))}, now); err != nil {
				return "", nil, err
			}
		}
	}
	if p.Kind == PromoMoney && p.Value > maxPromoMoney || p.Kind == PromoDays && p.Value > maxGrantDays {
		return "", nil, ErrInvalid
	}
	if p.TariffID != 0 {
		if _, err := tx.Tariff(p.TariffID); err != nil {
			return "", nil, err
		}
	}
	var err error
	if p.ID, err = tx.SavePromo(*p); err != nil {
		return "", nil, err
	}
	return p.Code, map[string]string{"kind": string(p.Kind), "value": itoa(p.Value), "max_uses": itoa(int64(p.MaxUses)),
		"active": strconv.FormatBool(p.Active)}, nil
}

// ApplyPromo активирует промокод. Регистр и пробелы по краям не важны. Попытку тратит только код, которого нет: она
// считается той же транзакцией, что ищет код, поэтому пачка параллельных запросов счётчик не обходит. После
// 10 таких за 10 минут любые попытки отклоняются до конца окна, даже верные. Код, который есть, но этому абоненту
// не подошёл (выключен, истёк, закончился, уже использован), подбором не считается: отказ откатывает и счётчик.
func (c *Core) ApplyPromo(ctx context.Context, userID int64, code string) (Promo, error) {
	if err := c.Need(FeaturePromo); err != nil {
		return Promo{}, err
	}
	if err := c.asUser(ctx, userID, userAct{legal: true}, "", nil); err != nil {
		return Promo{}, err
	}
	if !promoLookRe.MatchString(normCode(code)) {
		return Promo{}, ErrPromoNotFound
	}
	key := "promo:" + itoa(userID)
	now := c.clock.Now()
	var out Promo
	alarm, wrong := false, false
	err := c.tx(ctx, func(tx Tx) error {
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if err := countTry(tx, key, promoTries, promoWindow, now); err != nil {
			return err
		}
		if err := countTry(tx, promoAllKey, promoAllTries, promoWindow, now); err != nil {
			alarm = errors.Is(err, ErrTooManyTries)
			return err
		}
		p, err := tx.Promo(normCode(code))
		if errors.Is(err, ErrNotFound) {
			wrong = true // транзакция проходит: засчитанная попытка остаётся
			return nil
		}
		if err != nil {
			return err
		}
		if err := c.promoAllowed(tx, p, u, now); err != nil {
			return err
		}
		if err := tx.UsePromo(p.ID, userID, now); err != nil {
			if errors.Is(err, ErrDuplicate) {
				return ErrPromoUsed
			}
			return err
		}
		if err := c.grantPromo(tx, p, u, now); err != nil {
			return err
		}
		out = p
		// Удачная попытка не в счёт.
		if err := untry(tx, key); err != nil {
			return err
		}
		return untry(tx, promoAllKey)
	})
	if alarm {
		c.promoAlarm(ctx, now)
	}
	if wrong {
		return Promo{}, ErrPromoNotFound
	}
	return out, err
}

func (c *Core) promoAllowed(tx Tx, p Promo, u User, now time.Time) error {
	if !p.Active {
		return ErrPromoNotFound
	}
	if !p.ExpiresAt.IsZero() && !now.Before(p.ExpiresAt) {
		return ErrPromoExpired
	}
	if p.MaxUses > 0 && p.Uses >= p.MaxUses {
		return ErrPromoExhausted
	}
	if p.NewOnly {
		// Новый абонент это тот, кто ещё ничего не покупал: пробный период не в счёт.
		sub, err := tx.SubByUser(u.ID)
		if err == nil && !sub.Trial {
			return ErrPromoNewOnly
		}
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

// grantPromo выдаёт то, что даёт код: деньги на баланс или дни к подписке.
func (c *Core) grantPromo(tx Tx, p Promo, u User, now time.Time) error {
	if p.Kind == PromoMoney {
		// Ключ повтора это код: у абонента он срабатывает один раз, как и отметка UsePromo.
		_, err := credit(tx, now, entry{UserID: u.ID, Amount: p.Value, Reason: ReasonPromo, Ref: RefPromo, Comment: p.Code,
			Key: idKey(p.ID)})
		return err
	}
	sub, err := tx.SubByUser(u.ID)
	switch {
	case errors.Is(err, ErrNotFound):
		if p.TariffID == 0 {
			return ErrPromoNeedSub
		}
		sub = Subscription{UserID: u.ID, TariffID: p.TariffID, PeriodDays: int(p.Value), CreatedAt: now}
	case err != nil:
		return err
	}
	fromGrace := sub.addFreeDays(int(p.Value), now)
	if sub.ID, err = tx.SaveSub(sub); err != nil {
		return err
	}
	return syncRenewed(tx, sub, fromGrace, now)
}

// countTry засчитывает попытку по ключу заранее. Больше max попыток за окно: ErrTooManyTries до конца окна.
func countTry(tx Tx, key string, max int, window time.Duration, now time.Time) error {
	count, until, err := tx.Limit(key)
	if err != nil {
		return err
	}
	if now.Before(until) && count >= max {
		return ErrTooManyTries
	}
	if !now.Before(until) {
		count, until = 0, now.Add(window)
	}
	return tx.SetLimit(key, count+1, until)
}

// untry возвращает удачную попытку назад.
func untry(tx Tx, key string) error {
	count, until, err := tx.Limit(key)
	if err != nil || count == 0 {
		return err
	}
	return tx.SetLimit(key, count-1, until)
}

// promoAlarm сообщает владельцу, что промокоды перебирают с многих аккаунтов. Один раз за окно.
func (c *Core) promoAlarm(ctx context.Context, now time.Time) {
	_ = c.tx(ctx, func(tx Tx) error {
		first, err := tx.AddNotice(0, "promo_bruteforce", now.Truncate(promoWindow).Format(time.RFC3339), now)
		if err != nil || !first {
			return err
		}
		return c.alert(tx, "admin.promo_bruteforce", nil, now)
	})
}
