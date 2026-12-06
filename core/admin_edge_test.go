package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// plainConfig прячет запись настроек: ядро видит только чтение.
type plainConfig struct{ core.Config }

// Ядро, собранное без текстов, записи настроек или отправителя рассылки, на правку и тест отвечает ErrInternal
// и ничего не меняет.
func TestAdminWithoutParts(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	bare := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: plainConfig{e.cfg}, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	b, err := e.c.CreateBroadcast(ctx, core.AsActor(owner), core.Broadcast{Segment: core.SegAll, Text: "Привет"})
	if err != nil {
		t.Fatal(err)
	}
	before := e.st.Fingerprint()
	cases := []struct {
		name string
		do   func() error
	}{
		{"правка текста", func() error { _, err := bare.ChangeText(ctx, core.AsActor(owner), "trial.done", "ru", "x"); return err }},
		{"сброс текста", func() error { return bare.ResetText(ctx, core.AsActor(owner), "trial.done", "ru") }},
		{"список текстов", func() error { _, err := bare.TextList(ctx, core.AsActor(owner)); return err }},
		{"настройка", func() error { _, err := bare.SetSetting(ctx, core.AsActor(owner), "trial.days", "7"); return err }},
		{"сброс адресов с сервера", func() error { return bare.AllowAllAdminIPs(ctx) }},
		{"тест рассылки", func() error { return bare.TestBroadcast(ctx, core.AsActor(owner), b.ID) }},
	}
	for _, tc := range cases {
		if err := tc.do(); !errors.Is(err, core.ErrInternal) {
			t.Errorf("%s: ждали ErrInternal, получили %v", tc.name, err)
		}
	}
	if e.st.Fingerprint() != before {
		t.Fatal("ядро без частей что-то изменило")
	}
}

// Команда сервера allow-all сбрасывает список адресов админки без «Да» и пишет в журнал, какой список был.
func TestAllowAllAdminIPs(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "admin.allow_ips", "203.0.113.5"); err != nil {
		t.Fatal(err)
	}
	confirmLast(t, e, true)
	if err := e.c.AllowAllAdminIPs(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.cfg.String("admin.allow_ips"); got != "" {
		t.Fatalf("список адресов после сброса: %q", got)
	}
	log := e.st.Audit()
	if a := log[len(log)-1]; a.Action != "admin.allow_all" || a.AdminTg != owner || a.Details["old"] != "203.0.113.5" {
		t.Fatalf("журнал: %+v", a)
	}
}

// Неверные заявки владельца отклоняются до «Да»: неизвестная настройка, текст или право, неизвестное действие.
func TestOwnerRequestRefusals(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	before := e.st.Fingerprint()
	cases := []struct {
		name string
		do   func() error
		want error
	}{
		{"неизвестная настройка", func() error { _, err := e.c.SetSetting(ctx, core.AsActor(owner), "no.such", "1"); return err }, core.ErrNotFound},
		{"сброс неизвестной настройки", func() error { _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "no.such"); return err }, core.ErrNotFound},
		{"сброс неизвестного текста", func() error { return e.c.ResetText(ctx, core.AsActor(owner), "no.such", "ru") }, core.ErrNotFound},
		{"помощник с неизвестным правом", func() error {
			_, err := e.c.RequestAddHelper(ctx, core.AsActor(owner), 60, []core.Perm{"root"}, helpPw)
			return err
		}, core.ErrInvalid},
		{"неизвестное действие", func() error { _, err := e.c.RequestAction(ctx, core.AsActor(owner), "nope", nil); return err }, core.ErrInvalid},
	}
	for _, tc := range cases {
		if err := tc.do(); !errors.Is(err, tc.want) {
			t.Errorf("%s: ждали %v, получили %v", tc.name, tc.want, err)
		}
	}
	if e.st.Fingerprint() != before {
		t.Fatal("отклонённая заявка что-то изменила")
	}
}

// Новый токен бота, на который Telegram не поставил вебхук, не сохраняется: «Да» отвечает ErrBadToken.
func TestBotTokenWebhookFails(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	e.tg.hookErr = errors.New("Bad Request: bad webhook")
	id, err := e.c.RequestBotToken(ctx, core.AsActor(owner), "123:good")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, id.ID, owner, true); !errors.Is(err, core.ErrBadToken) {
		t.Fatalf("ждали ErrBadToken, получили %v", err)
	}
	if e.cfg.Secret("bot.token") != "" || e.tg.changed != "" {
		t.Fatal("токен без вебхука сохранён")
	}
}

// Рассылка: вторая не запускается, пока идёт первая; закончившуюся не отменить; тест, который Telegram не принял,
// отвечает ErrInternal.
func TestBroadcastStateRefusals(t *testing.T) {
	ctx := context.Background()
	e := newBcEnv(t)
	first := e.running(t, 2)
	second := e.draft(t, core.SegAll)
	if _, err := e.start(owner, second.ID); !errors.Is(err, core.ErrBroadcastBusy) {
		t.Fatalf("вторая рассылка при идущей: %v", err)
	}
	if err := e.c.CancelBroadcast(ctx, core.AsActor(owner), first.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.c.CancelBroadcast(ctx, core.AsActor(owner), first.ID); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("повторная отмена: %v", err)
	}
	e.sender.Fail = map[int64]error{owner: errors.New("Bad Request")}
	if err := e.c.TestBroadcast(ctx, core.AsActor(owner), second.ID); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("тест, который не ушёл: %v", err)
	}
}

// Темы группы админов запоминаются после привязки; без привязанной группы запоминать некуда.
func TestChatTopics(t *testing.T) {
	ctx := context.Background()
	c, _, _ := newCore(t)
	if err := c.SetChatTopics(ctx, map[string]int64{"payments": 3}); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("без группы: %v", err)
	}
	code, err := c.NewChatCode(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.BindChat(ctx, core.AsActor(owner), -100, code); err != nil {
		t.Fatal(err)
	}
	if err := c.SetChatTopics(ctx, map[string]int64{"payments": 3, "security": 7}); err != nil {
		t.Fatal(err)
	}
	ch, err := c.AdminChat(ctx)
	if err != nil || ch.ChatID != -100 || ch.Topics["security"] != 7 || ch.Topics["payments"] != 3 {
		t.Fatalf("группа: %+v %v", ch, err)
	}
}
