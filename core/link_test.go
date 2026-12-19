package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// newUser заводит абонента с Telegram и (по желанию) подтверждённой почтой.
func (e *emailEnv) newUser(t *testing.T, tg int64, email string) core.User {
	t.Helper()
	var id int64
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		u := core.User{TgID: tg, Email: email, Lang: "ru", RefCode: "r" + e164(tg, email), CreatedAt: t0}
		if email != "" {
			u.EmailVerifiedAt = t0
		}
		var err error
		id, err = tx.CreateUser(u)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := e.st.User(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func e164(tg int64, email string) string { return i64s(tg) + email }

// linkCode запрашивает код привязки почты из кабинета аккаунта uid и достаёт его из письма.
func (e *emailEnv) linkCode(t *testing.T, uid int64, email string) string {
	t.Helper()
	count := func() (n int, last core.MailMessage) {
		for _, m := range e.mail.Messages() {
			if m.Key == "mail.link_code" {
				n, last = n+1, m
			}
		}
		return
	}
	before, _ := count()
	if err := e.c.LinkEmailStart(context.Background(), uid, email, web); err != nil {
		t.Fatalf("запрос кода привязки: %v", err)
	}
	e.process(t)
	n, last := count()
	if n != before+1 {
		t.Fatalf("письмо с кодом привязки не пришло: %+v", e.mail.Messages())
	}
	return last.Vars["code"]
}

func (e *emailEnv) userByID(t *testing.T, id int64) (core.User, error) {
	t.Helper()
	return e.st.User(context.Background(), id)
}

func (e *emailEnv) sentTo(key string) (tg, mails int) {
	for _, n := range e.notes.ToUsers {
		if n.Key == key {
			tg++
		}
	}
	for _, m := range e.mail.Messages() {
		if m.Key == key {
			mails++
		}
	}
	return
}

func (e *emailEnv) botUser(t *testing.T, tg int64) core.User { return e.newUser(t, tg, "") }

// Привязал почту: абонент из бота ввёл почту и верный код, почта привязана, уведомление ушло и в Telegram, и на почту.
func TestLinkEmailToTelegramAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "New@Example.com")
	got, err := e.c.LinkEmailConfirm(ctx, u.ID, "new@example.com", code, web)
	if err != nil || got.Email != "new@example.com" || got.EmailVerifiedAt.IsZero() || got.TgID != 4001 {
		t.Fatalf("привязка: %+v (%v)", got, err)
	}
	e.process(t)
	if tg, mails := e.sentTo("notify.link_email"); tg != 1 || mails != 1 {
		t.Fatalf("уведомления о привязке: Telegram %d, почта %d, ждали по одному", tg, mails)
	}
	if log := e.st.AccountLinks(); len(log) != 1 || log[0].Kind != core.LinkKindEmail || log[0].UserID != u.ID || log[0].AbsorbedID != 0 {
		t.Fatalf("журнал связываний: %+v", log)
	}
	// Теперь по этой почте можно войти, и вход открывает тот же аккаунт.
	c2 := e.codeFor(t, "new@example.com", core.LoginInfo{IP: "198.51.100.1"})
	if _, in, err := e.c.EmailVerify(ctx, "new@example.com", c2, "ru", web); err != nil || in.ID != u.ID {
		t.Fatalf("вход по привязанной почте: %+v %v", in, err)
	}
}

func TestLinkEmailWrongCode(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "new@example.com")
	wrong := "111111"
	if code == wrong {
		wrong = "222222"
	}
	for range 5 {
		if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "new@example.com", wrong, web); !errors.Is(err, core.ErrEmailCode) {
			t.Fatalf("неверный код: %v", err)
		}
	}
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "new@example.com", code, web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("сгоревший код подошёл: %v", err)
	}
	if got, _ := e.userByID(t, u.ID); got.Email != "" {
		t.Fatalf("почта привязана без кода: %+v", got)
	}
}

// Код привязки привязан к аккаунту: другой абонент его не использует.
func TestLinkEmailCodeBoundToAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	a, b := e.botUser(t, 4001), e.botUser(t, 4002)
	code := e.linkCode(t, a.ID, "new@example.com")
	if _, err := e.c.LinkEmailConfirm(context.Background(), b.ID, "new@example.com", code, web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("чужой аккаунт использовал код: %v", err)
	}
	// Код входа с той же почты не годится для привязки: у него другое назначение.
	e.clock.Add(time.Minute)
	loginCode := e.codeFor(t, "new@example.com", core.LoginInfo{IP: "198.51.100.1"})
	if _, err := e.c.LinkEmailConfirm(context.Background(), a.ID, "new@example.com", loginCode, web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("код входа привязал почту: %v", err)
	}
}

// У второго аккаунта есть подписка: отказ, данные не тронуты, почта не привязана.
func TestLinkEmailBusyAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	// e.u это аккаунт ivan@example.com с подпиской.
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.u.ID, 5000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	before, _ := e.userByID(t, e.u.ID)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("ждали ErrLinkBusy, получили %v", err)
	}
	after, err := e.userByID(t, e.u.ID)
	if err != nil || after.Balance != before.Balance || after.Email != "ivan@example.com" {
		t.Fatalf("данные занятого аккаунта изменились: %+v -> %+v (%v)", before, after, err)
	}
	if mine, _ := e.userByID(t, u.ID); mine.Email != "" {
		t.Fatalf("почта привязана несмотря на отказ: %+v", mine)
	}
	if _, err := e.c.Sub(ctx, e.u.ID); err != nil {
		t.Fatalf("подписка занятого аккаунта пропала: %v", err)
	}
	if len(e.st.AccountLinks()) != 0 {
		t.Fatal("отказ попал в журнал привязок")
	}
}

// Второй аккаунт пустой: почта переходит к текущему, пустой удалён, его сессии закрыты.
func TestLinkEmailAbsorbsEmptyAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	// e.u пустой: ни денег, ни подписки. У него есть сессия и приглашённый.
	tok, _, err := e.c.OpenSession(ctx, e.u.ID, core.SessionWeb, web)
	if err != nil {
		t.Fatal(err)
	}
	code := e.linkCode(t, u.ID, "ivan@example.com")
	got, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web)
	if err != nil || got.ID != u.ID || got.Email != "ivan@example.com" || got.TgID != 4001 {
		t.Fatalf("слияние: %+v (%v)", got, err)
	}
	if _, err := e.userByID(t, e.u.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("пустой аккаунт не удалён: %v", err)
	}
	if _, _, err := e.c.SessionUser(ctx, tok); !errors.Is(err, core.ErrSessionGone) {
		t.Fatalf("сессия влитого аккаунта жива: %v", err)
	}
	if log := e.st.AccountLinks(); len(log) != 1 || log[0].AbsorbedID != e.u.ID {
		t.Fatalf("журнал: %+v", log)
	}
}

func TestLinkEmailAbsorbKeepsTrialUsed(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.st.Tx(ctx, func(tx core.Tx) error { return tx.SetTrialUsed(e.u.ID) }); err != nil {
		t.Fatal(err)
	}
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	got, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web)
	if err != nil || !got.TrialUsed {
		t.Fatalf("пробный период вернулся после слияния: %+v (%v)", got, err)
	}
}

// Каждый след в аккаунте делает его не пустым.
func TestLinkEmailNotEmptyReasons(t *testing.T) {
	ctx := context.Background()
	reasons := map[string]func(e *emailEnv, id int64, t *testing.T){
		"деньги": func(e *emailEnv, id int64, t *testing.T) {
			if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), id, 100, "тест"); err != nil {
				t.Fatal(err)
			}
		},
		"подписка": func(e *emailEnv, id int64, t *testing.T) {
			if err := e.cfg.Set("trial.email", "true"); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Trial(ctx, id); err != nil {
				t.Fatal(err)
			}
		},
		"согласие на автоплатёж": func(e *emailEnv, id int64, t *testing.T) {
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
			if err := e.st.Tx(ctx, func(tx core.Tx) error {
				_, err := tx.CreateConsent(core.Consent{UserID: id, Gateway: "tbank", MethodEnc: "x", TariffID: tr.ID, Days: 30,
					Amount: 100, Terms: "условия", Status: core.ConsentActive, CreatedAt: t0})
				return err
			}); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, mark := range reasons {
		t.Run(name, func(t *testing.T) {
			e := newEmailEnv(t)
			mailOn(t, e)
			mark(e, e.u.ID, t)
			u := e.botUser(t, 4001)
			code := e.linkCode(t, u.ID, "ivan@example.com")
			if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); !errors.Is(err, core.ErrLinkBusy) {
				t.Fatalf("ждали ErrLinkBusy, получили %v", err)
			}
			if _, err := e.userByID(t, e.u.ID); err != nil {
				t.Fatalf("аккаунт с %s удалён: %v", name, err)
			}
		})
	}
}

func TestLinkEmailBannedAccountNotAbsorbed(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.c.Ban(ctx, core.AsActor(owner), e.u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("бан смыт привязкой: %v", err)
	}
}

func TestLinkEmailRules(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	if err := e.c.LinkEmailStart(ctx, u.ID, "a@example.com", web); !errors.Is(err, core.ErrEmailOff) {
		t.Fatalf("почта выключена: %v", err)
	}
	mailOn(t, e)
	if err := e.c.LinkEmailStart(ctx, e.u.ID, "other@example.com", web); !errors.Is(err, core.ErrLinkHasMail) {
		t.Fatalf("у аккаунта уже есть почта: %v", err)
	}
	if err := e.c.LinkEmailStart(ctx, e.u.ID, "ivan@example.com", web); !errors.Is(err, core.ErrLinkSame) {
		t.Fatalf("та же почта: %v", err)
	}
	if err := e.c.LinkEmailStart(ctx, u.ID, "bad address", web); !errors.Is(err, core.ErrBadEmail) {
		t.Fatalf("неверный адрес: %v", err)
	}
	if err := e.c.Ban(ctx, core.AsActor(owner), u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.LinkEmailStart(ctx, u.ID, "a@example.com", web); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненный привязывает: %v", err)
	}
}

// Привязал Telegram: почтовый абонент открыл ссылку link_ и нажал «Да, это я».
func TestLinkTelegramToEmailAccount(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	st, err := e.c.LinkTgStart(ctx, e.u.ID)
	if err != nil || st.Nonce == "" {
		t.Fatalf("ссылка: %+v %v", st, err)
	}
	for _, task := range e.st.Tasks() {
		if string(task.Payload) != "" && contains(string(task.Payload), st.Nonce) {
			t.Fatal("nonce в очереди")
		}
	}
	p, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
	if err != nil || p.Email != "i***@example.com" {
		t.Fatalf("открытие ссылки: %+v %v", p, err)
	}
	got, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, "ivan_tg")
	if err != nil || got.ID != e.u.ID || got.TgID != 5005 || got.Username != "ivan_tg" || got.Email != "ivan@example.com" {
		t.Fatalf("привязка: %+v %v", got, err)
	}
	e.process(t)
	if tg, mails := e.sentTo("notify.link_tg"); tg != 1 || mails != 1 {
		t.Fatalf("уведомления: Telegram %d, почта %d", tg, mails)
	}
	// Ссылка одноразовая.
	if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005); !errors.Is(err, core.ErrLinkGone) && !errors.Is(err, core.ErrLinkHasTg) {
		t.Fatalf("ссылка сработала дважды: %v", err)
	}
	if byTg, err := e.userByTgID(5005); err != nil || byTg.ID != e.u.ID {
		t.Fatalf("абонент по Telegram ID: %+v %v", byTg, err)
	}
}

func (e *emailEnv) userByTgID(tg int64) (core.User, error) {
	return e.st.UserByTg(context.Background(), tg)
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Подписка почтового абонента после привязки Telegram переименовывается в панели при следующей синхронизации.
func TestLinkTelegramQueuesPanelSync(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.bought2(t)
	e.st.DropTasks()
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	p, _ := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
	if _, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, ""); err != nil {
		t.Fatal(err)
	}
	if e.st.Pending(core.KindPanelSync) != 1 {
		t.Fatal("синхронизация с панелью не поставлена")
	}
	e.process(t)
	if _, ok := e.panel.User("u5005"); !ok {
		t.Fatal("в панели нет имени u<Telegram ID>")
	}
}

func (e *emailEnv) bought2(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.u.ID, 5000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
}

// Telegram уже у пустого аккаунта: он вливается. С деньгами: отказ, и в боте об этом сразу при открытии ссылки.
func TestLinkTelegramAbsorbsEmptyBotAccount(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	bot := e.botUser(t, 5005)
	tok, _, err := e.c.OpenSession(ctx, bot.ID, core.SessionTg, web)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	p, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, "x")
	if err != nil || got.ID != e.u.ID || got.TgID != 5005 {
		t.Fatalf("слияние: %+v %v", got, err)
	}
	if _, err := e.userByID(t, bot.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("пустой аккаунт бота не удалён: %v", err)
	}
	if _, _, err := e.c.SessionUser(ctx, tok); !errors.Is(err, core.ErrSessionGone) {
		t.Fatalf("сессия влитого жива: %v", err)
	}
}

func TestLinkTelegramBusyBotAccount(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	bot := e.botUser(t, 5005)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), bot.ID, 7000, "тест"); err != nil {
		t.Fatal(err)
	}
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("открытие ссылки: ждали ErrLinkBusy, получили %v", err)
	}
	if after, err := e.userByID(t, bot.ID); err != nil || after.Balance != 7000 {
		t.Fatalf("данные аккаунта бота изменились: %+v %v", after, err)
	}
	if me, _ := e.userByID(t, e.u.ID); me.TgID != 0 {
		t.Fatalf("Telegram привязан несмотря на отказ: %+v", me)
	}
	// Деньги пришли между открытием и нажатием: отказ и на нажатии.
	e2 := newEmailEnv(t)
	bot2 := e2.botUser(t, 5006)
	st2, _ := e2.c.LinkTgStart(ctx, e2.u.ID)
	p2, err := e2.c.LinkTgOpen(ctx, st2.Nonce, 5006)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e2.c.AdminAdjust(ctx, core.AsActor(owner), bot2.ID, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e2.c.LinkTgConfirm(ctx, p2.ID, 5006, ""); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("нажатие после поступления денег: %v", err)
	}
}

func TestLinkTelegramOnlyOpenerConfirms(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	p, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 5006); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("второй абонент занял ссылку: %v", err)
	}
	if _, err := e.c.LinkTgConfirm(ctx, p.ID, 5006, ""); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("чужое нажатие: %v", err)
	}
	if err := e.c.LinkTgCancel(ctx, p.ID, 5005); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, ""); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("нажатие после «Нет»: %v", err)
	}
	if me, _ := e.userByID(t, e.u.ID); me.TgID != 0 {
		t.Fatalf("Telegram привязан: %+v", me)
	}
}

func TestLinkTelegramExpiresAndRules(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	e.clock.Add(11 * time.Minute)
	if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("устаревшая ссылка: %v", err)
	}
	if _, err := e.c.LinkTgOpen(ctx, "неизвестный", 5005); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("неизвестная ссылка: %v", err)
	}
	tg := e.botUser(t, 6001)
	if _, err := e.c.LinkTgStart(ctx, tg.ID); !errors.Is(err, core.ErrLinkHasTg) {
		t.Fatalf("у аккаунта уже есть Telegram: %v", err)
	}
	for range 9 {
		if _, err := e.c.LinkTgStart(ctx, e.u.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.c.LinkTgStart(ctx, e.u.ID); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("предел ссылок: %v", err)
	}
}

// У аккаунта есть приглашённые: он не пустой, вливать его нельзя.
func TestLinkEmailInvitedMeansNotEmpty(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateUser(core.User{TgID: 4999, ReferrerID: e.u.ID, Lang: "ru", RefCode: "kid", CreatedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("аккаунт с приглашёнными влит: %v", err)
	}
	if _, err := e.userByID(t, e.u.ID); err != nil {
		t.Fatalf("аккаунт пропал: %v", err)
	}
}

// Бонус не начисляется, если пригласивший совпадает с покупателем.
func TestNoReferralBonusToSelf(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("ref.first_percent", "50"); err != nil {
		t.Fatal(err)
	}
	var self int64
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		dummy, err := tx.CreateUser(core.User{TgID: 6000, Lang: "ru", RefCode: "d", CreatedAt: t0})
		if err != nil {
			return err
		}
		self, err = tx.CreateUser(core.User{TgID: 6001, Lang: "ru", RefCode: "self", CreatedAt: t0, ReferrerID: dummy + 1})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if u, _ := e.userByID(t, self); u.ReferrerID != self {
		t.Fatalf("подготовка: пригласивший %d, номер %d", u.ReferrerID, self)
	}
	e.pay(t, self, 20000)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 10000})
	if _, err := e.c.Buy(ctx, self, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if u, _ := e.userByID(t, self); u.Balance != 10000 {
		t.Fatalf("баланс %d: бонус начислен самому себе", u.Balance)
	}
}

// Новая ссылка привязки гасит старую: живая одна на аккаунт.
func TestNewTgLinkReplacesOld(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	old, _ := e.c.LinkTgStart(ctx, e.u.ID)
	fresh, _ := e.c.LinkTgStart(ctx, e.u.ID)
	if _, err := e.c.LinkTgOpen(ctx, old.Nonce, 5005); !errors.Is(err, core.ErrLinkGone) {
		t.Fatalf("старая ссылка жива: %v", err)
	}
	if _, err := e.c.LinkTgOpen(ctx, fresh.Nonce, 5005); err != nil {
		t.Fatalf("новая ссылка: %v", err)
	}
}

// Привязку Telegram можно отменить в первые десять минут; позже и без почты нельзя.
func TestUnlinkTelegramWindow(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	link := func() core.User {
		st, _ := e.c.LinkTgStart(ctx, e.u.ID)
		p, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
		if err != nil {
			t.Fatal(err)
		}
		u, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, "tgname")
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	u := link()
	if until := e.c.TgUnlinkUntil(ctx, u); !until.Equal(t0.Add(10 * time.Minute)) {
		t.Fatalf("срок отмены %v", until)
	}
	e.clock.Add(11 * time.Minute)
	if err := e.c.UnlinkTelegram(ctx, e.u.ID); !errors.Is(err, core.ErrUnlinkLate) {
		t.Fatalf("отмена после срока: %v", err)
	}
	if !e.c.TgUnlinkUntil(ctx, u).IsZero() {
		t.Fatal("после срока отмена предлагается")
	}
	// Свежая привязка другого аккаунта отменяется, об отмене узнают на почте и в Telegram, который был привязан.
	e2 := newEmailEnv(t)
	st, _ := e2.c.LinkTgStart(ctx, e2.u.ID)
	p, _ := e2.c.LinkTgOpen(ctx, st.Nonce, 5006)
	if _, err := e2.c.LinkTgConfirm(ctx, p.ID, 5006, "x"); err != nil {
		t.Fatal(err)
	}
	if err := e2.c.UnlinkTelegram(ctx, e2.u.ID); err != nil {
		t.Fatal(err)
	}
	e2.process(t)
	got, _ := e2.userByID(t, e2.u.ID)
	if got.TgID != 0 || got.Email == "" {
		t.Fatalf("после отмены: %+v", got)
	}
	if tg, mails := e2.sentTo("notify.unlink_tg"); tg != 1 || mails != 1 {
		t.Fatalf("об отмене: в Telegram %d, писем %d", tg, mails)
	}
	for _, n := range e2.notes.ToUsers {
		if n.Key == "notify.unlink_tg" && n.TgID != 5006 {
			t.Fatalf("сообщение об отмене ушло в чат %d", n.TgID)
		}
	}
	if _, err := e2.st.UserByTg(ctx, 5006); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("Telegram остался за аккаунтом: %v", err)
	}
	if err := e2.c.UnlinkTelegram(ctx, e2.u.ID); !errors.Is(err, core.ErrUnlinkLate) {
		t.Fatalf("повторная отмена: %v", err)
	}
}

// Согласие автоплатежа в любом состоянии делает аккаунт непустым: ErrLinkBusy, а не внутренняя ошибка.
func TestLinkEmailAutopayRecordsMeanNotEmpty(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.CreateConsent(core.Consent{UserID: e.u.ID, Gateway: "g", TariffID: tr.ID, Days: 30, Amount: 100, Terms: "t",
			Status: core.ConsentRevoked, CreatedAt: t0, RevokedAt: t0})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); !errors.Is(err, core.ErrLinkBusy) {
		t.Fatalf("ждали ErrLinkBusy, получили %v", err)
	}
}
