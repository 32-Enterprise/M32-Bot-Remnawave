package api

import (
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"

	"github.com/32-Enterprise/worker/core"
)

// UnsubDeps это то, что нужно странице отписки.
type UnsubDeps struct {
	Core *core.Core
	// Text отдаёт текст по ключу на языке lang. Пустой lang значит язык по умолчанию.
	Text func(key, lang string) string
}

// Unsub это страница отписки от писем, адрес из заголовка List-Unsubscribe (RFC 8058).
//
//	GET  /app/unsub?t=<ссылка>  показывает кнопку и ничего не меняет: письмо открывают и почтовые сканеры.
//	POST /app/unsub?t=<ссылка>  отписывает. Так делает и почтовый клиент по кнопке «Отписаться» (тело List-Unsubscribe=One-Click).
func Unsub(d UnsubDeps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /app/unsub", func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("t")
		lang, err := d.Core.UnsubscribeLang(r.Context(), token)
		if err != nil {
			page(w, d, "", http.StatusBadRequest, "app.unsub_bad", "")
			return
		}
		form := `<form method="post" action="/app/unsub?t=` + html.EscapeString(url.QueryEscape(token)) + `"><button type="submit">` +
			html.EscapeString(d.Text("app.unsub_button", lang)) + `</button></form>`
		page(w, d, lang, http.StatusOK, "app.unsub_text", form)
	})
	mux.HandleFunc("POST /app/unsub", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 1024)) // тело почтового клиента маленькое и нам не нужно
		lang, err := d.Core.Unsubscribe(r.Context(), r.URL.Query().Get("t"))
		switch {
		case errors.Is(err, core.ErrInvalid):
			page(w, d, "", http.StatusBadRequest, "app.unsub_bad", "")
		case err != nil:
			http.Error(w, "internal error", http.StatusInternalServerError)
		default:
			page(w, d, lang, http.StatusOK, "app.unsub_done", "")
		}
	})
	return mux
}

// page пишет простую страницу: заголовок, текст и, если нужно, форму. Страница не кэшируется, не встраивается во фрейм
// и не грузит ничего со стороны.
func page(w http.ResponseWriter, d UnsubDeps, lang string, status int, textKey, extra string) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.WriteHeader(status)
	title := html.EscapeString(d.Text("app.unsub_title", lang))
	_, _ = io.WriteString(w, `<!doctype html><html lang="`+html.EscapeString(langOrRu(lang))+`"><head><meta charset="utf-8">`+
		`<meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>`+title+`</title>`+
		`<style>body{font:16px/1.5 system-ui,sans-serif;max-width:28rem;margin:12vh auto;padding:0 1rem}button{font:inherit;padding:.6rem 1.2rem}</style></head><body><h1>`+
		title+`</h1><p>`+html.EscapeString(d.Text(textKey, lang))+`</p>`+extra+`</body></html>`)
}

func langOrRu(lang string) string {
	if lang == "" {
		return "ru"
	}
	return lang
}
