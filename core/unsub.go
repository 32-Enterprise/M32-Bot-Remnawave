package core

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// unsubTTL это срок ссылки отписки: письмо могут открыть через месяцы.
const unsubTTL = 400 * 24 * time.Hour

// unsubToken собирает ссылку отписки для письма абоненту: номер, срок, случайный nonce и отпечаток почты, подписанные
// ключом сервера. Отпечаток привязывает ссылку к адресу: даже если номер когда-нибудь достанется другому, чужая ссылка
// его не отпишет.
// Каждое письмо получает свой nonce, и использовать его можно один раз.
func (c *Core) unsubToken(u User, now time.Time) string {
	n := make([]byte, 12)
	_, _ = rand.Read(n) // rand.Read в Go не возвращает ошибку
	payload := strconv.FormatInt(u.ID, 10) + ":" + strconv.FormatInt(now.Add(unsubTTL).Unix(), 10) + ":" + hex.EncodeToString(n) + ":" + c.emailKeyPart(u.Email)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + c.unsubSig(payload)
}

func (c *Core) unsubSig(payload string) string {
	m := hmac.New(sha256.New, c.mailKey)
	m.Write([]byte("worker/unsub/v1\x00" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// maxUnsubToken это предел длины ссылки: настоящая короче 150 знаков.
const maxUnsubToken = 300

// ParseUnsubToken проверяет подпись и срок ссылки отписки. Ничего не записывает и не говорит, использована ли она.
// Любая порча даёт ErrInvalid: по ответу не понять, что именно не так.
func (c *Core) ParseUnsubToken(token string) (userID int64, nonce, tag string, err error) {
	if len(token) == 0 || len(token) > maxUnsubToken {
		return 0, "", "", ErrInvalid
	}
	enc, sig, ok := strings.Cut(token, ".")
	if !ok {
		return 0, "", "", ErrInvalid
	}
	raw, derr := base64.RawURLEncoding.DecodeString(enc)
	if derr != nil {
		return 0, "", "", ErrInvalid
	}
	payload := string(raw)
	if !hmac.Equal([]byte(sig), []byte(c.unsubSig(payload))) {
		return 0, "", "", ErrInvalid
	}
	parts := strings.Split(payload, ":")
	if len(parts) != 4 {
		return 0, "", "", ErrInvalid
	}
	id, err1 := strconv.ParseInt(parts[0], 10, 64)
	exp, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil || id <= 0 || parts[2] == "" || parts[3] == "" || !c.clock.Now().Before(time.Unix(exp, 0)) {
		return 0, "", "", ErrInvalid
	}
	return id, parts[2], parts[3], nil
}

// UnsubscribeLang проверяет ссылку отписки и отдаёт язык абонента для страницы. Ссылку не расходует: её открывают
// и почтовые сканеры, а отписывает только отдельный запрос.
func (c *Core) UnsubscribeLang(ctx context.Context, token string) (string, error) {
	id, _, tag, err := c.ParseUnsubToken(token)
	if err != nil {
		return "", err
	}
	u, err := c.store.User(ctx, id)
	if err != nil || u.Email == "" || c.emailKeyPart(u.Email) != tag {
		return "", ErrInvalid
	}
	return u.Lang, nil
}

// Unsubscribe отписывает абонента от напоминаний и новостей по ссылке из письма. Ссылка одноразовая: повтор того же
// запроса ничего не меняет и не считается ошибкой (клиент мог повторить запрос), поэтому отписанному после возврата
// в рассылку старая ссылка его не отпишет второй раз. Служебные письма продолжают идти.
func (c *Core) Unsubscribe(ctx context.Context, token string) (lang string, err error) {
	id, nonce, tag, err := c.ParseUnsubToken(token)
	if err != nil {
		return "", err
	}
	err = c.tx(ctx, func(tx Tx) error {
		u, err := tx.User(id)
		if err != nil || u.Email == "" || c.emailKeyPart(u.Email) != tag {
			return ErrInvalid
		}
		lang = u.Lang
		fresh, err := tx.AddNotice(id, "unsub", nonce, c.clock.Now())
		if err != nil || !fresh {
			return err
		}
		return tx.SetMailOff(id, true)
	})
	return lang, err
}
