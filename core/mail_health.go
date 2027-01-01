package core

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

// mailFailAlert это число отказов почты подряд, после которого владелец получает тревогу и пункт «Нужно внимание».
// Один отказ бывает и у исправной почты (сервер занят), три подряд с паузами 5 с и 30 с уже нет.
const mailFailAlert = 3

// mailHealth это серия отказов почты подряд с последнего ушедшего письма. Живёт в памяти: после перезапуска серия
// считается заново, письма в очереди повторяются и снова её набирают.
type mailHealth struct {
	mu      sync.Mutex
	fails   int
	since   time.Time // первый отказ серии
	alerted bool      // тревога о серии уже ушла владельцу
}

// maskedErr это ошибка почты, в тексте которой адрес абонента заменён маской. Код ошибки ядра у неё прежний.
type maskedErr struct {
	err error
	to  string
}

func (e maskedErr) Error() string { return strings.ReplaceAll(e.err.Error(), e.to, maskEmail(e.to)) }
func (e maskedErr) Unwrap() error { return e.err }

// mailFailed записывает отказ почты в журнал и в серию. Текст ошибки идёт через фильтр секретов, адрес абонента
// в нём заменён маской. На mailFailAlert-м отказе подряд владелец получает одну тревогу в тему «Ошибки» с текстом
// ошибки: следующая будет только после ушедшего письма и новой серии.
func (c *Core) mailFailed(ctx context.Context, m MailMessage, err error) {
	if m.To != "" {
		err = maskedErr{err: err, to: m.To}
	}
	text := c.shortErr(err)
	c.log.Warn("письмо не ушло", "key", m.Key, "to", maskEmail(m.To), "err", text)
	now := c.clock.Now()
	h := &c.mailHealth
	h.mu.Lock()
	if h.fails == 0 {
		h.since = now
	}
	h.fails++
	n := h.fails
	alert := n >= mailFailAlert && !h.alerted
	if alert {
		h.alerted = true
	}
	h.mu.Unlock()
	if !alert {
		return
	}
	task := AdminTask{Topic: TopicErrors, Key: "admin.mail_failed",
		Vars: map[string]string{"count": strconv.Itoa(n), "error": text}}
	if terr := c.tx(ctx, func(tx Tx) error { return enqueueAdmin(tx, task, now) }); terr != nil {
		c.log.Error("тревога об отказах почты не записана", "err", c.shortErr(terr))
		h.mu.Lock()
		h.alerted = false
		h.mu.Unlock()
	}
}

// mailSent обрывает серию отказов: письмо ушло, почта работает.
func (c *Core) mailSent() {
	h := &c.mailHealth
	h.mu.Lock()
	h.fails, h.since, h.alerted = 0, time.Time{}, false
	h.mu.Unlock()
}

// mailFailing отдаёт серию отказов почты: сколько подряд и с какого момента. ok false: серии нет или она короче
// порога тревоги.
func (c *Core) mailFailing() (int, time.Time, bool) {
	h := &c.mailHealth
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.fails, h.since, h.fails >= mailFailAlert
}

// codeLost записывает в журнал письмо с кодом, которое закрыто без отправки: код уже использован, истёк или удалён.
// attempts это сколько раз письмо не ушло до этого.
func (c *Core) codeLost(key, to string, attempts int) {
	c.log.Warn("письмо с кодом не ушло: код уже не действует, задача закрыта", "key", key, "to", maskEmail(to),
		"attempts", attempts)
}
