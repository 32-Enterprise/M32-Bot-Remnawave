package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/apps"
	"github.com/32-Enterprise/worker/backup"
	"github.com/32-Enterprise/worker/bot"
	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/extsite"
	"github.com/32-Enterprise/worker/guard"
	"github.com/32-Enterprise/worker/jobs"
	"github.com/32-Enterprise/worker/mail"
	"github.com/32-Enterprise/worker/migrate"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/paypalych"
	"github.com/32-Enterprise/worker/pay/tribute"
	"github.com/32-Enterprise/worker/redact"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
	"github.com/32-Enterprise/worker/texts"
	"github.com/32-Enterprise/worker/tg"
	"github.com/32-Enterprise/worker/web"
)

// app это собранный процесс: база, настройки, ядро, HTTP и фоновые задачи.
type app struct {
	db      *store.DB
	cfg     *settings.Settings
	texts   *texts.Texts
	core    *core.Core
	tg      *telegram
	handler http.Handler
	jobs    *jobs.Scheduler
	log     *slog.Logger
}

// hookLimit это предел запросов с одного IP в минуту на адреса касс и панели. Касса шлёт единицы
// уведомлений в минуту, а поток подделок упрётся в предел и не нагрузит API касс перепроверками.
const hookLimit = 120

// secretValues это все известные секреты: из окружения и из секретных настроек. Их вычищает журнал.
func secretValues(env Env, cfg *settings.Settings) []string {
	vals := envSecrets(env)
	for _, d := range settings.Registry() {
		if d.Secret {
			vals = append(vals, cfg.Secret(d.Key))
		}
	}
	// ЮKassa шлёт пару «магазин:ключ» в заголовке Basic: в base64 ловится только пара целиком.
	if key := cfg.Secret("yookassa.secret_key"); key != "" {
		vals = append(vals, cfg.String("yookassa.shop_id")+":"+key)
	}
	return vals
}

// build собирает процесс из окружения. Журнал пишет в log, пропуская его через фильтр секретов.
func build(env Env, base slog.Handler) (*app, error) {
	secrets := &redact.Set{}
	secrets.Add(envSecrets(env)...)
	log := slog.New(redact.Handler(base, secrets))
	slog.SetDefault(log) // и журнал пакетов, которые пишут в общий журнал, идёт через фильтр

	db, err := store.Open(env.DBPath)
	if err != nil {
		return nil, err
	}
	cfg, err := settings.New(store.NewSettingsStore(db), env.SecretKey, time.Now)
	if err != nil {
		db.Close()
		return nil, err
	}
	secrets.Add(secretValues(env, cfg)...)
	gk, err := storedGiftKey(cfg, env.SecretKey)
	if err != nil {
		db.Close()
		return nil, err
	}
	secrets.Add(base64.StdEncoding.EncodeToString(gk))
	mk, err := storedMailKey(cfg, env.SecretKey)
	if err != nil {
		db.Close()
		return nil, err
	}
	secrets.Add(base64.StdEncoding.EncodeToString(mk))
	tx, err := texts.New(store.NewTextsStore(db), func() string { return cfg.String("lang.default") }, time.Now)
	if err != nil {
		db.Close()
		return nil, err
	}

	// Токен бота: сохранённый в настройках (смена из админки) главнее токена из окружения и действует сразу,
	// пока владелец сам не впишет в окружение другой токен (settings.BotToken).
	botToken := func() string {
		return settings.BotToken(env.BotToken, cfg.Secret("bot.token"), cfg.Secret(settings.KeyBotTokenEnv))
	}
	t := newTelegram(botToken, env.TelegramURL, env.PublicURL, func() bool { return cfg.Bool("bot.polling") }, log)
	secrets.Add(t.secret)
	gws := gateways(cfg, t, env.PublicURL)
	notes := &notifier{}
	casts := &broadcaster{}
	c := core.New(core.Deps{
		Store:    store.NewCoreStore(db),
		Config:   cfg,
		Panel:    panel.CoreAdapter{Client: panel.New(env.PanelURL, env.PanelToken, nil).WithCookie(env.PanelCookie)},
		Gateways: pay.CoreGateways(gws),
		Notifier: notes,
		Photos:   notes,
		Ext:      extsite.New(cfg, nil),
		Group:    notes,
		Mailer: &mail.Sender{Config: mail.FromSettings(cfg), Texts: tx, App: func() string { return cfg.String("app.name") },
			Now: time.Now},
		MailKey:         mk,
		PublicURL:       env.PublicURL,
		Sender:          casts,
		Texts:           tx,
		Telegram:        tokenAPI{t: t, base: env.TelegramURL, Tokens: bot.Tokens{BaseURL: env.TelegramURL, Hook: t.hook, Secret: func() string { return t.secret }}},
		BotTokenEnvMark: settings.BotTokenMark(env.BotToken),
		Channels:        bot.Channels{API: t.client},
		OwnerID:         env.OwnerID,
		GiftKey:         gk,
		Secrets:         secrets,
		Methods:         cfg,
		StarSubs:        starSubs{c: t.client},
		BotBackups:      migrate.Files{Dir: importDir(env.DBPath), Max: core.MaxBotBackup},
		Log:             log,
	})
	// Ворота админки: секрет создаётся при первом запуске, дальше только кладётся в фильтр журнала.
	if err := c.EnsureAdminGate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	t.source = func(id int64) string {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return c.PaymentSource(ctx, id)
	}
	for _, g := range gws {
		if pp, ok := g.(*paypalych.Gateway); ok {
			pp.Bill = func(ctx context.Context, id int64) string { return c.PaymentExternalID(ctx, id) }
		}
		if tr, ok := g.(*tribute.Gateway); ok {
			tr.Pending = func(ctx context.Context, tgID, amount int64, key string) (core.Payment, error) {
				return c.FindPending(ctx, "tribute", tgID, amount, key)
			}
		}
	}
	t.bot = bot.New(bot.Options{Core: c, Texts: tx, API: t.client, Config: cfg, Log: log, Name: "", URL: env.PublicURL,
		Owner: env.OwnerID, DLKey: env.SecretKey})
	notes.b = t.bot
	casts.b = t.bot

	if cfg.Secret("panel.webhook_secret") == "" {
		log.Warn("секрет вебхука панели не задан: вебхуки панели отклоняются, пока он не задан в настройках")
	}
	hooks := &guard.Limiter{Max: hookLimit, Window: time.Minute}
	mux := http.NewServeMux()
	mux.Handle("POST /pay/{name}", hooks.Wrap(pay.Handler(c, gws, log)))
	mux.Handle("POST /panel/webhook", hooks.Wrap(panel.WebhookHandler(c, func() string { return cfg.Secret("panel.webhook_secret") }, log)))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.Handle("POST /tg/webhook", tg.NewWebhook(t.secret, t.updates, t.bot.Urgent))
	mux.Handle("/api/app/", appAPI(c, cfg, tx, t, env, botToken, log))
	extDeps := api.ExtGrantDeps{Core: c, Log: log}
	mux.Handle("POST /api/ext/grant", hooks.Wrap(api.ExtGrant(extDeps)))
	mux.Handle("POST /api/ext/balance", hooks.Wrap(api.ExtBalance(extDeps)))
	mux.Handle("POST /api/ext/pay", hooks.Wrap(api.ExtPay(extDeps)))
	mux.Handle("POST /api/ext/void", hooks.Wrap(api.ExtPayVoid(extDeps)))
	static := web.Handler(func() web.Theme { return pageTheme(c.Palette(), cfg) })
	unsub := api.Unsub(api.UnsubDeps{Core: c, Text: func(key, lang string) string { return tx.Render(key, lang, nil) }})
	manifest := api.Manifest(api.ManifestDeps{Name: func() string { return cfg.String("app.name") }, Icon: c.AppIcon, Palette: c.Palette})
	mux.Handle("GET /app/manifest.webmanifest", manifest)
	mux.Handle("GET /app/icon.png", manifest)
	mux.Handle("GET /favicon.ico", manifest)
	mountAdmin(mux, c, tx, t, cfg, static, log)
	mux.Handle("GET /app/unsub", hooks.Wrap(unsub))
	mux.Handle("POST /app/unsub", hooks.Wrap(unsub))
	mux.Handle("/app/", static)
	mux.Handle("GET /dl/{app}/{token}", hooks.Wrap(apps.Handler(c, env.SecretKey, time.Now,
		func(key string) string { return tx.Render(key, cfg.String("lang.default"), nil) })))

	bk := &backup.Service{
		DB: db, Secret: env.SecretKey, Dir: backupDir(env.DBPath),
		Keep: func() int { return int(cfg.Int("backup.keep")) }, Now: time.Now,
	}
	return &app{
		db: db, cfg: cfg, texts: tx, core: c, tg: t, handler: guard.RealIPWarn(func() string { return cfg.String("http.trusted_proxies") }, func(remote string) {
			log.Warn("запрос с адресом клиента от прокси, которого нет в http.trusted_proxies: заголовок не учитывается, "+
				"добавьте адрес прокси в настройку (docs/install.md)", "proxy", remote)
		}, guard.Secure(mux)), log: log,
		jobs: &jobs.Scheduler{Jobs: append(jobs.CoreJobs(c, cfg), jobs.BackupJob(bk)), Log: log},
	}, nil
}

// serve запускает HTTP на ln, перечитывание настроек и фоновые задачи. После отмены ctx
// HTTP дорабатывает текущие запросы, фоновые задачи доделывают начатое, база закрывается.
func (a *app) serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           http.MaxBytesHandler(a.handler, 1<<20),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		// Свои ошибки и паники обработчиков сервер пишет через тот же фильтр секретов.
		ErrorLog: slog.NewLogLogger(a.log.Handler(), slog.LevelError),
	}
	var wg sync.WaitGroup
	tick := time.NewTicker(settings.RefreshEvery)
	defer tick.Stop()
	wg.Go(func() { a.cfg.Run(ctx, tick.C) })
	textTick := time.NewTicker(texts.RefreshEvery)
	defer textTick.Stop()
	wg.Go(func() { a.texts.Run(ctx, textTick.C) })
	wg.Go(func() { a.jobs.Run(ctx) })
	wg.Go(func() { a.tg.start(ctx, wg.Go) })

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	a.log.Info("worker запущен", "addr", ln.Addr().String())

	var err error
	select {
	case <-ctx.Done():
	case err = <-errc:
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if serr := srv.Shutdown(shutdown); serr != nil && err == nil {
		err = serr
	}
	wg.Wait()
	if cerr := a.db.Close(); cerr != nil && err == nil {
		err = cerr
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	a.log.Info("worker остановлен")
	return err
}

// appAPI собирает HTTP API кабинета: ядро, тексты на языке абонента и счета Stars через Telegram.
func appAPI(c *core.Core, cfg *settings.Settings, tx *texts.Texts, t *telegram, env Env, botToken func() string, log *slog.Logger) http.Handler {
	srv := api.New(api.Deps{Log: log, Text: func(key, lang string) string { return tx.Render(key, lang, nil) }})
	api.RegisterApp(srv, api.AppDeps{
		Core: c, Config: cfg, BotToken: botToken, BotName: t.botName,
		PublicURL: env.PublicURL, DLKey: env.SecretKey, Texts: tx.ByPrefix,
		StarsInvoice: func(ctx context.Context, title, desc, payload string, stars int64) (string, error) {
			return t.client.CreateInvoiceLink(ctx, tg.InvoiceParams{Title: title, Description: desc, Payload: payload, Currency: "XTR",
				Prices: []tg.LabeledPrice{{Label: title, Amount: stars}}})
		},
	})
	return srv
}

// mailKey выводит из ключа шифрования отдельный секрет для кодов из писем и ссылок отписки.
func mailKey(secret []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("worker/mail/v1"))
	return m.Sum(nil)
}

// giftKey выводит из ключа шифрования отдельный секрет для кодов подарков: ключ шифрования сам в коды не идёт.
func giftKey(secret []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("worker/gifts/v1"))
	return m.Sum(nil)
}

// storedGiftKey берёт ключ подарков из базы. Первый запуск выводит его из SECRET_KEY, как раньше, поэтому
// выданные ссылки работают, а дальше смена мастер-ключа его не меняет: rotate только перешифровывает его.
func storedGiftKey(cfg *settings.Settings, secret []byte) ([]byte, error) {
	return storedKey(cfg, settings.KeyGifts, giftKey(secret))
}

// storedMailKey берёт из базы ключ кодов из писем и ссылок отписки, так же как storedGiftKey.
func storedMailKey(cfg *settings.Settings, secret []byte) ([]byte, error) {
	return storedKey(cfg, settings.KeyMail, mailKey(secret))
}

// storedKey отдаёт служебный ключ из базы, а при первом запуске записывает туда first.
func storedKey(cfg *settings.Settings, key string, first []byte) ([]byte, error) {
	v, err := cfg.Internal(key, func() string { return base64.StdEncoding.EncodeToString(first) })
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(v)
}

// warnPublicListen предупреждает, если служба слушает не локальный адрес: она рассчитана на прокси с https перед ней.
func warnPublicListen(addr string, log *slog.Logger) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return
	}
	if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
		return
	}
	log.Warn("адрес http.addr не локальный: служба доступна по сети без https, "+
		"оставьте 127.0.0.1:8080 и поставьте перед ней прокси (docs/install.md)", "addr", addr)
}
