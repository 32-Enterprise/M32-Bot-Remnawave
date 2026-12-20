package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Под сохранённым номером абонента в панели другой пользователь: панель восстановили из копии или переехали на новую,
// а номера в 3.x идут заново. Список устройств, отвязка и новая ссылка ищут своего абонента, как синхронизация: по
// номеру, если под ним он сам, иначе по имени. Другого пользователя они не трогают. Своего нет: устройств нет, а
// отвязать и перевыпустить нечего, и абонент слышит, что подписка ещё оформляется.
func TestDeviceOpsLeaveOtherUserBehindRef(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (*env, core.Subscription, string) {
		e := newEnv(t)
		sub := e.bought(t)
		e.panel.Remove(sub.PanelUUID)
		e.panel.AddListed(core.PanelEntry{Ref: sub.PanelUUID, Username: "u777", TgID: 777, Status: "ACTIVE", ExpireAt: sub.ExpiresAt})
		e.panel.AddDevice(sub.PanelUUID, "f1")
		return e, sub, linkOf(t, e, sub.PanelUUID, "u777")
	}
	untouched := func(t *testing.T, e *env, ref, link string) {
		t.Helper()
		if got := e.panel.HWIDs(ref); !slices.Equal(got, []string{"f1"}) {
			t.Fatalf("у другого пользователя устройства %v", got)
		}
		if got := linkOf(t, e, ref, "u777"); got != link {
			t.Fatalf("ссылка другого пользователя %s, была %s", got, link)
		}
	}
	t.Run("свой под другим номером", func(t *testing.T) {
		e, sub, link := setup(t)
		e.panel.AddListed(core.PanelEntry{Ref: "ref-own", Username: "u1001", TgID: 1001, Status: "ACTIVE", ExpireAt: sub.ExpiresAt})
		e.panel.AddDevice("ref-own", "a")
		e.panel.AddDevice("ref-own", "b")
		list, err := e.c.Devices(ctx, e.user.ID)
		if err != nil || len(list) != 2 || list[0].HWID != "a" || list[1].HWID != "b" {
			t.Fatalf("устройства: %+v (%v)", list, err)
		}
		for _, hwid := range []string{"a", "f1"} {
			if err := e.c.DeleteDevice(ctx, e.user.ID, hwid); err != nil {
				t.Fatalf("отвязка %s: %v", hwid, err)
			}
		}
		if got := e.panel.HWIDs("ref-own"); !slices.Equal(got, []string{"b"}) {
			t.Fatalf("после отвязки у абонента %v", got)
		}
		if err := e.c.ResetDevices(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
		if got := e.panel.HWIDs("ref-own"); len(got) != 0 {
			t.Fatalf("после сброса у абонента %v", got)
		}
		fresh, err := e.c.RevokeLink(ctx, e.user.ID)
		if own := linkOf(t, e, "ref-own", "u1001"); err != nil || fresh.SubURL != own || own == sub.SubURL {
			t.Fatalf("новая ссылка %s, у абонента в панели %s (%v)", fresh.SubURL, own, err)
		}
		untouched(t, e, sub.PanelUUID, link)
	})
	t.Run("своего нет", func(t *testing.T) {
		e, sub, link := setup(t)
		if list, err := e.c.Devices(ctx, e.user.ID); err != nil || len(list) != 0 {
			t.Fatalf("своего нет, а устройства %+v (%v)", list, err)
		}
		if err := e.c.DeleteDevice(ctx, e.user.ID, "f1"); !errors.Is(err, core.ErrPanelPending) {
			t.Fatalf("отвязка: %v", err)
		}
		if err := e.c.ResetDevices(ctx, e.user.ID); !errors.Is(err, core.ErrPanelPending) {
			t.Fatalf("сброс: %v", err)
		}
		if _, err := e.c.RevokeLink(ctx, e.user.ID); !errors.Is(err, core.ErrPanelPending) {
			t.Fatalf("новая ссылка: %v", err)
		}
		if got, _ := e.c.Sub(ctx, e.user.ID); got.SubURL != sub.SubURL {
			t.Fatalf("ссылка в базе сменилась: %s", got.SubURL)
		}
		if n := e.st.Pending(core.KindPanelOp); n != 0 {
			t.Fatalf("действия ждут повтора: %d", n)
		}
		untouched(t, e, sub.PanelUUID, link)
	})
}

// linkOf это ссылка подписки пользователя панели с номером ref и именем name.
func linkOf(t *testing.T, e *env, ref, name string) string {
	t.Helper()
	got, err := e.panel.Get(context.Background(), core.PanelUser{Ref: ref, Username: name})
	if err != nil {
		t.Fatalf("пользователь %s под номером %s: %v", name, ref, err)
	}
	return got.SubURL
}
