package panel_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

func TestAdapterNotFound(t *testing.T) {
	p := paneltest.New(t, paneltest.V2)
	a := panel.CoreAdapter{Client: newClient(p)}
	if _, err := a.Get(context.Background(), core.PanelUser{Ref: "00000000-0000-0000-0000-000000000000", Username: "u1"}); err != core.ErrNotFound {
		t.Fatalf("ждали core.ErrNotFound, получили %v", err)
	}
}

// Под номером абонента в панели другой пользователь: ядро получает ErrPanelOther, это тоже «не найдено».
func TestAdapterOtherUser(t *testing.T) {
	for _, g := range generations {
		t.Run(g.name, func(t *testing.T) {
			p := paneltest.New(t, g.gen)
			a := panel.CoreAdapter{Client: newClient(p)}
			ref := p.Add(paneltest.User{Username: "u2002", TelegramID: 2002, Status: "ACTIVE", ExpireAt: time.Now().Add(time.Hour)})
			_, err := a.Get(context.Background(), core.PanelUser{Ref: ref, Username: "u1001", TgID: 1001})
			if !errors.Is(err, core.ErrPanelOther) || !errors.Is(err, core.ErrNotFound) {
				t.Fatalf("ждали core.ErrPanelOther, получили %v", err)
			}
		})
	}
}
