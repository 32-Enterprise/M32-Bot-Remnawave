package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Репо переименовали: /latest старого имени ведёт на /latest нового, а уже оттуда на тег.
func TestLatestTagAfterRepoRename(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old/releases/latest":
			http.Redirect(w, r, "/new/releases/latest", http.StatusMovedPermanently)
		case "/new/releases/latest":
			http.Redirect(w, r, "/new/releases/tag/v1.2.3", http.StatusFound)
		default:
			t.Errorf("лишний запрос %s: страницу тега качать незачем", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	u := &updater{BaseURL: srv.URL + "/old/releases", Client: srv.Client()}
	tag, err := u.latestTag(t.Context())
	if err != nil || tag != "v1.2.3" {
		t.Fatalf("тег %q, ошибка %v", tag, err)
	}
}

// Перенаправления по кругу или без тега в конце: понятная ошибка, а не зависание.
func TestLatestTagRedirectLoop(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a/latest":
			http.Redirect(w, r, "/b/latest", http.StatusFound)
		case "/b/latest":
			http.Redirect(w, r, "/a/latest", http.StatusFound)
		case "/c/latest":
			http.Redirect(w, r, "/c/releases", http.StatusFound)
		default:
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()
	for _, base := range []string{"/a", "/c"} {
		u := &updater{BaseURL: srv.URL + base, Client: srv.Client()}
		if tag, err := u.latestTag(t.Context()); err == nil {
			t.Errorf("%s: ждали ошибку, получили %q", base, tag)
		}
	}
}
