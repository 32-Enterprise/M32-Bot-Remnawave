package main

import (
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
	"github.com/32-Enterprise/worker/texts"
)

// mountAdmin подключает API админки на /api/admin/. Тексты ошибок берутся из редактора текстов, поэтому
// правка текста ошибки действует и здесь. Свой сервер у админки, отдельный от кабинета: у них разные сессии.
func mountAdmin(mux *http.ServeMux, c *core.Core, tx *texts.Texts, t *telegram, cfg interface{ String(string) string }, static http.Handler, log *slog.Logger) {
	srv := api.New(api.Deps{
		Text: func(key, lang string) string { return tx.Render(key, lang, nil) },
		Log:  log,
		Now:  time.Now,
		// Админка ходит с одного адреса и опрашивает прогресс рассылки: предел по IP выше, чем у кабинета.
		Rate: 40,
	})
	api.RegisterAdmin(srv, api.AdminDeps{Core: c, Bot: t.botName, Design: designer{b: t.bot}})
	// Список адресов админки (admin.allow_ips) и ворота закрывают и страницу, и API до входа и сессии: чужой адрес
	// и запрос без куки ворот получают 404, как несуществующий адрес. Ссылку ворот /admin/g/<секрет> ловит обёртка
	// ворот под /admin/. Адрес /admin без косой черты тоже за воротами: иначе его редирект выдал бы админку.
	// /api/admin без косой черты всегда 404: иначе ServeMux ответил бы редиректом на /api/admin/ и выдал адрес.
	allow := func() string { return cfg.String("admin.allow_ips") }
	gate := api.AdminGate(c, &guard.Limiter{Max: gateTries, Window: gateWindow})
	mux.Handle("/api/admin/", guard.OnlyFrom(allow, gate(srv)))
	mux.Handle("/admin/", guard.OnlyFrom(allow, gate(static)))
	mux.Handle("/admin", guard.OnlyFrom(allow, gate(http.RedirectHandler("/admin/", http.StatusMovedPermanently))))
	mux.Handle("/api/admin", http.NotFoundHandler())
	mux.Handle("/assets/", adminAssets(allow, gate, static))
}

// gateTries неверных ссылок ворот за gateWindow с одного адреса, дальше 404 и на верную. Секрет не подобрать
// и без предела, предел только не даёт сканеру гонять проверки.
const (
	gateTries  = 10
	gateWindow = 10 * time.Minute
)

// adminAssets отдаёт файлы сборки. Файлы админки (admin-*) закрыты списком адресов и воротами, как и сама админка,
// файлы кабинета и общий код открыты: кабинету они нужны. Общий код не выдаёт ни адреса админки, ни её данных.
func adminAssets(list func() string, gate func(http.Handler) http.Handler, next http.Handler) http.Handler {
	closed := guard.OnlyFrom(list, gate(next))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(path.Base(r.URL.Path), "admin-") {
			closed.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
