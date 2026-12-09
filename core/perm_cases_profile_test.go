package core_test

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// Профиль бота в Telegram: только владелец.
func init() {
	for name, pc := range map[string]permCase{
		"BotProfile": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.BotProfile(ctx, a))
		}},
		"SetBotProfile": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return errOf(f.c.SetBotProfile(ctx, a, []core.BotProfileText{{Lang: "ru", Name: "Север"}}))
		}},
		"SetBotPhoto": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return f.c.SetBotPhoto(ctx, a, f.icon)
		}},
		"RemoveBotPhoto": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
			return f.c.RemoveBotPhoto(ctx, a)
		}},
	} {
		permTable[name] = pc
	}
}
