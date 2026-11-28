package core

import (
	"bytes"
	"context"
	"image/png"
	"time"
)

// Пределы своей иконки кабинета: PNG до 64 КБ, квадрат от 192 до 1024 точек. Меньше 192 телефон не примет
// как значок приложения, больше 1024 незачем.
const (
	maxIconBytes = 64 << 10
	minIconSide  = 192
	maxIconSide  = 1024
)

// AppIcon отдаёт свою иконку кабинета и когда её задали. Своей нет: ErrNotFound, тогда показывается иконка по умолчанию.
func (c *Core) AppIcon(ctx context.Context) ([]byte, time.Time, error) {
	return c.store.AppIcon(ctx)
}

// SetAppIcon задаёт свою иконку кабинета. Только владелец. Файл должен быть PNG до 64 КБ, квадратный от 192 до
// 1024 точек: его целиком разбирают здесь, чтобы телефону не ушло то, что не картинка.
func (c *Core) SetAppIcon(ctx context.Context, actorTg int64, data []byte) error {
	if _, err := c.Require(ctx, actorTg, PermOwner, "app.icon_set"); err != nil {
		return err
	}
	if err := checkIcon(data); err != nil {
		return err
	}
	return c.ownerAction(ctx, actorTg, "app.icon_set", func(tx Tx, now time.Time, res *ownerResult) error {
		res.Target, res.Details = "app.icon", map[string]string{"bytes": itoa(int64(len(data)))}
		return tx.SaveAppIcon(data, now)
	})
}

// ResetAppIcon возвращает иконку по умолчанию. Только владелец.
func (c *Core) ResetAppIcon(ctx context.Context, actorTg int64) error {
	return c.ownerAction(ctx, actorTg, "app.icon_reset", func(tx Tx, _ time.Time, res *ownerResult) error {
		res.Target = "app.icon"
		return tx.DeleteAppIcon()
	})
}

func checkIcon(data []byte) error {
	if len(data) > maxIconBytes {
		return ErrTooLong
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != cfg.Height || cfg.Width < minIconSide || cfg.Width > maxIconSide {
		return WithDetail(ErrInvalid, "нужен квадратный PNG от 192 до 1024 точек")
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return WithDetail(ErrInvalid, "файл PNG повреждён")
	}
	return nil
}
