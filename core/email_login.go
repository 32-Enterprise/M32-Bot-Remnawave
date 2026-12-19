package core

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Пределы запросов кода: писем на адрес за час, писем с одного IP за час, неверных вводов с IP за час.
const (
	emailPerIP    = 10
	emailVerifyIP = 30
	emailWindow   = time.Hour
)

// emailCodeFor считает код из письма. Секретный ключ сервера не лежит в базе: по одной базе код не восстановить.
func (c *Core) emailCodeFor(ec EmailCode) string {
	m := hmac.New(sha256.New, c.mailKey)
	m.Write([]byte("worker/email-code/v1\x00" + ec.Purpose + "\x00" + ec.Email + "\x00" + strconv.FormatInt(ec.ID, 10) + "\x00"))
	m.Write(ec.Salt)
	n := binary.BigEndian.Uint64(m.Sum(nil)[:8]) % 1_000_000
	return fmt.Sprintf("%0*d", emailCodeDigits, n)
}

// emailKeyPart это короткий отпечаток адреса для ключей счётчиков: сам адрес в таблице пределов не хранится.
func (c *Core) emailKeyPart(email string) string {
	m := hmac.New(sha256.New, c.mailKey)
	m.Write([]byte("worker/email-limit/v1\x00" + email))
	return fmt.Sprintf("%x", m.Sum(nil)[:8])
}

// emailEnabled говорит, что вход по почте включён и почта настроена: заданы адрес SMTP-сервера и отправителя.
func (c *Core) emailEnabled() bool { return c.cfg.Bool("mail.enabled") && c.mailMissing() == "" }

// mailMissing отдаёт первую пустую настройку SMTP, без которой письма не уходят: адрес сервера или отправителя.
// Пусто, когда почта выключена или настроена.
func (c *Core) mailMissing() string {
	switch {
	case !c.cfg.Bool("mail.enabled"):
		return ""
	case c.cfg.String("mail.host") == "":
		return "mail.host"
	case c.cfg.String("mail.from") == "":
		return "mail.from"
	}
	return ""
}

// EmailOn говорит, что вход по почте и письма включены, а Mini App и кабинет открыты. Кабинет по нему показывает
// форму входа.
func (c *Core) EmailOn() bool { return c.Feature(FeatureApp) && c.emailEnabled() }

// Пределы запросов кода. Письма на адрес считаются отдельно от IP: счётчик «адрес и IP» не даёт постороннему
// исчерпать запросы владельца, а общий счётчик на адрес у IP, с которого владелец уже входил, не действует.
const (
	emailPerPair    = 3  // писем на пару «адрес и IP» в час
	emailPerPairOwn = 10 // то же с IP, с которого в этот аккаунт уже входили
	emailPerAddress = 10 // писем на адрес в час со всех IP
)

// newEmailCode выдаёт код на адрес внутри транзакции: считает пределы, держит не больше трёх живых кодов, пишет строку
// и ставит письмо. Одинаковые действия для известного и неизвестного адреса: по ответу и времени не понять, есть ли он у нас.
func (c *Core) newEmailCode(tx Tx, email, purpose string, userID int64, lang string, info LoginInfo, now time.Time) error {
	if c.disposable(email) {
		return ErrEmailBlock
	}
	if locked, err := c.emailLocked(tx, email, now); err != nil || locked {
		if err == nil {
			err = ErrTooManyTries
		}
		return err
	}
	// Общий предел писем в минуту: защита ящика сервера и репутации отправителя при распределённом переборе адресов.
	if err := countTry(tx, "email:all", max(1, int(c.cfg.Int("mail.per_minute"))), time.Minute, now); err != nil {
		return err
	}
	if err := countTry(tx, "email:ip:"+info.limitKey(), emailPerIP, emailWindow, now); err != nil {
		return err
	}
	// Знакомый IP смягчает пределы только владельцу адреса. Кто просит код привязки, адрес ещё не доказал:
	// IP его собственных сессий пределов на чужой адрес не снимает.
	known := false
	if owner, err := tx.UserByEmail(email); err == nil {
		if known, err = tx.SeenIP(owner.ID, info.IP); err != nil {
			return err
		}
	}
	part := c.emailKeyPart(email)
	pair, total := emailPerPair, emailPerAddress
	if known {
		pair, total = emailPerPairOwn, 0
	}
	if err := countTry(tx, "email:pair:"+part+":"+info.limitKey(), pair, emailWindow, now); err != nil {
		return err
	}
	if total > 0 {
		if err := countTry(tx, "email:addr:"+part, total, emailWindow, now); err != nil {
			return err
		}
	}
	// Живых кодов не больше трёх: новый запрос не гасит прежние, а вытесняет самый старый сверх трёх.
	live, err := tx.LiveEmailCodes(email, purpose, userID, now)
	if err != nil {
		return err
	}
	for len(live) >= emailLiveCodes {
		live[0].UsedAt = now
		if err := tx.SaveEmailCode(live[0]); err != nil {
			return err
		}
		live = live[1:]
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt) // rand.Read в Go не возвращает ошибку
	id, err := tx.CreateEmailCode(EmailCode{Purpose: purpose, Email: email, UserID: userID, Salt: salt, CreatedAt: now, ExpiresAt: now.Add(emailCodeTTL)})
	if err != nil {
		return err
	}
	key := "mail.code"
	if purpose == CodeLink {
		key = "mail.link_code"
	}
	return enqueueMail(tx, MailTask{Key: key, CodeID: id, Lang: lang}, now)
}

// EmailStart отправляет код входа на почту. Ответ один и тот же, есть такой абонент или нет: код уходит на любой
// верный адрес, а аккаунт заводится только после верного кода. Отказывают только выключенные Mini App и кабинет
// (E1007, как вход через бота), неверный адрес, выключенная почта, запрещённый домен и пределы.
func (c *Core) EmailStart(ctx context.Context, rawEmail, lang string, info LoginInfo) error {
	if err := c.Need(FeatureApp); err != nil {
		return err
	}
	if !c.emailEnabled() {
		return ErrEmailOff
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}
	info = cleanInfo(info)
	return c.tx(ctx, func(tx Tx) error {
		return c.newEmailCode(tx, email, CodeLogin, 0, c.Lang(lang), info, c.clock.Now())
	})
}

// Пределы неверных вводов: на адрес за сутки, дальше вход по этому адресу закрыт на сутки; всего по базе за час.
const (
	emailFailPerAddress = 10
	emailFailWindow     = 24 * time.Hour
	emailLockFor        = 24 * time.Hour
)

// emailLocked говорит, закрыт ли вход по этому адресу после череды неверных кодов.
func (c *Core) emailLocked(tx Tx, email string, now time.Time) (bool, error) {
	n, until, err := tx.Limit("emaillock:" + c.emailKeyPart(email))
	return err == nil && n > 0 && now.Before(until), err
}

// checkEmailCode сверяет код с живыми кодами адреса: подходит любой из них. Верный код гасит все. Неверный ввод
// и отсутствие живых кодов дают одну ошибку ErrEmailCode. Пятый неверный ввод сжигает код, десятый за сутки
// закрывает вход по адресу на сутки, а превышение общего потолка по всей базе закрывает проверки до конца часа.
// Состояние попыток записывается и при отказе, поэтому вызывающий не откатывает транзакцию на ErrEmailCode,
// а возвращает nil и отдаёт ошибку наружу после коммита.
func (c *Core) checkEmailCode(tx Tx, email, purpose string, userID int64, code string, now time.Time) error {
	if locked, err := c.emailLocked(tx, email, now); err != nil || locked {
		if err == nil {
			err = ErrTooManyTries
		}
		return err
	}
	if n, until, err := tx.Limit("emailfail:all"); err != nil {
		return err
	} else if m := int(c.cfg.Int("mail.fail_per_hour")); m > 0 && n >= m && now.Before(until) {
		return ErrTooManyTries
	}
	live, err := tx.LiveEmailCodes(email, purpose, userID, now)
	if err != nil {
		return err
	}
	if len(live) == 0 {
		return ErrEmailCode
	}
	good := false
	for _, ec := range live {
		want := c.emailCodeFor(ec)
		if len(code) == len(want) && subtle.ConstantTimeCompare([]byte(code), []byte(want)) == 1 {
			good = true
		}
	}
	for _, ec := range live {
		switch {
		case good:
			ec.UsedAt = now
		default:
			ec.Attempts++
			if ec.Attempts >= emailCodeAttempts {
				ec.UsedAt = now
			}
		}
		if err := tx.SaveEmailCode(ec); err != nil {
			return err
		}
	}
	if good {
		return nil
	}
	if err := c.noteEmailFail(tx, email, now); err != nil {
		return err
	}
	return ErrEmailCode
}

// noteEmailFail считает неверный ввод: на адрес (десятый за сутки закрывает вход по нему и предупреждает владельца
// ящика письмом) и по всей базе (потолок в час, превышение тревожит владельца сервиса).
func (c *Core) noteEmailFail(tx Tx, email string, now time.Time) error {
	part := c.emailKeyPart(email)
	n, until, err := tx.Limit("emailfail:" + part)
	if err != nil {
		return err
	}
	if !now.Before(until) {
		n, until = 0, now.Add(emailFailWindow)
	}
	if n++; n >= emailFailPerAddress {
		if err := tx.SetLimit("emaillock:"+part, 1, now.Add(emailLockFor)); err != nil {
			return err
		}
		n, until = 0, now
		if u, err := tx.UserByEmail(email); err == nil {
			if err := enqueueMail(tx, MailTask{UserID: u.ID, Key: "mail.attempts", Force: true}, now); err != nil {
				return err
			}
		}
	}
	if err := tx.SetLimit("emailfail:"+part, n, until); err != nil {
		return err
	}
	all, allUntil, err := tx.Limit("emailfail:all")
	if err != nil {
		return err
	}
	if !now.Before(allUntil) {
		all, allUntil = 0, now.Add(time.Hour)
	}
	all++
	if err := tx.SetLimit("emailfail:all", all, allUntil); err != nil {
		return err
	}
	if m := int(c.cfg.Int("mail.fail_per_hour")); m > 0 && all == m {
		return c.alert(tx, "admin.mail_bruteforce", map[string]string{"count": itoa(int64(all))}, now)
	}
	return nil
}

// EmailVerify проверяет код и открывает сессию кабинета в браузере. Нет аккаунта с такой почтой: он заводится
// на языке страницы lang, как письмо с кодом (EmailStart). Забаненному сессия не выдаётся. Mini App и кабинет
// выключены: E1007 до проверки кода, аккаунт не заводится.
func (c *Core) EmailVerify(ctx context.Context, rawEmail, code, lang string, info LoginInfo) (string, User, error) {
	if err := c.Need(FeatureApp); err != nil {
		return "", User{}, err
	}
	if !c.emailEnabled() {
		return "", User{}, ErrEmailOff
	}
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return "", User{}, err
	}
	info = cleanInfo(info)
	code = trimCode(code)
	var token string
	var user User
	var verr error
	err = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if err := countTry(tx, "emailv:ip:"+info.limitKey(), emailVerifyIP, emailWindow, now); err != nil {
			return err
		}
		if verr = c.checkEmailCode(tx, email, CodeLogin, 0, code, now); verr != nil {
			if verr == ErrEmailCode {
				return nil // попытка записана: коммитим, ошибку отдаём после
			}
			return verr
		}
		u, err := tx.UserByEmail(email)
		if err == ErrNotFound {
			u, err = c.registerEmailTx(tx, email, c.Lang(lang), now)
		}
		if err != nil {
			return err
		}
		user = u
		token, _, err = c.openSessionTx(tx, u.ID, SessionWeb, info)
		return err
	})
	if err != nil {
		return "", User{}, err
	}
	if verr != nil {
		return "", User{}, verr
	}
	return token, user, nil
}

// registerEmailTx заводит абонента по подтверждённой почте и сообщает админам, как о новом абоненте из бота.
func (c *Core) registerEmailTx(tx Tx, email, lang string, now time.Time) (User, error) {
	if lang == "" {
		lang = "ru"
	}
	u, err := newUserTx(tx, User{Email: email, EmailVerifiedAt: now, Lang: lang, CreatedAt: now}, "")
	if err != nil {
		return u, err
	}
	return u, enqueueAdmin(tx, AdminTask{Topic: TopicNew, Key: "admin.new_user", Vars: userVars(u)}, now)
}

// trimCode убирает пробелы вокруг кода: его часто копируют из письма вместе с ними.
func trimCode(code string) string { return strings.TrimSpace(code) }
