// Package bot это текстовый Telegram-бот абонента и уведомления админам. Логики продажи здесь нет:
// экран берёт данные у ядра и зовёт его сценарии, а ядро проверяет права, деньги и владельца объекта.
package bot

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
	"github.com/32-Enterprise/worker/tg"
)

// Options это всё, что нужно боту.
type Options struct {
	Core    *core.Core
	Texts   *texts.Texts
	API     API
	Config  core.Config
	Log     *slog.Logger
	Now     func() time.Time
	Workers int    // по умолчанию 8
	Name    string // имя бота без @, для ссылок t.me
	URL     string // публичный адрес Worker, для переходов /dl и Mini App
	Owner   int64  // Telegram ID владельца
	DLKey   []byte // ключ подписи переходов /dl
}

// Bot разбирает обновления Telegram.
type Bot struct {
	core    *core.Core
	tx      *texts.Texts
	api     API
	cfg     core.Config
	log     *slog.Logger
	now     func() time.Time
	workers int
	name    string
	url     string
	owner   int64
	dlKey   []byte

	flood  *flood
	waits  *waits
	acts   map[string]action
	inputs map[waitKind]inputFn
	dedup  *tg.Dedup

	mu         sync.Mutex
	noticed    map[int64]time.Time     // кому и когда показан текст о бане
	pressed    map[string]time.Time    // нажатые кнопки оплаты, чтобы второй клик не платил
	afterLegal map[int64]startLink     // промокод или подарок из ссылки, открытой до согласия
	drafts     map[int64]withdrawDraft // заявки на вывод, которые абонент ещё не отправил
	joined     map[int64]time.Time     // группы, куда добавили бота, и когда: не привязали за 10 минут, выходим
	support    *supportState
	looks      looks // разобранная bot.buttons
	// menuGen растёт, когда кнопку меню и список команд надо поставить заново, хоть они и не изменились: сменили
	// токен бота, у нового бота их нет.
	menuGen atomic.Int64
	// cmds это последние поставленные списки команд: их сверяют KeepMenuButton и Setup из разных горутин.
	cmdMu sync.Mutex
	cmds  commandsState
}

// action это обработчик нажатия кнопки абонента.
type action func(ctx context.Context, r *req, d Data) error

// req это одно действие абонента: кто, где и в каком сообщении.
type req struct {
	user   core.User
	from   tg.User
	chatID int64
	msgID  int    // сообщение с нажатой кнопкой; 0 для команд и текста
	cbID   string // id нажатия, на него надо ответить
	press  string // данные нажатой кнопки: по ним «Повторить» после ошибки
	cancel string // бот ждёт ввод дальше: под ошибкой «Отмена» с этими данными вместо «Меню»
	lang   string
	staff  bool // нажатие админа под событием или подтверждением в группе
	maint  bool // идут техработы, а это не админ: пускаем только поддержку и помощь
	// draft это несохранённые настройки оформления для превью, capture ловит экран превью вместо отправки.
	draft   map[string]string
	capture *Screen
}

// New собирает бота.
func New(o Options) *Bot {
	if o.Workers <= 0 {
		o.Workers = 8
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Log == nil {
		o.Log = slog.Default()
	}
	b := &Bot{core: o.Core, tx: o.Texts, api: &iconGuard{API: o.API, raw: func() string { return o.Config.String("bot.button_emoji") + "|" + o.Config.String("bot.buttons") }}, cfg: o.Config, log: o.Log, now: o.Now,
		workers: o.Workers, name: o.Name, url: o.URL, owner: o.Owner, dlKey: o.DLKey,
		flood: newFlood(5, 5), waits: newWaits(), acts: map[string]action{}, inputs: map[waitKind]inputFn{},
		dedup: tg.NewDedup(tg.DedupSize), noticed: map[int64]time.Time{}, pressed: map[string]time.Time{}, drafts: map[int64]withdrawDraft{}, joined: map[int64]time.Time{}, support: newSupportState()}
	b.register()
	return b
}

// Run разбирает обновления, пока не закончится ctx. Обновления одного человека идут строго по очереди:
// воркер выбирается по его Telegram ID. Так двойной клик не обработают два воркера одновременно.
func (b *Bot) Run(ctx context.Context, in <-chan tg.Update) {
	queues := make([]chan tg.Update, b.workers)
	var wg sync.WaitGroup
	for i := range queues {
		queues[i] = make(chan tg.Update, 64)
		wg.Add(1)
		go func(q <-chan tg.Update) {
			defer wg.Done()
			for u := range q {
				b.safeHandle(ctx, u)
			}
		}(queues[i])
	}
	defer func() {
		for _, q := range queues {
			close(q)
		}
		wg.Wait()
	}()
	sweep := time.NewTicker(time.Minute)
	defer sweep.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-sweep.C:
			b.sweepGroups(ctx)
		case u := <-in:
			if b.dedup.Seen(u.UpdateID) {
				continue
			}
			id := senderID(u)
			if id < 0 {
				id = -id
			}
			select {
			case queues[id%int64(b.workers)] <- u:
			case <-ctx.Done():
				return
			}
		}
	}
}

// senderID это тот, чьи обновления идут по очереди. Для группы без автора это сам чат.
func senderID(u tg.Update) int64 {
	switch {
	case u.CallbackQuery != nil:
		return u.CallbackQuery.From.ID
	case u.PreCheckoutQuery != nil:
		return u.PreCheckoutQuery.From.ID
	case u.Message != nil && u.Message.From != nil:
		return u.Message.From.ID
	case u.Message != nil:
		return u.Message.Chat.ID
	case u.MyChatMember != nil:
		return u.MyChatMember.Chat.ID
	}
	return 0
}

// safeHandle не даёт одной ошибке в обработчике уронить воркер.
func (b *Bot) safeHandle(ctx context.Context, u tg.Update) {
	defer func() {
		if p := recover(); p != nil {
			b.log.Error("паника в обработчике обновления", "update", u.UpdateID, "panic", p)
		}
	}()
	hctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := b.handle(hctx, u); err != nil && !errors.Is(err, context.Canceled) {
		b.log.Warn("обновление не обработано", "update", u.UpdateID, "err", err)
	}
}

// SetName задаёт имя бота, когда Telegram его сообщил: оно нужно для ссылок t.me.
func (b *Bot) SetName(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.name = name
}

func (b *Bot) botName() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.name
}
