package core

import (
	"context"
	"errors"
)

// KindMail это задача очереди: письмо абоненту. В ней номер абонента, ключ текста и подстановки;
// адрес берётся из базы в момент отправки, поэтому смена почты между постановкой и отправкой письмо не теряет.
const KindMail = "notify.mail"

// MailTask это письмо по уведомлению: тот же ключ и подстановки, что у сообщения бота.
type MailTask struct {
	UserID int64             `json:"user_id"`
	Key    string            `json:"key"`
	Vars   map[string]string `json:"vars,omitempty"`
}

// MailMessage это письмо, готовое к отправке: текст по ключу и языку собирает отправитель.
type MailMessage struct {
	To   string
	Lang string
	Key  string
	Vars map[string]string
	// Unsubscribe это адрес отписки в один клик (RFC 8058). Пусто у служебных писем.
	Unsubscribe string
}

// Mailer отправляет письма. Реализует его пакет mail, в тестах стоит фейк из coretest.
type Mailer interface {
	Send(ctx context.Context, m MailMessage) error
}

// ErrMailOff значит, что почта не настроена или выключена. Задача письма в этом случае считается выполненной:
// повторять её бессмысленно, а очередь не должна копить письма, которые никто не отправит.
var ErrMailOff = errors.New("почта выключена")

type noMailer struct{}

func (noMailer) Send(context.Context, MailMessage) error { return ErrMailOff }

// serviceMail это письма, которые идут и после отписки: чек и сообщения о безопасности аккаунта.
var serviceMail = map[string]bool{
	"notify.bought":         true,
	"notify.bought_queued":  true,
	"notify.topup":          true,
	"notify.refunded":       true,
	"notify.pay_review":     true,
	"notify.support_reply":  true,
	"notify.account_linked": true,
	"mail.code":             true,
	"mail.link_code":        true,
}

// IsServiceMail говорит, что письмо с этим ключом служебное: без отписки и после неё.
func IsServiceMail(key string) bool { return serviceMail[key] }

// mailWanted говорит, нужно ли письмо по уведомлению этому абоненту. Письмо идёт тем, у кого нет Telegram,
// и тем, кто выбрал письма. Отписавшийся получает только служебные.
func mailWanted(u User, key string) bool {
	if u.Email == "" || u.EmailVerifiedAt.IsZero() {
		return false
	}
	if u.TgID != 0 && !u.NotifyMail {
		return false
	}
	return !u.MailOff || serviceMail[key]
}
