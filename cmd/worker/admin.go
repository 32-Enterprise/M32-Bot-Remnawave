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
	// Список адресов админки (admin.allow_ips) закрывает и страницу, и API до входа и сессии: чужой адрес получает 404.
	allow := func() string { return cfg.String("admin.allow_ips") }
	mux.Handle("/api/admin/", guard.OnlyFrom(allow, srv))
	mux.Handle("/admin/", guard.OnlyFrom(allow, static))
	mux.Handle("/assets/", adminAssets(allow, static))
}

// adminAssets отдаёт файлы сборки. Файлы админки (admin-*) закрыты списком адресов, как и сама админка, файлы кабинета
// и общий код открыты: кабинету они нужны. Общий код не выдаёт ни адреса админки, ни её данных.
func adminAssets(list func() string, next http.Handler) http.Handler {
	closed := guard.OnlyFrom(list, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(path.Base(r.URL.Path), "admin-") {
			closed.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
