package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/32-Enterprise/worker/bot"
	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// telegram это всё, что связывает процесс с Telegram: клиент, бот, канал обновлений и секрет вебхука.
type telegram struct {
	client  *tg.Client
	bot     *bot.Bot
	updates chan tg.Update
	secret  string
	name    atomic.Value // имя бота без @, узнаём у Telegram при старте
	// title получает имя бота (first_name): им сервис называется у абонента, пока app.name пусто. Может быть nil.
	title   func(string)
	polling func() bool
	hook    string
	// publicURL и source нужны, чтобы вернуть из кассы в кабинет, если платёж создан в браузере.
	publicURL string
	source    func(paymentID int64) string
	log       *slog.Logger
	// retryWait это первая пауза между повторами шагов связи с Telegram.
	retryWait time.Duration

	// known это токен, которым процесс ходил последним: при смене токена у него снимается вебхук.
	known string
	// Опрос идёт в своём контексте: при смене токена цикл перезапускается и offset начинается заново.
	pollMu     sync.Mutex
	pollCtx    context.Context
	pollRun    func(func())
	pollCancel context.CancelFunc
}

func newTelegram(token func() string, apiURL, publicURL string, polling func() bool, log *slog.Logger) *telegram {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	t := &telegram{client: &tg.Client{TokenFunc: token, BaseURL: apiURL}, updates: make(chan tg.Update, 256), secret: hex.EncodeToString(b),
		polling: polling, hook: publicURL + "/tg/webhook", publicURL: publicURL, log: log, retryWait: 5 * time.Second}
	t.name.Store("")
	t.known = token()
	return t
}

// botName отдаёт имя бота. Пока Telegram не ответил, имя пустое.
func (t *telegram) botName() string { return t.name.Load().(string) }

// paidURL это адрес возврата из кассы в бота: диплинк paid_<номер платежа>.
func (t *telegram) paidURL(paymentID int64) string {
	// Платёж из кабинета в браузере возвращается на страницу кабинета, остальные в бота.
	if t.source != nil && t.publicURL != "" && t.source(paymentID) == core.PaySourceWeb {
		return t.publicURL + "/app/#/pay/" + strconv.FormatInt(paymentID, 10)
	}
	if t.botName() == "" {
		return ""
	}
	return "https://t.me/" + t.botName() + "?start=paid_" + strconv.FormatInt(paymentID, 10)
}

// start запускает разбор обновлений сразу, а связь с Telegram (имя бота, вебхук или опрос, команды)
// настраивает в фоне с повторами: Telegram недоступен при старте, кассы и панель его не ждут.
func (t *telegram) start(ctx context.Context, run func(func())) {
	run(func() { t.bot.Run(ctx, t.updates) })
	run(func() { t.bot.KeepMenuButton(ctx, bot.MenuButtonEvery) })
	run(func() {
		t.retry(ctx, "getMe", func() error {
			me, err := t.client.GetMe(ctx)
			if err == nil {
				t.learn(me)
			}
			return err
		})
		if t.polling() {
			t.retry(ctx, "deleteWebhook", func() error { return t.client.DeleteWebhook(ctx) })
			t.pollCtx, t.pollRun = ctx, run
			t.startPoll()
		} else {
			t.retry(ctx, "setWebhook", func() error { return t.client.SetWebhook(ctx, t.hook, t.secret, bot.Allowed) })
		}
		t.retry(ctx, "setMyCommands", func() error { return t.bot.Setup(ctx) })
	})
}

// learn запоминает ответ getMe: имя бота для ссылок и имя для показа вместо пустого названия сервиса.
func (t *telegram) learn(me tg.User) {
	t.name.Store(me.Username)
	if t.bot != nil {
		t.bot.SetName(me.Username)
	}
	if t.title != nil {
		t.title(me.FirstName)
	}
}

// startPoll запускает цикл опроса, остановив прежний.
func (t *telegram) startPoll() {
	t.pollMu.Lock()
	defer t.pollMu.Unlock()
	if t.pollCancel != nil {
		t.pollCancel()
	}
	ctx, cancel := context.WithCancel(t.pollCtx)
	t.pollCancel = cancel
	var urgent tg.Urgent
	if t.bot != nil {
		urgent = t.bot.Urgent // оплата Stars зачисляется до того, как следующий getUpdates подтвердит обновление
	}
	t.pollRun(func() { _ = tg.Poll(ctx, t.client, t.updates, urgent) })
}

// TokenChanged доводит смену токена: у старого бота снимается вебхук, опрос идёт на новом токене с нуля, имя
// бота перечитывается, чтобы ссылки оплаты, кабинет и вход через бота брали текущее. Новому боту ставятся список
// команд и кнопка меню: Telegram хранит их у бота, у нового их нет.
func (t *telegram) TokenChanged(ctx context.Context, token string) {
	t.pollMu.Lock()
	old := t.known
	t.known = token
	t.pollMu.Unlock()
	if t.polling() {
		if t.pollRun != nil {
			t.startPoll()
		}
	} else if old != "" && old != token {
		prev := &tg.Client{Token: old, BaseURL: t.client.BaseURL}
		if err := prev.DeleteWebhook(ctx); err != nil {
			t.log.Warn("вебхук у прежнего бота не снят", "err", err)
		}
	}
	if me, err := t.client.GetMe(ctx); err == nil {
		t.learn(me)
	} else {
		t.log.Warn("имя бота после смены токена не узнано", "err", err)
	}
	if t.bot == nil {
		return
	}
	t.bot.ResetMenuButton()
	if err := t.bot.Setup(ctx); err != nil {
		t.log.Warn("команды новому боту не поставлены, поставятся при перезапуске", "err", err)
	}
}

// tokenAPI это core.TelegramAPI процесса: проверка токена и вебхук как у bot.Tokens, но в режиме опроса вебхук не
// ставится, а смена токена доводится telegram.TokenChanged. Отпечаток BOT_TOKEN окружения пишет ядро вместе
// с токеном (core.Deps.BotTokenEnvMark).
type tokenAPI struct {
	t    *telegram
	base string
	bot.Tokens
}

func (a tokenAPI) SetWebhook(ctx context.Context, token string) error {
	if a.t.polling() {
		return nil
	}
	return a.Tokens.SetWebhook(ctx, token)
}

func (a tokenAPI) TokenChanged(ctx context.Context, token string) { a.t.TokenChanged(ctx, token) }

// retry повторяет шаг с паузой от retryWait до минуты, пока он не пройдёт или процесс не остановят.
func (t *telegram) retry(ctx context.Context, step string, fn func() error) {
	wait := t.retryWait
	for {
		err := fn()
		if err == nil || ctx.Err() != nil {
			return
		}
		t.log.Warn("Telegram: шаг не прошёл, повтор", "step", step, "wait", wait.String(), "err", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, time.Minute)
	}
}

// notifier отдаёт уведомления ядра боту, который собирается после ядра.
type notifier struct{ b *bot.Bot }

func (n *notifier) User(ctx context.Context, x core.NotifyTask) error     { return n.b.User(ctx, x) }
func (n *notifier) Admin(ctx context.Context, x core.AdminTask) error     { return n.b.Admin(ctx, x) }
func (n *notifier) Confirm(ctx context.Context, x core.ConfirmTask) error { return n.b.Confirm(ctx, x) }
func (n *notifier) Owner(ctx context.Context, x core.AdminTask) error     { return n.b.Owner(ctx, x) }

// UploadPhoto загружает фото экрана через бота: notifier уже связывает ядро с ботом, собранным после ядра.
func (n *notifier) UploadPhoto(ctx context.Context, data []byte, mime string) (string, error) {
	return n.b.UploadPhoto(ctx, data, mime)
}

// GroupInfo, ProbeTopic и CreateTopic отдают боту вопросы ядра о группе уведомлений (core.GroupTelegram).
func (n *notifier) GroupInfo(ctx context.Context, chatID int64) (core.GroupInfo, error) {
	return n.b.GroupInfo(ctx, chatID)
}

func (n *notifier) ProbeTopic(ctx context.Context, chatID, thread int64, topic string) error {
	return n.b.ProbeTopic(ctx, chatID, thread, topic)
}

func (n *notifier) CreateTopic(ctx context.Context, chatID int64, topic string) (int64, error) {
	return n.b.CreateTopic(ctx, chatID, topic)
}

// starSubs отменяет автоплатёж звёздами в Telegram.
type starSubs struct{ c *tg.Client }

func (s starSubs) CancelStarSub(ctx context.Context, userTg int64, chargeID string) error {
	return s.c.EditUserStarSubscription(ctx, userTg, chargeID, true)
}

// broadcaster отдаёт рассылки боту, который собирается после ядра.
type broadcaster struct{ b *bot.Bot }

func (r *broadcaster) Send(ctx context.Context, tgID int64, text, buttonText, buttonURL string) error {
	return r.b.Send(ctx, tgID, text, buttonText, buttonURL)
}
