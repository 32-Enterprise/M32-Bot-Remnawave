package panel_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

// Клиент и адаптер ядра отдают первое подключение абонента: до него нулевое время, после него время из панели.
func TestGetFirstConnected(t *testing.T) {
	for _, g := range generations {
		t.Run(g.name, func(t *testing.T) {
			p := paneltest.New(t, g.gen)
			a := panel.CoreAdapter{Client: newClient(p)}
			state := sampleState()
			res, err := a.Client.Sync(context.Background(), state)
			if err != nil {
				t.Fatal(err)
			}
			who := core.PanelUser{Ref: res.PanelID, Username: state.Username}
			got, err := a.Get(context.Background(), who)
			if err != nil || !got.FirstConnectedAt.IsZero() {
				t.Fatalf("до подключения: %v %v", got.FirstConnectedAt, err)
			}
			at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
			p.Edit(state.Username, func(u *paneltest.User) { u.FirstConnectedAt = at })
			got, err = a.Get(context.Background(), who)
			if err != nil || !got.FirstConnectedAt.Equal(at) {
				t.Fatalf("после подключения: %v %v", got.FirstConnectedAt, err)
			}
		})
	}
}
