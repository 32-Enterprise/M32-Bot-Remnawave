package panel_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

func TestSquads(t *testing.T) {
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		_, _ = w.Write([]byte(`{"response":{"total":2,"internalSquads":[
			{"uuid":"u-1","name":"Европа","info":{"membersCount":12,"inboundsCount":2}},
			{"uuid":"u-2","name":"Азия","info":{"membersCount":0,"inboundsCount":1}}]}}`))
	}))
	defer srv.Close()
	got, err := panel.New(srv.URL, "tok", nil).Squads(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if path != "/api/internal-squads" || auth != "Bearer tok" {
		t.Errorf("запрос: %s %s", path, auth)
	}
	if len(got) != 2 || got[0].UUID != "u-1" || got[0].Name != "Европа" || got[0].Members != 12 || got[1].Name != "Азия" {
		t.Errorf("сквады: %+v", got)
	}
}

// Фейковая панель отдаёт сквады, как настоящая: число участников считается по абонентам, без сквадов пустой список.
func TestSquadsFakePanel(t *testing.T) {
	for _, g := range generations {
		t.Run(g.name, func(t *testing.T) {
			p := paneltest.New(t, g.gen)
			c := newClient(p)
			if got, err := c.Squads(context.Background()); err != nil || len(got) != 0 {
				t.Fatalf("без сквадов: %+v %v", got, err)
			}
			eu := p.AddSquad("", "Европа")
			p.AddSquad("u-asia", "Азия")
			p.Add(paneltest.User{Username: "a", Squads: []string{eu}})
			p.Add(paneltest.User{Username: "b", Squads: []string{eu, "u-asia"}})
			p.Add(paneltest.User{Username: "c"})
			got, err := c.Squads(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			want := []panel.Squad{{UUID: eu, Name: "Европа", Members: 2}, {UUID: "u-asia", Name: "Азия", Members: 1}}
			if len(eu) != 36 || !slices.Equal(got, want) {
				t.Errorf("сквады: %+v", got)
			}
		})
	}
}

func TestSquadsPanelDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(502) }))
	defer srv.Close()
	if _, err := panel.New(srv.URL, "tok", nil).Squads(context.Background()); err == nil {
		t.Error("ответ 502 принят за успех")
	}
}

// Панель без адреса сквадов отвечает 404: адаптер отдаёт ядру core.ErrNotFound, ядро считает список недоступным.
func TestSquadsNoAddress(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, err := panel.CoreAdapter{Client: panel.New(srv.URL, "tok", nil)}.Squads(context.Background())
	if !errors.Is(err, core.ErrNotFound) {
		t.Errorf("404 сквадов: %v", err)
	}
}
