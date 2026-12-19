package panel_test

import (
	"context"
	"testing"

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
