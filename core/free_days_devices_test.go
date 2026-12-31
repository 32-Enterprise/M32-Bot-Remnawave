package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Дни, выданные админом или промокодом, не продлевают докупленные устройства: они заканчиваются с оплаченным
// сроком, как при подарке. Второе бесплатное продление срок устройств не двигает.
func TestFreeDaysEndExtraDevices(t *testing.T) {
	cases := []struct {
		name  string
		grant func(t *testing.T, e *env, n int)
	}{
		{"дни от админа", func(t *testing.T, e *env, _ int) {
			if _, err := e.c.GrantDays(context.Background(), core.AsActor(owner), e.user.ID, 7); err != nil {
				t.Fatal(err)
			}
		}},
		{"промокод на дни", func(t *testing.T, e *env, n int) {
			code := []string{"WEEK0A", "WEEK0B"}[n]
			e.promo(t, core.Promo{Code: code, Kind: core.PromoDays, Value: 7, MaxUses: 10})
			if _, err := e.c.ApplyPromo(context.Background(), e.user.ID, code); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			sub := e.bought(t)
			sub.ExtraDevices = 2
			e.st.SetSub(sub)
			paidEnd := sub.ExpiresAt
			for n := range 2 {
				tc.grant(t, e, n)
				cur, _ := e.c.Sub(ctx, e.user.ID)
				if !cur.ExpiresAt.Equal(paidEnd.Add(time.Duration(n+1)*7*day)) || cur.ExtraDevices != 2 || !cur.ExtraDevicesUntil.Equal(paidEnd) {
					t.Fatalf("после %d-й выдачи: до %v, устройства %d до %v, оплачено до %v",
						n+1, cur.ExpiresAt, cur.ExtraDevices, cur.ExtraDevicesUntil, paidEnd)
				}
			}
		})
	}
}
