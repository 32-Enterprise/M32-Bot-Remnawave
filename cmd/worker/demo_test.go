//go:build demo

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/settings"
)

// Витрина для работы над дизайном: весь Worker в процессе с фейковыми панелью и Telegram, правдоподобные данные,
// вход владельца уже выполнен. Не тест: запускается только с тегом demo и работает, пока его не прервут.
//
//	go test -tags demo -run TestDemo ./cmd/worker -timeout 0 -v
//
// DEMO_ADDR это адрес (по умолчанию 127.0.0.1:8099), DEMO_STATE это файл с куками админки и initData для Mini App
// (по умолчанию web/.demo/state.json), его читает web/scripts/shots.mjs.
// DEMO_YES=1: витрина сама нажимает «Да» владельца на подтверждения в Telegram, и денежные настройки из админки
// применяются, как после его ответа (режимы приглашений на снимках).

const (
	demoOwner    = 1
	demoBotToken = "123456:demo-bot-token"
	demoPassword = "demo owner password"
	// initData живёт час (api/app_session.go): витрина пишет файл заново чаще.
	demoStateEvery = 20 * time.Minute
)

func TestDemo(t *testing.T) {
	addr := envOr("DEMO_ADDR", "127.0.0.1:8099")
	statePath := envOr("DEMO_STATE", filepath.Join("..", "..", "web", ".demo", "state.json"))
	base := "http://" + addr

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tgFake := &demoTelegram{}
	tgSrv := newDemoServer(tgFake)
	defer tgSrv.Close()
	pn := paneltest.New(t, paneltest.V3)
	addDemoSquads(pn)
	env := Env{BotToken: demoBotToken, OwnerID: demoOwner, PublicURL: base, PanelURL: pn.URL(), PanelToken: paneltest.Token,
		SecretKey: settings.NewKey(), DBPath: filepath.Join(t.TempDir(), "demo.db"), TelegramURL: tgSrv.URL}
	a, err := build(env, slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	if err != nil {
		t.Fatal(err)
	}

	// DEMO_STYLE ставит вид кабинета (app.style), чтобы снять каждый вид: card, wallet, aura.
	if v := os.Getenv("DEMO_STYLE"); v != "" {
		if err := a.cfg.Set("app.style", v); err != nil {
			a.db.Close()
			t.Fatal(err)
		}
	}
	sd := newSeeder(ctx, a, pn.URL())
	sd.run()
	sd.look(ctx, a)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		a.db.Close()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- a.serve(ctx, ln) }()
	if os.Getenv("DEMO_YES") == "1" {
		go demoYes(ctx, a, tgFake)
	}

	if err := demoReady(ctx, a, tgFake, pn, base, statePath, sd); err != nil {
		t.Error(err)
		stop()
	}
	if err := <-done; err != nil {
		t.Error(err)
	}
}

// demoReady входит владельцем, пишет состояние для снимков и обновляет initData в нём, пока витрину не остановят.
func demoReady(ctx context.Context, a *app, tgFake *demoTelegram, pn *paneltest.Panel, base, statePath string, sd *seeder) error {
	st, err := demoPrepare(ctx, a, tgFake, pn, base, sd)
	if err != nil {
		return err
	}
	if err := writeState(statePath, st); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "\nвитрина: %s/app/\nадминка (ссылка ворот): %s\nсостояние для снимков: %s\n", base, st.GateURL, statePath)
	for _, f := range sd.skipped {
		fmt.Fprintln(os.Stderr, "не наполнено:", f)
	}
	fmt.Fprintln(os.Stderr, "остановить: Ctrl+C")
	refresh := time.NewTicker(demoStateEvery)
	defer refresh.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-refresh.C:
		}
		st.InitData = demoInitData(sd)
		if err := writeState(statePath, st); err != nil {
			return err
		}
	}
}

// demoState это то, что нужно снимкам: куки админки и подписанные initData абонентов.
type demoState struct {
	Base     string            `json:"base"`
	GateURL  string            `json:"gate_url"`
	Cookies  []demoCookie      `json:"cookies"`
	InitData map[string]string `json:"init_data"`
	// CardUser это номер абонента с подпиской: его карточку снимают в админке.
	CardUser int64 `json:"card_user"`
}

type demoCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Path  string `json:"path"`
}

// demoPrepare ждёт готовности процесса, входит владельцем и собирает состояние для снимков.
func demoPrepare(ctx context.Context, a *app, tgFake *demoTelegram, pn *paneltest.Panel, base string, sd *seeder) (demoState, error) {
	if err := waitHTTP(ctx, base+"/healthz"); err != nil {
		return demoState{}, err
	}
	link, err := a.core.AdminGateLink(ctx, a.core.ConsoleActor())
	if err != nil {
		return demoState{}, err
	}
	cookies, err := demoLogin(ctx, a, tgFake, base, link.URL)
	if err != nil {
		return demoState{}, fmt.Errorf("вход владельца: %w", err)
	}
	demoDevices(ctx, pn, sd)
	return demoState{Base: base, GateURL: link.URL, Cookies: cookies, InitData: demoInitData(sd),
		CardUser: sd.user(sd.people[0].tg)}, nil
}

func writeState(path string, st demoState) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// waitHTTP ждёт, пока адрес ответит 200: сервер поднимается в своей горутине.
func waitHTTP(ctx context.Context, url string) error {
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if code, _, _ := httpDo(ctx, "GET", url, "", ""); code == 200 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return errors.New("сервер не поднялся: " + url)
}
