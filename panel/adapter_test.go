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

// EachUser отдаёт ядру идентификатор своего поколения панели и короткий UUID: по ним переезд из бота находит
// пользователя панели и в 2.x, и в 3.x.
func TestAdapterEachUserKeys(t *testing.T) {
	cases := []struct{ version, file, ref string }{
		{"2.8.4", "v2_page1.json", "3f6b1c2e-1a2b-4c3d-8e4f-0123456789ab"},
		{"3.4.5", "v3_page1.json", "101"},
	}
	for _, tc := range cases {
		t.Run(tc.version, func(t *testing.T) {
			srv, _ := listPanel(t, tc.version, map[int]string{0: tc.file})
			a := panel.CoreAdapter{Client: panel.New(srv.URL, listToken, nil)}
			var got []core.PanelEntry
			err := a.EachUser(context.Background(), func(p core.PanelPage) error {
				got = append(got, p.Users...)
				return nil
			})
			if err != nil || len(got) == 0 {
				t.Fatalf("%v %+v", err, got)
			}
			if first := got[0]; first.Ref != tc.ref || first.ShortUUID != "abc123" || first.SubURL != "https://sub.example.com/abc123" {
				t.Fatalf("первый пользователь %+v", first)
			}
		})
	}
}
