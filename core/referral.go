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
// при первом входе, поэтому старый абонент по чужой ссылке пригласившего не меняет.
func (c *Core) registerTx(tx Tx, tgID int64, username, lang, refCode string, now time.Time) (User, error) {
	u, err := createUserTx(tx, tgID, username, lang, refCode, now)
	if err != nil {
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
// реферальные бонусы. Порог это ref.min_paid, но не меньше бонуса приглашённому и хоть что-то при нуле: иначе
// своя копеечная оплата по своей ссылке приносила бы больше, чем стоила.
func (c *Core) paidEnough(tx Tx, userID int64) (bool, error) {
	sum, err := tx.PaidSum(userID)
	if err != nil {
		return false, err
	}
	return sum > 0 && sum >= max(c.cfg.Int("ref.min_paid"), c.cfg.Int("ref.welcome_bonus")), nil
}

// realPart отдаёт, сколько из цены покупки оплачено настоящими деньгами, и списывает это из остатка: оплаты кассой
// минус то, что уже пошло в счёт прошлых покупок. Деньги админа и промокода в остаток не входят.
func realPart(tx Tx, userID, price int64) (int64, error) {
	paid, err := tx.PaidSum(userID)
	if err != nil {
		return 0, err
	}
	used, err := tx.RefRealUsed(userID)
	if err != nil {
		return 0, err
	}
	part := min(price, max(paid-used, 0))
	if part <= 0 {
		return 0, nil
	}
	return part, tx.AddRefRealUsed(userID, part)
}

// welcomeBonus начисляет приглашённому бонус, когда его настоящие оплаты дошли до ref.min_paid, а не при входе:
// иначе пачка новых аккаунтов по своей ссылке давала бы бесплатные деньги. Бонус уникален для абонента.
func (c *Core) welcomeBonus(tx Tx, userID int64, now time.Time) error {
	bonus := c.cfg.Int("ref.welcome_bonus")
	if bonus <= 0 || !c.Feature(FeatureReferrals) {
		return nil
	}
	u, err := tx.User(userID)
	if err != nil || u.ReferrerID == 0 || u.ReferrerID == u.ID {
		return err
	}
	if ok, err := c.paidEnough(tx, userID); err != nil || !ok {
		return err
	}
	_, err = credit(tx, now, entry{UserID: u.ID, Amount: bonus, Reason: ReasonReferral, Ref: RefRefWelcome, RefID: u.ID})
	if errors.Is(err, ErrDuplicate) {
		return nil
	}
	return err
}

// referralBonus начисляет пригласившему бонус за покупку приглашённого. За первую покупку действуют
// ref.first_percent и ref.first_fixed, за следующие ref.each_percent. Бонус уникален для каждой покупки.
// За первую покупку ещё и дни ref.days (refDays), они не зависят от денежного бонуса.
// Бонус идёт только за абонента, который заплатил настоящими деньгами не меньше порога (paidEnough), а процент
// считается от той части цены, что оплачена настоящими деньгами (realPart): деньги админа, промокода и подарков
// процента не дают.
func (c *Core) referralBonus(tx Tx, buyer User, refType RefType, refID, price int64, now time.Time) error {
	if buyer.ReferrerID == 0 || buyer.ReferrerID == buyer.ID || price <= 0 || !c.Feature(FeatureReferrals) {
		return nil
	}
	// Настоящие деньги покупки учитываются и до порога: потом они не превратятся в процент с денег админа.
	part, err := realPart(tx, buyer.ID, price)
	if err != nil {
		return err
	}
	if ok, err := c.paidEnough(tx, buyer.ID); err != nil || !ok {
		return err
	}
	first, err := tx.AddNotice(buyer.ID, "ref_first_buy", "1", now)
	if err != nil {
		return err
	}
	var bonus int64
	if first {
		if err := c.refDays(tx, buyer, now); err != nil {
			return err
		}
		bonus = c.cfg.Int("ref.first_fixed") + part*c.cfg.Int("ref.first_percent")/100
	} else {
		bonus = part * c.cfg.Int("ref.each_percent") / 100
	}
	if bonus <= 0 {
		return nil
	}
	if _, err := credit(tx, now, entry{UserID: buyer.ReferrerID, Amount: bonus, Reason: ReasonReferral,
		Ref: refType, RefID: refID}); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: buyer.ReferrerID, Key: "notify.ref_bonus",
		Vars: map[string]string{"amount": itoa(bonus)}}, now)
}

// refDays продлевает подписку пригласившего на ref.days дней за первую покупку приглашённого: живую от даты
// окончания, истёкшую от сегодня, панель узнаёт очередью. Без подписки дней нет. Выдача отмечается ref_days
// с номером приглашённого и днями: по отметкам список «Кто сколько привёл» считает, сколько дней начислено.
func (c *Core) refDays(tx Tx, buyer User, now time.Time) error {
	days := c.RefDays()
	if days <= 0 {
		return nil
	}
	sub, err := tx.SubByUser(buyer.ReferrerID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	fromGrace := sub.addFreeDays(days, now)
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	if err := syncRenewed(tx, sub, fromGrace, now); err != nil {
		return err
	}
	if _, err := tx.AddNotice(buyer.ReferrerID, "ref_days", itoa(buyer.ID)+":"+strconv.Itoa(days), now); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: buyer.ReferrerID, Key: "notify.ref_days",
		Vars: map[string]string{"days": strconv.Itoa(days), "until": sub.ExpiresAt.Format("02.01.2006")}}, now)
}

// RefDays это сколько дней подписки получит пригласивший за первую покупку друга (ref.days), 0 значит дней нет.
// По нему подсказка приглашения в боте и Mini App говорит о днях.
func (c *Core) RefDays() int { return int(c.cfg.Int("ref.days")) }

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
