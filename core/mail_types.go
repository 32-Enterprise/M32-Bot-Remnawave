package core

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// KindMail это задача очереди: письмо абоненту. В ней номер абонента, ключ текста и подстановки;
// адрес берётся из базы в момент отправки, поэтому смена почты между постановкой и отправкой письмо не теряет.
const KindMail = "notify.mail"

// MailTask это письмо по уведомлению: тот же ключ и подстановки, что у сообщения бота.
//
// Письмо с кодом входа или привязки несёт номер кода CodeID: адрес и сам код берутся из строки кода при отправке.
// Так код не лежит в очереди открытым текстом, а истёкший или использованный код письмом уже не уходит.
type MailTask struct {
	UserID int64             `json:"user_id,omitempty"`
	Key    string            `json:"key"`
	Vars   map[string]string `json:"vars,omitempty"`
	CodeID int64             `json:"code_id,omitempty"`
	// Force шлёт письмо вне выбора абонента: о привязке к аккаунту нужно знать на всех его каналах.
	Force bool   `json:"force,omitempty"`
	Lang  string `json:"lang,omitempty"` // язык письма с кодом: у адреса без аккаунта абонента нет
}

func enqueueMail(tx Tx, t MailTask, now time.Time) error {
	body, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindMail, body, now)
	return err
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

// serviceMail это письма, которые идут и после отписки: чек и всё о деньгах абонента (списание с баланса и возврат
// на него, начисление, выплата, счёт, итог автопродления с баланса и автоплатежа) и сообщения о безопасности
// аккаунта.
var serviceMail = map[string]bool{
	"notify.bought":                  true,
	"notify.bought_queued":           true,
	"notify.price_changed":           true,
	"notify.topup":                   true,
	"notify.refunded":                true,
	"notify.pay_review":              true,
	"notify.pay_expired":             true,
	"notify.autorenew_ok":            true,
	"notify.autorenew_fail":          true,
	"notify.autorenew_off":           true,
	"notify.after_trial":             true,
	"notify.after_trial_unavailable": true,
	"notify.plan_dropped":            true,
	"notify.plan_closed":             true,
	"notify.plan_closed_rest":        true,
	"notify.gift_closed":             true,
	"notify.gift_closed_rest":        true,
	"notify.gift_refunded":           true,
	"notify.ref_bonus":               true,
	"notify.withdraw_paid":           true,
	"notify.withdraw_rejected":       true,
	"notify.recurring_ok":            true,
	"notify.recurring_failed":        true,
	"notify.recurring_on":            true,
	"notify.recurring_not_saved":     true,
	"notify.recurring_retry":         true,
	"notify.recurring_paused_fails":  true,
	"notify.recurring_paused_price":  true,
	"notify.recurring_paused_tariff": true,
	"notify.recurring_off_admin":     true,
	"notify.recurring_resubscribe":   true,
	"notify.support_reply":           true,
	"notify.link_email":              true,
	"notify.link_tg":                 true,
	"notify.unlink_tg":               true,
	"mail.code":                      true,
	"mail.link_code":                 true,
	"mail.attempts":                  true,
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
