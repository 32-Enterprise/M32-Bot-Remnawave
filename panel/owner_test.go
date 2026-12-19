package panel_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

// Под сохранённым номером в панели может оказаться другой пользователь: панель восстановили из копии или переехали
// на новую, а номера в 3.x идут заново. Свой он, если совпадает имя, второе имя или Telegram ID. Чужого синхронизация
// не трогает и заводит абонента под его именем, чтение отвечает «не найден», сброс трафика достаётся своему.
func TestSyncChecksUserBehindSavedID(t *testing.T) {
	cases := []struct {
		name  string
		saved paneltest.User // кто лежит под сохранённым номером
		state func(*panel.State)
		own   bool
	}{
		{"другой пользователь", paneltest.User{Username: "u2002", TelegramID: 2002},
			func(s *panel.State) { s.Username, s.TelegramID = "u1001", 1001 }, false},
		{"тот же Telegram ID", paneltest.User{Username: "custom", TelegramID: 1001},
			func(s *panel.State) { s.Username, s.TelegramID = "u1001", 1001 }, true},
		{"второе имя", paneltest.User{Username: "e05"},
			func(s *panel.State) { s.Username, s.AltUsername, s.TelegramID = "u1001", "e05", 1001 }, true},
	}
	for _, g := range generations {
		for _, tc := range cases {
			t.Run(g.name+" "+tc.name, func(t *testing.T) {
				p := paneltest.New(t, g.gen)
				c := newClient(p)
				ctx := context.Background()
				until := time.Now().Add(90 * 24 * time.Hour).UTC().Truncate(time.Second)
				tc.saved.Status, tc.saved.ExpireAt = "ACTIVE", until
				ref := p.Add(tc.saved)
				st := sampleState()
				tc.state(&st)
				st.PanelID, st.Enabled, st.ExpireAt = ref, false, time.Now().Add(-time.Hour)
				res, err := c.Sync(ctx, st)
				if err != nil {
					t.Fatal(err)
				}
				_, getErr := c.Get(ctx, st)
				if err := c.ResetTraffic(ctx, st); err != nil {
					t.Fatal(err)
				}
				users := p.Users()
				if tc.own {
					if res.Created || res.PanelID != ref || len(users) != 1 || users[0].Status != "DISABLED" {
						t.Fatalf("свой пользователь не обновлён: %+v, в панели %+v", res, users)
					}
					if getErr != nil || users[0].TrafficResets != 1 {
						t.Fatalf("свой пользователь: чтение %v, сбросов трафика %d", getErr, users[0].TrafficResets)
					}
					return
				}
				if !panel.IsNotFound(getErr) {
					t.Fatalf("чтение по номеру другого пользователя: %v", getErr)
				}
				if !res.Created || res.PanelID == ref || len(users) != 2 {
					t.Fatalf("абонент не заведён заново: %+v, в панели %+v", res, users)
				}
				if o := users[0]; o.Username != "u2002" || o.TelegramID != 2002 || o.Status != "ACTIVE" || !o.ExpireAt.Equal(until) || o.TrafficResets != 0 {
					t.Fatalf("чужой пользователь изменён: %+v", o)
				}
				if n := users[1]; n.Username != "u1001" || n.TelegramID != 1001 || n.Status != "DISABLED" || n.TrafficResets != 1 {
					t.Fatalf("абонент заведён не так: %+v", n)
				}
			})
		}
	}
}

// Устройства, отвязка и новая ссылка достаются абоненту, которого нашла бы синхронизация: под сохранённым номером
// другой пользователь, и абонента ищут по имени. Нет его: ответ «не найден». Другого пользователя они не трогают.
func TestDeviceOpsCheckUserBehindSavedID(t *testing.T) {
	for _, g := range generations {
		for _, withOwn := range []bool{true, false} {
			name := g.name + " своего нет"
			if withOwn {
				name = g.name + " свой под другим номером"
			}
			t.Run(name, func(t *testing.T) {
				p := paneltest.New(t, g.gen)
				c := newClient(p)
				ctx := context.Background()
				until := time.Now().Add(90 * 24 * time.Hour).UTC().Truncate(time.Second)
				ref := p.Add(paneltest.User{Username: "u2002", TelegramID: 2002, Status: "ACTIVE", ExpireAt: until, Devices: []string{"f1"}})
				other := p.Users()[0]
				if withOwn {
					p.Add(paneltest.User{Username: "u1001", TelegramID: 1001, Status: "ACTIVE", ExpireAt: until, Devices: []string{"a", "b"}})
				}
				st := panel.State{PanelID: ref, Username: "u1001", TelegramID: 1001}
				list, listErr := c.Devices(ctx, st)
				delErr := c.DeleteDevice(ctx, st, "f1")
				resetErr := c.ResetDevices(ctx, st)
				res, revokeErr := c.RevokeLink(ctx, st)
				users := p.Users()
				if o := users[0]; !slices.Equal(o.Devices, []string{"f1"}) || o.ShortUUID != other.ShortUUID {
					t.Fatalf("другой пользователь изменён: %+v", o)
				}
				if !withOwn {
					for _, err := range []error{listErr, delErr, resetErr, revokeErr} {
						if !panel.IsNotFound(err) {
							t.Fatalf("своего нет, а ответ %v", err)
						}
					}
					return
				}
				if listErr != nil || len(list) != 2 || list[0].HWID != "a" || delErr != nil || resetErr != nil || revokeErr != nil {
					t.Fatalf("устройства %+v: %v, %v, %v, %v", list, listErr, delErr, resetErr, revokeErr)
				}
				if own := users[1]; len(own.Devices) != 0 || res.PanelID != p.Ref("u1001") || res.SubscriptionURL != p.URL()+"/sub/"+own.ShortUUID {
					t.Fatalf("абонент %+v, новая ссылка %+v", own, res)
				}
			})
		}
	}
}
