package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// withURL пересобирает ядро окружения с публичным адресом: письма ведут по нему в кабинет.
func (e *emailEnv) withURL() {
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Mailer: e.mail,
		OwnerID: owner, PublicURL: "https://vpn.example/"})
}

func (e *emailEnv) mailKeys() []string {
	var keys []string
	for _, m := range e.mail.Messages() {
		keys = append(keys, m.Key)
	}
	return keys
}

func (e *emailEnv) msg(key string) (core.MailMessage, bool) {
	for _, m := range e.mail.Messages() {
		if m.Key == key {
			return m, true
		}
	}
	return core.MailMessage{}, false
}

func (e *emailEnv) buy30(t *testing.T, userID int64) {
	t.Helper()
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), userID, 5000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, userID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
}

// Подписка кончается через 3 дня: у почтового абонента ушло письмо с датой и ссылкой на кабинет, где продлевают.
func TestEmailUserRemindMail(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	e.clock.Add(27 * 24 * time.Hour) // осталось 3 дня
	if n, err := e.c.RemindDue(ctx); err != nil || n != 1 {
		t.Fatalf("напоминание: %d %v", n, err)
	}
	e.process(t)
	m, ok := e.msg("notify.remind")
	if !ok {
		t.Fatalf("письма-напоминания нет: %v", e.mailKeys())
	}
	if m.To != "ivan@example.com" || m.Vars["days"] != "3" || m.Vars["until"] != t0.Add(30*24*time.Hour).Format("02.01.2006") || m.Vars["url"] != "https://vpn.example/app/" {
		t.Fatalf("письмо: %+v", m)
	}
	if len(e.notes.ToUsers) != 0 {
		t.Fatalf("в Telegram почтовому абоненту ушло: %+v", e.notes.ToUsers)
	}
}

func TestEmailUserExpiredAndTopupMail(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.pay(t, e.u.ID, 20000)
	e.process(t)
	for _, key := range []string{"notify.bought", "notify.expired", "notify.topup"} {
		if _, ok := e.msg(key); !ok {
			t.Errorf("нет письма %s, ушли: %v", key, e.mailKeys())
		}
	}
	if len(e.notes.ToUsers) != 0 {
		t.Fatalf("в Telegram почтовому абоненту ушло: %+v", e.notes.ToUsers)
	}
}

// Чек о покупке приходит один раз, и только тем, кому письма положены.
func TestPurchaseReceiptOnlyWhereWanted(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	tgOnly := e.botUser(t, 8001)
	withMail := e.newUser(t, 8002, "chose@example.com")
	if err := e.c.SetNotifyMail(ctx, withMail.ID, true); err != nil {
		t.Fatal(err)
	}
	e.buy30(t, tgOnly.ID)
	e.buy30(t, withMail.ID)
	var to []string
	for _, m := range e.mail.Messages() {
		if m.Key == "notify.bought" {
			to = append(to, m.To)
		}
	}
	if len(to) != 1 || to[0] != "chose@example.com" {
		t.Fatalf("чеки ушли на %v, ждали один на chose@example.com", to)
	}
	if len(e.notes.ToUsers) != 0 {
		t.Fatalf("после покупки в Telegram ушло лишнее сообщение: %+v", e.notes.ToUsers)
	}
}

// Абонент с Telegram, выбравший письма, получает напоминание и там и там.
func TestNotifyBothChannelsWhenChosen(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	u := e.newUser(t, 8002, "chose@example.com")
	if err := e.c.SetNotifyMail(ctx, u.ID, true); err != nil {
		t.Fatal(err)
	}
	e.buy30(t, u.ID)
	e.mail.Sent, e.notes.ToUsers = nil, nil
	e.clock.Add(27 * 24 * time.Hour)
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if tg, mails := e.sentTo("notify.remind"); tg != 1 || mails != 1 {
		t.Fatalf("Telegram %d, почта %d, ждали по одному", tg, mails)
	}
}

func TestMailChoiceRules(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	noMail := e.botUser(t, 8001)
	if err := e.c.SetNotifyMail(ctx, noMail.ID, true); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("письма без почты: %v", err)
	}
	if err := e.c.SetNotifyMail(ctx, noMail.ID, false); err != nil {
		t.Fatalf("выключить можно всегда: %v", err)
	}
	if err := e.c.Ban(ctx, core.AsActor(owner), e.u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetNotifyMail(ctx, e.u.ID, true); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненный: %v", err)
	}
}

// Отписка гасит напоминания, чек и сообщения о безопасности остаются.
func TestUnsubscribedKeepsServiceMail(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if err := e.c.SetMailSubscription(ctx, e.u.ID, false); err != nil {
		t.Fatal(err)
	}
	e.buy30(t, e.u.ID)
	e.clock.Add(27 * 24 * time.Hour)
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if _, ok := e.msg("notify.remind"); ok {
		t.Fatal("напоминание ушло после отписки")
	}
	if _, ok := e.msg("notify.bought"); !ok {
		t.Fatalf("чек не ушёл после отписки: %v", e.mailKeys())
	}
	// Возврат в рассылку.
	if err := e.c.SetMailSubscription(ctx, e.u.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(48 * time.Hour) // осталось 1 день: следующая отметка напоминаний
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if _, ok := e.msg("notify.remind"); !ok {
		t.Fatalf("после возврата напоминаний нет: %v", e.mailKeys())
	}
}

// Отписка между постановкой письма и отправкой тоже действует.
func TestUnsubscribeAfterQueueing(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	e.clock.Add(27 * 24 * time.Hour)
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetMailSubscription(ctx, e.u.ID, false); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if _, ok := e.msg("notify.remind"); ok {
		t.Fatal("напоминание ушло после отписки, сделанной до отправки")
	}
}
