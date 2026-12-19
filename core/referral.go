package core

import (
	"context"
	"crypto/rand"
	"errors"
	"strconv"
	"time"
)

const refAlphabet = "abcdefghijkmnpqrstuvwxyz23456789" // без похожих l, o, 0, 1

// newRefCode делает случайный код личной ссылки из 8 символов. Случайный, а не номер абонента,
// чтобы по ссылке нельзя было узнать, сколько абонентов у бота.
func newRefCode() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // rand.Read в Go не возвращает ошибку
	for i := range b {
		b[i] = refAlphabet[int(b[i])%len(refAlphabet)]
	}
	return string(b)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// registerTx создаёт абонента с личным реферальным кодом. Пригласивший записывается только здесь,
// при первом входе, поэтому старый абонент по чужой ссылке пригласившего не меняет. Telegram, которого отвязали
// от аккаунта с пробным, приносит новому аккаунту пробный использованным.
func (c *Core) registerTx(tx Tx, tgID int64, username, lang, refCode string, now time.Time) (User, error) {
	u, err := createUserTx(tx, tgID, username, lang, refCode, now)
	if err != nil {
		return u, err
	}
	if u.TrialUsed, err = keepTgTrial(tx, u.ID, tgID); err != nil {
		return u, err
	}
	return u, enqueueAdmin(tx, AdminTask{Topic: TopicNew, Key: "admin.new_user", Vars: userVars(u)}, now)
}

// createUserTx заводит абонента без события «новый абонент»: импорт заводит тысячи и шлёт один итог.
func createUserTx(tx Tx, tgID int64, username, lang, refCode string, now time.Time) (User, error) {
	return newUserTx(tx, User{TgID: tgID, Username: username, Lang: lang, CreatedAt: now}, refCode)
}

// newUserTx записывает абонента: u это его Telegram ID и (или) почта, имя, язык и время создания. Заводит личный
// реферальный код и запоминает пригласившего по refCode.
func newUserTx(tx Tx, u User, refCode string) (User, error) {
	if refCode != "" {
		if r, err := tx.UserByRef(refCode); err == nil {
			u.ReferrerID = r.ID
		} else if !errors.Is(err, ErrNotFound) {
			return u, err
		}
	}
	var err error
	for range 3 { // совпадение случайного кода почти невозможно, но повторим
		u.RefCode = newRefCode()
		if u.ID, err = tx.CreateUser(u); !errors.Is(err, ErrDuplicate) {
			break
		}
		if _, terr := tx.UserByTg(u.TgID); terr == nil {
			return u, ErrDuplicate
		}
		if _, terr := tx.UserByEmail(u.Email); terr == nil {
			return u, ErrDuplicate
		}
	}
	return u, err
}

// userVars это подстановки об абоненте для событий админам: бот делает из них ссылку на человека.
func userVars(u User) map[string]string {
	return map[string]string{"user_id": itoa(u.ID), "tg_id": itoa(u.TgID), "username": u.Username}
}

// paidEnough говорит, что абонент заплатил настоящими деньгами не меньше порога: с этого момента за него идут
// реферальные бонусы. Порог это ref.min_paid, но не меньше бонуса приглашённому, фиксированной части бонуса fixed
// и хоть что-то при нуле: иначе своя копеечная оплата по своей ссылке приносила бы больше, чем стоила.
func (c *Core) paidEnough(tx Tx, userID, fixed int64) (bool, error) {
	sum, err := tx.PaidSum(userID)
	if err != nil {
		return false, err
	}
	return sum > 0 && sum >= max(c.cfg.Int("ref.min_paid"), c.cfg.Int("ref.welcome_bonus"), fixed), nil
}

// realPart отдаёт, сколько из цены покупки оплачено настоящими деньгами, и списывает это из остатка: оплаты кассой
// минус то, что уже пошло в счёт прошлых покупок. Деньги админа и промокода в остаток не входят. Ещё отдаёт, из каких
// оплаченных платежей взяты эти деньги (по очереди оплат): по ним возврат платежа снимает бонус за него.
func realPart(tx Tx, userID, price int64) (realMoney, error) {
	pays, err := tx.PaidPayments(userID)
	if err != nil {
		return realMoney{}, err
	}
	used, err := tx.RefRealUsed(userID)
	if err != nil {
		return realMoney{}, err
	}
	var m realMoney
	var paid int64
	for _, p := range pays {
		paid += p.Amount
		m.last = p.ID
	}
	m.part = min(price, max(paid-used, 0))
	if m.part <= 0 {
		return m, nil
	}
	m.slices = paidSlices(pays, used, m.part)
	return m, tx.AddRefRealUsed(userID, m.part)
}

// welcomeBonus начисляет приглашённому бонус, когда его настоящие оплаты дошли до ref.min_paid, а не при входе:
// иначе пачка новых аккаунтов по своей ссылке давала бы бесплатные деньги. Бонус уникален для абонента.
func (c *Core) welcomeBonus(tx Tx, userID int64, now time.Time) error {
	bonus := c.cfg.Int("ref.welcome_bonus")
	if bonus <= 0 || !c.Feature(FeatureReferrals) || c.RefReward() != RefRewardMoney {
		return nil
	}
	u, err := tx.User(userID)
	if err != nil || u.ReferrerID == 0 || u.ReferrerID == u.ID {
		return err
	}
	if ok, err := c.paidEnough(tx, userID, 0); err != nil || !ok {
		return err
	}
	_, err = credit(tx, now, entry{UserID: u.ID, Amount: bonus, Reason: ReasonReferral, Ref: RefRefWelcome, RefID: u.ID})
	if errors.Is(err, ErrDuplicate) {
		return nil
	}
	return err
}

// referralBonus начисляет пригласившему бонус за покупку приглашённого по режиму ref.reward. В режиме дней
// это дни за первую покупку (daysBonus). В режиме денег за первую покупку действуют ref.first_percent
// и ref.first_fixed, за следующие ref.each_percent, бонус уникален для каждой покупки. Деньги идут только
// за абонента, который заплатил настоящими деньгами не меньше порога (paidEnough) и не меньше ref.first_fixed:
// фиксированный бонус не больше оплаченного. Процент считается от той части цены, что оплачена настоящими
// деньгами (realPart): деньги админа, промокода и подарков процента не дают.
func (c *Core) referralBonus(tx Tx, buyer User, refType RefType, refID, price int64, now time.Time) error {
	if buyer.ReferrerID == 0 || buyer.ReferrerID == buyer.ID || price <= 0 || !c.Feature(FeatureReferrals) {
		return nil
	}
	// Настоящие деньги покупки учитываются и до порога: потом они не превратятся в процент с денег админа.
	cash, err := realPart(tx, buyer.ID, price)
	if err != nil {
		return err
	}
	if c.RefReward() == RefRewardDays {
		return c.daysBonus(tx, buyer, now)
	}
	if ok, err := c.paidEnough(tx, buyer.ID, c.cfg.Int("ref.first_fixed")); err != nil || !ok {
		return err
	}
	first, err := tx.AddNotice(buyer.ID, "ref_first_buy", "1", now)
	if err != nil {
		return err
	}
	var bonus int64
	if first {
		bonus = c.cfg.Int("ref.first_fixed") + cash.part*c.cfg.Int("ref.first_percent")/100
	} else {
		bonus = cash.part * c.cfg.Int("ref.each_percent") / 100
	}
	if bonus <= 0 {
		return nil
	}
	l, err := credit(tx, now, entry{UserID: buyer.ReferrerID, Amount: bonus, Reason: ReasonReferral, Ref: refType, RefID: refID})
	if err != nil {
		return err
	}
	if err := addRefShares(tx, l, cash); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: buyer.ReferrerID, Key: "notify.ref_bonus",
		Vars: map[string]string{"amount": itoa(bonus)}}, now)
}

// refLeadersLimit это сколько строк в списке «Кто сколько привёл».
const refLeadersLimit = 100

// RefLeaders отдаёт список «Кто сколько привёл»: до 100 пригласивших, у кого больше всех пришло по ссылке, сколько
// из них купили, сколько денег и дней подписки начислено. Нужно право stats.
func (c *Core) RefLeaders(ctx context.Context, actor Actor) ([]RefLeader, error) {
	if _, err := c.readAs(ctx, actor, PermStats, "ref.leaders"); err != nil {
		return nil, err
	}
	return c.store.RefLeaders(ctx, refLeadersLimit)
}

// RefStats отдаёт цифры приглашений абонента: сколько пришло, сколько купили, сколько заработано.
func (c *Core) RefStats(ctx context.Context, userID int64) (RefStats, error) {
	if err := c.Need(FeatureReferrals); err != nil {
		return RefStats{}, err
	}
	return c.store.RefStats(ctx, userID)
}
