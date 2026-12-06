package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
)

// consoleGate открывает базу и собирает ядро для команд ворот админки: без сети, без бота и без панели, поэтому
// команды работают, даже когда бот лежит. Служба может работать: новую запись она подхватит при перечитывании
// настроек.
func consoleGate(env Env, do func(ctx context.Context, c *core.Core) error) error {
	db, err := store.Open(env.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	cfg, err := settings.New(store.NewSettingsStore(db), env.SecretKey, time.Now)
	if err != nil {
		return err
	}
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: env.OwnerID, PublicURL: env.PublicURL})
	return do(context.Background(), c)
}

// printGate печатает ссылку ворот или, при выключенных воротах, адрес админки.
func printGate(out io.Writer, g core.AdminGate) {
	if !g.On {
		fmt.Fprintf(out, "Ворота админки выключены, админка открыта без ссылки:\n%s\nВключить ворота: worker admin gate rotate\n", g.URL)
		return
	}
	fmt.Fprintf(out, "Ссылка на админку (пускает браузер на 30 дней, никому не пересылайте):\n%s\n", g.URL)
}

// adminLink печатает ссылку ворот админки: запасной ход владельцу, который потерял ссылку и не может спросить бота.
func adminLink(env Env, out io.Writer) error {
	return consoleGate(env, func(ctx context.Context, c *core.Core) error {
		g, err := c.AdminGateLink(ctx, c.ConsoleActor())
		if err != nil {
			return err
		}
		printGate(out, g)
		return nil
	})
}

// adminGateRotate меняет секрет ворот: старая ссылка и пропуска всех браузеров перестают действовать.
func adminGateRotate(env Env, out io.Writer) error {
	return consoleGate(env, func(ctx context.Context, c *core.Core) error {
		g, err := c.RotateAdminGate(ctx, c.ConsoleActor())
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "Секрет ворот сменён: старая ссылка и пропуска браузеров больше не действуют.")
		printGate(out, g)
		return nil
	})
}

// adminGateOff выключает ворота: админка открыта без ссылки, как до ворот. Включает их снова rotate.
func adminGateOff(env Env, out io.Writer) error {
	return consoleGate(env, func(ctx context.Context, c *core.Core) error {
		if err := c.AdminGateOff(ctx); err != nil {
			return err
		}
		g, err := c.AdminGateLink(ctx, c.ConsoleActor())
		if err != nil {
			return err
		}
		printGate(out, g)
		return nil
	})
}
