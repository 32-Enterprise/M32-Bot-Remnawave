package core

import (
	"context"
	"encoding/json"
	"time"
)

// Пределы связывания.
const (
	linkTgTTL   = 10 * time.Minute
	linkTgStart = 10 // ссылок «привязать Telegram» на аккаунт за час
)

// absorbable решает, можно ли влить аккаунт other в текущий. Влить можно только пустой: без денег, подписок,
// платежей, подарков и согласия на автоплатёж. Заблокированный не вливается: бан нельзя смыть привязкой.
func absorbable(tx Tx, other User) error {
	if !other.BannedAt.IsZero() {
		return ErrLinkBusy
	}
	f, err := tx.UserFootprint(other.ID)
	if err != nil {
		return err
	}
	if !f.Empty() {
		return ErrLinkBusy
	}
	consent, err := tx.HasAutopayConsent(other.ID)
	if err != nil {
		return err
	}
	if consent {
		return ErrLinkBusy
	}
	return nil
}

// absorbInto вливает пустой аккаунт other в аккаунт into и пишет в журнал, что влито.
func absorbInto(tx Tx, into, other User) error {
	if err := absorbable(tx, other); err != nil {
		return err
	}
	return tx.AbsorbUser(into.ID, other.ID)
}

// notifyAll шлёт уведомление о смене аккаунта на все каналы абонента: в Telegram, если он есть, и на почту,
// если она есть, вне его выбора и отписки. О привязке нужно знать везде, где можно достать. В Telegram оно идёт
// в чат, который был у аккаунта при смене, даже если Telegram потом отвязали.
func notifyAll(tx Tx, userID int64, key string, vars map[string]string, now time.Time) error {
	u, err := tx.User(userID)
	if err != nil {
		return err
	}
	if u.TgID != 0 {
		body, err := json.Marshal(NotifyTask{UserID: userID, Key: key, Vars: vars, TgID: u.TgID})
		if err != nil {
			return err
		}
		if _, err := tx.Enqueue(KindNotifyUser, body, now); err != nil {
			return err
		}
	}
	if u.Email == "" {
		return nil
	}
	return enqueueMail(tx, MailTask{UserID: userID, Key: key, Vars: vars, Force: true}, now)
}

// LinkEmailStart отправляет код на новую почту аккаунта. Зовётся только из открытой сессии кабинета.
func (c *Core) LinkEmailStart(ctx context.Context, userID int64, rawEmail string, info LoginInfo) error {
	if !c.emailEnabled() {
		return ErrEmailOff
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	info = cleanInfo(info)
	return c.tx(ctx, func(tx Tx) error {
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if u.Email != "" {
			if u.Email == email {
				return ErrLinkSame
			}
			return ErrLinkHasMail
		}
		return c.newEmailCode(tx, email, CodeLink, userID, u.Lang, info, c.clock.Now())
	})
}

// LinkEmailConfirm проверяет код и привязывает почту к аккаунту. Почта у другого аккаунта: пустой вливается
// (его сессии закрываются, запись удаляется), не пустой даёт ErrLinkBusy, со своим Telegram ErrLinkHasTg, данные
// остаются как были. Об итоге узнают и в Telegram, и на новую почту.
func (c *Core) LinkEmailConfirm(ctx context.Context, userID int64, rawEmail, code string, info LoginInfo) (User, error) {
	if !c.emailEnabled() {
		return User{}, ErrEmailOff
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return User{}, err
	}
	info = cleanInfo(info)
	code = trimCode(code)
	var out User
	var verr error
	err = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if err := countTry(tx, "emailv:ip:"+info.limitKey(), emailVerifyIP, emailWindow, now); err != nil {
			return err
		}
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if u.Email != "" {
			return ErrLinkHasMail
		}
		if verr = c.checkEmailCode(tx, email, CodeLink, userID, code, now); verr != nil {
			if verr == ErrEmailCode {
				return nil // попытка записана: коммитим, ошибку отдаём после
			}
			return verr
		}
		absorbed := int64(0)
		switch other, err := tx.UserByEmail(email); {
		case err == nil && other.ID == userID:
			return ErrLinkSame
		case err == nil:
			// Telegram у аккаунта один: аккаунт почты со своим Telegram не вливается, его Telegram остаётся при нём.
			if other.TgID != 0 {
				return ErrLinkHasTg
			}
			if err := absorbInto(tx, u, other); err != nil {
				return err
			}
			absorbed = other.ID
		case err != ErrNotFound:
			return err
		}
		if err := tx.SetUserEmail(userID, email, now); err != nil {
			return err
		}
		if err := tx.AddAccountLink(AccountLink{UserID: userID, Kind: LinkKindEmail, AbsorbedID: absorbed, At: now}); err != nil {
			return err
		}
		if err := notifyAll(tx, userID, "notify.link_email", map[string]string{"email": email}, now); err != nil {
			return err
		}
		out, err = tx.User(userID)
		return err
	})
	if err != nil {
		return User{}, err
	}
	if verr != nil {
		return User{}, verr
	}
	return out, nil
}

// LinkTgStarted это начатая привязка Telegram: nonce идёт в ссылку бота.
type LinkTgStarted struct {
	Nonce     string
	ExpiresAt time.Time
}

// LinkTgStart выдаёт ссылку для привязки Telegram к аккаунту по почте. Зовётся только из открытой сессии кабинета.
func (c *Core) LinkTgStart(ctx context.Context, userID int64) (LinkTgStarted, error) {
	st := LinkTgStarted{Nonce: randomToken()}
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if u.TgID != 0 {
			return ErrLinkHasTg
		}
		if err := countTry(tx, "linktg:"+itoa(userID), linkTgStart, emailWindow, now); err != nil {
			return err
		}
		if err := tx.CloseTgLinks(userID, now); err != nil {
			return err
		}
		st.ExpiresAt = now.Add(linkTgTTL)
		_, err = tx.CreateTgLink(TgLink{NonceHash: sha(st.Nonce), UserID: userID, CreatedAt: now, ExpiresAt: st.ExpiresAt})
		return err
	})
	return st, err
}

// LinkTgPrompt это то, что бот показывает тому, кто открыл ссылку: к какой почте привяжется этот Telegram.
type LinkTgPrompt struct {
	ID    int64
	Email string // маска: i***@example.com
}

// LinkTgOpen это абонент в боте открыл ссылку привязки. Первый, кто открыл, занимает ссылку. Устаревшая, использованная
// и неизвестная ссылка: ErrLinkGone. Telegram уже у аккаунта с деньгами или подпиской: ErrLinkBusy сразу, до нажатия,
// у аккаунта со своей почтой: ErrLinkHasMail.
func (c *Core) LinkTgOpen(ctx context.Context, nonce string, tgID int64) (LinkTgPrompt, error) {
	var p LinkTgPrompt
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		l, err := tx.TgLinkByNonce(sha(nonce))
		if err != nil || !l.UsedAt.IsZero() || !now.Before(l.ExpiresAt) || (l.TgID != 0 && l.TgID != tgID) {
			return ErrLinkGone
		}
		u, err := activeUser(tx, l.UserID)
		if err != nil {
			return err
		}
		if u.TgID != 0 {
			return ErrLinkHasTg
		}
		if other, err := tx.UserByTg(tgID); err == nil {
			if other.Email != "" {
				return ErrLinkHasMail
			}
			if err := absorbable(tx, other); err != nil {
				return err
			}
		} else if err != ErrNotFound {
			return err
		}
		l.TgID = tgID
		if err := tx.SaveTgLink(l); err != nil {
			return err
		}
		p = LinkTgPrompt{ID: l.ID, Email: maskEmail(u.Email)}
		return nil
	})
	return p, err
}

// LinkTgConfirm это нажатие «Да, это я» в боте. Нажать может только тот, кто открыл ссылку, один раз.
// Telegram уже у пустого аккаунта: он вливается. У не пустого: ErrLinkBusy, у аккаунта со своей почтой:
// ErrLinkHasMail, данные не тронуты.
func (c *Core) LinkTgConfirm(ctx context.Context, linkID, pressedBy int64, username string) (User, error) {
	var out User
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		l, err := tx.TgLink(linkID)
		if err != nil || l.TgID == 0 || l.TgID != pressedBy || !l.UsedAt.IsZero() || !now.Before(l.ExpiresAt) {
			return ErrLinkGone
		}
		u, err := activeUser(tx, l.UserID)
		if err != nil {
			return err
		}
		if u.TgID != 0 {
			return ErrLinkHasTg
		}
		absorbed := int64(0)
		switch other, err := tx.UserByTg(pressedBy); {
		case err == nil:
			// Почта у аккаунта одна: аккаунт Telegram со своей почтой не вливается, его почта остаётся при нём.
			if other.Email != "" {
				return ErrLinkHasMail
			}
			if err := absorbInto(tx, u, other); err != nil {
				return err
			}
			absorbed = other.ID
		case err != ErrNotFound:
			return err
		}
		if err := tx.SetUserTg(u.ID, pressedBy, username); err != nil {
			return err
		}
		if _, err := keepTgTrial(tx, u.ID, pressedBy); err != nil {
			return err
		}
		l.UsedAt = now
		if err := tx.SaveTgLink(l); err != nil {
			return err
		}
		if err := tx.AddAccountLink(AccountLink{UserID: u.ID, Kind: LinkKindTelegram, AbsorbedID: absorbed, At: now}); err != nil {
			return err
		}
		// Имя в панели считается по Telegram ID: подписку приводим к новому имени.
		if s, err := tx.SubByUser(u.ID); err == nil {
			if err := enqueueSync(tx, s.ID, now); err != nil {
				return err
			}
		} else if err != ErrNotFound {
			return err
		}
		if err := notifyAll(tx, u.ID, "notify.link_tg", nil, now); err != nil {
			return err
		}
		out, err = tx.User(u.ID)
		return err
	})
	return out, err
}

// LinkTgCancel это «Нет» в боте: ссылка гаснет, привязки нет.
func (c *Core) LinkTgCancel(ctx context.Context, linkID, pressedBy int64) error {
	return c.tx(ctx, func(tx Tx) error {
		l, err := tx.TgLink(linkID)
		if err != nil || l.TgID != pressedBy || !l.UsedAt.IsZero() {
			return ErrLinkGone
		}
		l.UsedAt = c.clock.Now()
		return tx.SaveTgLink(l)
	})
}

// maskEmail прячет почту: первая буква и домен. Бот показывает её тому, кто открыл ссылку, а он может быть чужим.
func maskEmail(email string) string {
	at := len(email)
	for i := len(email) - 1; i >= 0; i-- {
		if email[i] == '@' {
			at = i
			break
		}
	}
	if at == 0 || at >= len(email) {
		return "***"
	}
	return email[:1] + "***" + email[at:]
}
