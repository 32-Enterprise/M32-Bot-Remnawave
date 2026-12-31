package panel_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

// Ответ без тела (перенаправление со старого адреса панели, пустой 200 от прокси) значит, что до панели не
// достучались: синхронизация и чтение отвечают ошибкой, а не пустым абонентом, и ничего не меняют. Перенаправление
// называет, куда ведёт, и просит проверить PANEL_URL.
func TestEmptyAnswerIsError(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		location string
		want     string
	}{
		{"перенаправление", http.StatusFound, "https://new.example/", "https://new.example/"},
		{"пустой ответ", http.StatusOK, "", "без тела"},
	}
	for _, g := range generations {
		for _, tc := range cases {
			t.Run(g.name+" "+tc.name, func(t *testing.T) {
				p := paneltest.New(t, g.gen)
				c := newClient(p)
				ctx := context.Background()
				st := sampleState()
				res, err := c.Sync(ctx, st)
				if err != nil {
					t.Fatal(err)
				}
				st.PanelID = res.PanelID
				before := p.Users()[0]
				p.Empty(tc.status, tc.location)
				st.DeviceLimit = 7
				if _, err := c.Sync(ctx, st); err == nil || !strings.Contains(err.Error(), tc.want) || panel.IsNotFound(err) {
					t.Fatalf("синхронизация: %v", err)
				}
				if _, err := c.Get(ctx, st); err == nil || panel.IsNotFound(err) {
					t.Fatalf("чтение: %v", err)
				}
				if tc.location != "" {
					if _, err := c.Get(ctx, st); err == nil || !strings.Contains(err.Error(), "PANEL_URL") {
						t.Fatalf("перенаправление без подсказки про адрес панели: %v", err)
					}
				}
				p.Empty(0, "")
				if users := p.Users(); len(users) != 1 || users[0].DeviceLimit != before.DeviceLimit {
					t.Fatalf("панель изменилась: %+v", users)
				}
			})
		}
	}
}

// Версию по ответу без тела клиент не выбирает молча: отвечает ошибкой.
func TestVersionEmptyAnswerIsError(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusOK} {
		p := paneltest.New(t, paneltest.V3)
		p.Empty(status, "https://new.example/")
		if v, err := newClient(p).Version(context.Background()); err == nil {
			t.Fatalf("ответ %d: версия %v без ошибки", status, v)
		}
	}
}
