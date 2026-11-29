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
	emailPerAddress = 3
	emailPerIP      = 10
	emailVerifyIP   = 30
	emailWindow     = time.Hour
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

// emailEnabled говорит, что вход по почте включён и почта настроена.
func (c *Core) emailEnabled() bool { return c.cfg.Bool("mail.enabled") }

// EmailOn говорит, что вход по почте и письма включены. Кабинет по нему показывает форму входа.
func (c *Core) EmailOn() bool { return c.emailEnabled() }

// newEmailCode выдаёт код на адрес внутри транзакции: считает пределы, гасит прежние коды, пишет строку и ставит письмо.
// Одинаковые действия для известного и неизвестного адреса: по ответу и времени не понять, есть ли он у нас.
func (c *Core) newEmailCode(tx Tx, email, purpose string, userID int64, lang string, info LoginInfo, now time.Time) error {
	if c.disposable(email) {
		return ErrEmailBlock
	}
	// Общий предел писем в минуту: защита ящика сервера и репутации отправителя при распределённом переборе адресов.
	if err := countTry(tx, "email:all", max(1, int(c.cfg.Int("mail.per_minute"))), time.Minute, now); err != nil {
		return err
	}
	if err := countTry(tx, "email:ip:"+info.limitKey(), emailPerIP, emailWindow, now); err != nil {
		return err
	}
	if err := countTry(tx, "email:addr:"+c.emailKeyPart(email), emailPerAddress, emailWindow, now); err != nil {
		return err
	}
	if err := tx.CloseEmailCodes(email, purpose, userID, now); err != nil {
		return err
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
// верный адрес, а аккаунт заводится только после верного кода. Отказывают только неверный адрес, выключенная почта,
// запрещённый домен и пределы.
func (c *Core) EmailStart(ctx context.Context, rawEmail, lang string, info LoginInfo) error {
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

// checkEmailCode сверяет код с последним выданным. Неверный ввод и сгоревший код дают одну ошибку ErrEmailCode.
// Пятый неверный ввод сжигает код. Состояние попыток записывается и при отказе, поэтому вызывающий не откатывает
// транзакцию на ErrEmailCode, а возвращает nil и отдаёт ошибку наружу после коммита.
func (c *Core) checkEmailCode(tx Tx, email, purpose string, userID int64, code string, now time.Time) error {
	ec, err := tx.LatestEmailCode(email, purpose, userID)
	if err != nil || !ec.Live(now) {
		return ErrEmailCode
	}
	want := c.emailCodeFor(ec)
	if len(code) == len(want) && subtle.ConstantTimeCompare([]byte(code), []byte(want)) == 1 {
		ec.UsedAt = now
		return tx.SaveEmailCode(ec)
	}
	ec.Attempts++
	if ec.Attempts >= emailCodeAttempts {
		ec.UsedAt = now
	}
	if err := tx.SaveEmailCode(ec); err != nil {
		return err
	}
	return ErrEmailCode
}

// EmailVerify проверяет код и открывает сессию кабинета в браузере. Нет аккаунта с такой почтой: он заводится.
// Забаненному сессия не выдаётся.
func (c *Core) EmailVerify(ctx context.Context, rawEmail, code string, info LoginInfo) (string, User, error) {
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
			u, err = c.registerEmailTx(tx, email, c.cfg.String("lang.default"), now)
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
