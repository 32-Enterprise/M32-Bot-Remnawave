package core_test

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// Заявки на вывод денег за друзей: деньги и личные данные, право grant.
func init() {
	for name, pc := range map[string]permCase{
		"Withdrawals": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.Withdrawals(ctx, a, "", "", 0))
		}},
		"WithdrawalCard": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.WithdrawalCard(ctx, a, f.withdraw))
		}},
		"PayWithdraw": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.PayWithdraw(ctx, a, f.withdraw))
		}},
		"RejectWithdraw": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.RejectWithdraw(ctx, a, f.withdraw, "нет реквизитов"))
		}},
		"TakeWithdraw": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.TakeWithdraw(ctx, a, f.withdraw))
		}},
	} {
		permTable[name] = pc
	}
}
