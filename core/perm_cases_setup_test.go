package core_test

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// Первая настройка: шаги, проверка бота и скрытие только у владельца.
func init() {
	for name, pc := range map[string]permCase{
		"SetupState": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.SetupState(ctx, a))
		}},
		"SetupCheck": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.SetupCheck(ctx, a))
		}},
		"SetupHide": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.SetupHide(ctx, a))
		}},
	} {
		permTable[name] = pc
	}
}
