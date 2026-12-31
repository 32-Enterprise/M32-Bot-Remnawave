package core

import (
	"cmp"
	"errors"
	"time"
)

// user переносит одного абонента: находит его у нас по Telegram ID (без Telegram по почте) или заводит, дополняет
// пустого, переносит баланс и подписку. Всё в транзакции порции вместе с отметкой «уже перенесён».
func (r *botRun) user(tx Tx, m MigUser, rep *BotImportReport, now time.Time) error {
	key := r.userKey(m)
	if done, err := r.userMarked(tx, botMark, m); err != nil || done {
		if done {
			rep.skip(m.Ref, false, skipImported)
		}
		return err
	}
	u, err := r.ours(tx, m)
	fresh := false
	switch {
	case errors.Is(err, ErrNotFound):
		if u, err = r.create(tx, m, now); err != nil {
			return err
		}
		rep.Created, fresh = rep.Created+1, true
	case err != nil:
		return err
	default:
		if fresh, err = emptyUser(tx, u); err != nil {
			return err
		}
		if fresh {
			rep.Filled++
			if err := fillLang(tx, u, m.Lang); err != nil {
				return err
			}
		} else {
			rep.Kept++
		}
	}
	if err := r.fill(tx, u, m, fresh, rep, now); err != nil {
		return err
	}
	if err := r.balance(tx, u.ID, m, rep, now); err != nil {
		return err
	}
	if err := r.sub(tx, u.ID, m.Ref, rep, now); err != nil {
		return err
	}
	if fresh {
		if err := mark(tx, botMarkNew, key, now); err != nil {
			return err
		}
	}
	return mark(tx, botMark, key, now)
}

// ours находит абонента бота у нас: по Telegram ID, а без Telegram по почте.
func (r *botRun) ours(tx Tx, m MigUser) (User, error) {
	if m.TgID > 0 {
		return tx.UserByTg(m.TgID)
	}
	return tx.UserByEmail(m.Email)
}

// create заводит абонента бота: с Telegram ID и именем в Telegram или по подтверждённой почте, с датой регистрации
// из бэкапа (signupAt). Событие «новый абонент» админам не идёт, итог переезда приходит владельцу одним сообщением.
func (r *botRun) create(tx Tx, m MigUser, now time.Time) (User, error) {
	lang := m.Lang
	if !validLang(lang) {
		lang = cmp.Or(r.c.cfg.String("lang.default"), "ru")
	}
	at := signupAt(m.CreatedAt, now)
	if m.TgID > 0 {
		return newUserTx(tx, User{TgID: m.TgID, Username: m.Username, Lang: lang, CreatedAt: at}, "")
	}
	return newUserTx(tx, User{Email: m.Email, EmailVerifiedAt: now, Lang: lang, CreatedAt: at}, "")
}

// emptyUser говорит, что у абонента у нас нет ни денег, ни подписки: его можно дополнить данными бота.
func emptyUser(tx Tx, u User) (bool, error) {
	if u.Balance != 0 {
		return false, nil
	}
	_, err := tx.SubByUser(u.ID)
	if errors.Is(err, ErrNotFound) {
		return true, nil
	}
	return false, err
}

func fillLang(tx Tx, u User, lang string) error {
	if !validLang(lang) || lang == u.Lang {
		return nil
	}
	return tx.SetLang(u.ID, lang)
}

// fill отмечает пробный взятым, если абонент в боте брал пробный или платил. Бан переносится только новому
// или пустому абоненту: у того, кто у нас с деньгами или подпиской, решает наш бан, а не чужой.
func (r *botRun) fill(tx Tx, u User, m MigUser, fresh bool, rep *BotImportReport, now time.Time) error {
	if (m.TrialUsed || m.Paid) && !u.TrialUsed {
		if err := tx.SetTrialUsed(u.ID); err != nil {
			return err
		}
	}
	if !fresh || !m.Banned || !u.BannedAt.IsZero() {
		return nil
	}
	rep.Bans++
	return tx.SetBanned(u.ID, now)
}

// balance зачисляет баланс бота записью истории с ключом bot:<бот>:<исходный id>: повтор не удваивает.
// У бота без баланса в рублях (NoBalance) ничего не переносится.
func (r *botRun) balance(tx Tx, userID int64, m MigUser, rep *BotImportReport, now time.Time) error {
	switch {
	case m.NoBalance || m.Balance == 0:
		return nil
	case m.Balance < 0:
		rep.skip(m.Ref, false, botNegBalance)
		return nil
	case m.Balance > maxImportBalance:
		rep.skip(m.Ref, false, botBigBalance)
		return nil
	}
	_, err := credit(tx, now, entry{UserID: userID, Amount: m.Balance, Reason: ReasonImport, Ref: RefImport,
		Key: "bot:" + r.key(m.Ref, false), Comment: r.src})
	if err != nil {
		return err
	}
	rep.Balances++
	rep.BalanceSum += m.Balance
	return nil
}

// sub переносит выбранную подписку абонента. Пользователь панели берётся из панели (botLinks.find): срок, лимиты,
// имя и ссылка как там, подписка помечена перенесённой (Imported, Own), как при импорте из панели. Наша подписка,
// которая кончается не раньше, остаётся; идущая или с ждущей сменой тарифа тоже. Идущая значит активная: срок
// или мягкий доступ ещё идут либо окончание ещё решается (платный пробный ждёт ответа автоплатежа). Кончившаяся
// заменяется, и платный пробный тоже.
func (r *botRun) sub(tx Tx, userID, ref int64, rep *BotImportReport, now time.Time) error {
	ms, ok := r.plan.subs[ref]
	if !ok {
		if why := r.plan.noSub[ref]; why != "" {
			rep.skip(ref, false, why)
		}
		return nil
	}
	e, ok := r.panel.find(ms)
	if !ok {
		rep.skip(ref, false, subNotInPanel)
		return nil
	}
	if other, err := tx.SubByPanel(e.Ref); err == nil {
		reason := subTaken
		if other.UserID == userID {
			reason = skipImported
		}
		rep.skip(ref, false, reason)
		return nil
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	sub := importedSub(userID, e.ExpireAt, e.Status != panelDisabled && e.Status != panelExpired, now)
	ours, err := tx.SubByUser(userID)
	switch {
	case errors.Is(err, ErrNotFound):
	case err != nil:
		return err
	case !ours.EndsAt().Before(e.ExpireAt):
		rep.skip(ref, false, subOursLonger)
		return nil
	case ours.Status == SubActive || ours.NextTariffID != 0:
		rep.skip(ref, false, subOursLive)
		return nil
	default:
		sub.ID = ours.ID // наша кончилась: на её место встаёт подписка из бота
	}
	sub.PanelUUID, sub.SubURL = e.Ref, cmp.Or(e.SubURL, ms.SubURL)
	sub.Own = PanelLimits{Username: e.Username, TrafficBytes: e.TrafficBytes, Devices: e.Devices, Reset: e.Reset, Squads: e.Squads}
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	rep.Subs++
	// Пробный период перенесённому не положен: он уже пользовался сервисом.
	return tx.SetTrialUsed(userID)
}
