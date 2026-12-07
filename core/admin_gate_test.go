package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/redact"
	"github.com/32-Enterprise/worker/settings"
)

type gateEnv struct {
	*env
	c   *core.Core
	set *redact.Set
}

func newGateEnv(t *testing.T) *gateEnv {
	t.Helper()
	e := newEnv(t)
	set := &redact.Set{}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		PublicURL: "https://bot.example.com/", Secrets: set})
	return &gateEnv{env: e, c: c, set: set}
}

// secretOf достаёт секрет из ссылки ворот.
func secretOf(t *testing.T, g core.AdminGate) string {
	t.Helper()
	s, ok := strings.CutPrefix(g.URL, "https://bot.example.com/admin/g/")
	if !ok || len(s) < 40 || !g.On {
		t.Fatalf("ссылка ворот: в начале адрес админки %v, длина секрета %d, включены %v", ok, len(s), g.On)
	}
	return s
}

func (e *gateEnv) actions() []string {
	var out []string
	for _, a := range e.st.Audit() {
		if strings.HasPrefix(a.Action, "admin.gate.") {
			out = append(out, a.Action)
		}
	}
	return out
}

// Первый запуск создаёт секрет ворот: в базе он зашифрован, в журнале запись без секрета, второй запуск его не меняет.
// Ссылка ведёт на /admin/g/<секрет>, верный секрет даёт куку, кука пускает, секрет вместо куки не пускает.
func TestAdminGateCreate(t *testing.T) {
	ctx := context.Background()
	e := newGateEnv(t)
	if e.c.AdminGatePass("") {
		t.Fatal("ворота без секрета открыты")
	}
	if _, ok := e.c.AdminGateEnter("x"); ok {
		t.Fatal("ворота без секрета пускают по ссылке")
	}
	if err := e.c.EnsureAdminGate(ctx); err != nil {
		t.Fatal(err)
	}
	g, err := e.c.AdminGateLink(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	secret := secretOf(t, g)
	stored, ok := e.st.StoredSetting(settings.KeyAdminGate)
	if !ok || stored == "" || strings.Contains(stored, secret) {
		t.Fatalf("секрет в базе не зашифрован: %v", ok)
	}
	if err := e.c.EnsureAdminGate(ctx); err != nil {
		t.Fatal(err)
	}
	again, _ := e.c.AdminGateLink(ctx, core.AsActor(owner))
	if again.URL != g.URL {
		t.Fatal("повторный запуск сменил секрет")
	}
	if got := e.actions(); len(got) != 1 || got[0] != "admin.gate.create" {
		t.Fatalf("журнал: %v", got)
	}
	for _, a := range e.st.Audit() {
		for _, v := range a.Details {
			if strings.Contains(v, secret) {
				t.Fatal("секрет в журнале")
			}
		}
	}
	if !strings.Contains(e.set.String("ссылка "+secret), redact.Mask) {
		t.Fatal("секрет не попал в фильтр журнала")
	}

	cookie, ok := e.c.AdminGateEnter(secret)
	if !ok || cookie == "" || cookie == secret || cookie != g.Cookie {
		t.Fatalf("вход по ссылке: %v", ok)
	}
	cases := []struct {
		name   string
		cookie string
		want   bool
	}{
		{"кука ворот", cookie, true},
		{"без куки", "", false},
		{"секрет вместо куки", secret, false},
		{"чужая кука", cookie[:len(cookie)-1] + "x", false},
		{"слово off", "off", false},
	}
	for _, c := range cases {
		if got := e.c.AdminGatePass(c.cookie); got != c.want {
			t.Errorf("%s: %v, ждали %v", c.name, got, c.want)
		}
	}
	for _, wrong := range []string{"", "off", secret + "x", secret[1:], strings.ToUpper(secret)} {
		if _, ok := e.c.AdminGateEnter(wrong); ok && wrong != secret {
			t.Errorf("неверный секрет длиной %d пустил", len(wrong))
		}
	}
}

// Секрет создан впервые (установка или обновление на версию с воротами): владелец один раз получает в личку
// письмо со ссылкой. В очереди ссылки нет, её подставляет отправка; второй запуск письма не ставит.
func TestAdminGateHello(t *testing.T) {
	ctx := context.Background()
	e := newGateEnv(t)
	for range 2 {
		if err := e.c.EnsureAdminGate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	g, err := e.c.AdminGateLink(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	secret := secretOf(t, g)
	hello := 0
	for _, task := range e.st.Tasks() {
		if strings.Contains(string(task.Payload), secret) {
			t.Fatal("секрет ворот в очереди")
		}
		if task.Kind == core.KindNotifyOwner && strings.Contains(string(task.Payload), core.GateHelloKey) {
			hello++
		}
	}
	if hello != 1 {
		t.Fatalf("писем о воротах в очереди: %d, ждали 1", hello)
	}
	if _, err := e.c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if len(e.notes.ToOwner) != 1 || e.notes.ToOwner[0].Key != core.GateHelloKey || e.notes.ToOwner[0].Vars["url"] != g.URL {
		t.Fatalf("письмо владельцу: писем %d, ссылка совпала %v", len(e.notes.ToOwner),
			len(e.notes.ToOwner) == 1 && e.notes.ToOwner[0].Vars["url"] == g.URL)
	}
}

// Ссылку отдаёт владельцу и помощнику команды, абоненту нет; если секрета ещё нет, ссылка его создаёт.
func TestAdminGateLinkCreates(t *testing.T) {
	ctx := context.Background()
	e := newGateEnv(t)
	g, err := e.c.AdminGateLink(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	secretOf(t, g)
	if got := e.actions(); len(got) != 1 || got[0] != "admin.gate.create" {
		t.Fatalf("журнал: %v", got)
	}
	if _, err := e.c.AdminGateLink(ctx, core.AsActor(e.user.TgID)); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("абонент получил ссылку: %v", err)
	}
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		return tx.SaveAdmin(core.Admin{TgID: 50, PassHash: "x", Perms: []core.Perm{core.PermUsers}, CreatedAt: e.clock.Now()})
	}); err != nil {
		t.Fatal(err)
	}
	h, err := e.c.AdminGateLink(ctx, core.AsActor(50))
	if err != nil || h.URL != g.URL {
		t.Fatalf("помощник не получил ту же ссылку: %v, совпала %v", err, h.URL == g.URL)
	}
}

// Смена секрета: старая ссылка и старые куки перестают действовать, новые работают, в журнале запись.
// Выключение открывает админку без куки, ссылка ведёт на /admin/; смена секрета включает ворота снова.
func TestAdminGateRotateAndOff(t *testing.T) {
	ctx := context.Background()
	e := newGateEnv(t)
	if err := e.c.EnsureAdminGate(ctx); err != nil {
		t.Fatal(err)
	}
	old, _ := e.c.AdminGateLink(ctx, core.AsActor(owner))
	oldSecret := secretOf(t, old)
	g, err := e.c.RotateAdminGate(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	secret := secretOf(t, g)
	if secret == oldSecret {
		t.Fatal("секрет не сменился")
	}
	if e.c.AdminGatePass(old.Cookie) {
		t.Error("старая кука пускает после смены")
	}
	if _, ok := e.c.AdminGateEnter(oldSecret); ok {
		t.Error("старая ссылка пускает после смены")
	}
	if !e.c.AdminGatePass(g.Cookie) {
		t.Error("новая кука не пускает")
	}
	if c, ok := e.c.AdminGateEnter(secret); !ok || c != g.Cookie {
		t.Error("новая ссылка не пускает")
	}
	if !strings.Contains(e.set.String(secret), redact.Mask) {
		t.Error("новый секрет не попал в фильтр журнала")
	}

	if err := e.c.AdminGateOff(ctx); err != nil {
		t.Fatal(err)
	}
	if !e.c.AdminGatePass("") {
		t.Error("выключенные ворота не пускают без куки")
	}
	if c, ok := e.c.AdminGateEnter("что угодно"); !ok || c != "" {
		t.Errorf("выключенные ворота по ссылке: кука пустая %v, пустили %v", c == "", ok)
	}
	off, err := e.c.AdminGateLink(ctx, e.c.ConsoleActor())
	if err != nil || off.On || off.URL != "https://bot.example.com/admin/" || off.Cookie != "" {
		t.Fatalf("ссылка при выключенных воротах: %+v %v", off, err)
	}
	if err := e.c.EnsureAdminGate(ctx); err != nil {
		t.Fatal(err)
	}
	if !e.c.AdminGatePass("") {
		t.Error("перезапуск включил выключенные ворота")
	}
	on, err := e.c.RotateAdminGate(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	secretOf(t, on)
	if e.c.AdminGatePass("") || !e.c.AdminGatePass(on.Cookie) {
		t.Error("смена секрета не включила ворота")
	}
	want := []string{"admin.gate.create", "admin.gate.rotate", "admin.gate.off", "admin.gate.rotate"}
	if got := e.actions(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("журнал: %v", got)
	}
}

// Ядро без записи настроек ворот не создаёт и не пускает никого.
func TestAdminGateWithoutConfig(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	bare := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: plainConfig{e.cfg}, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	if err := bare.EnsureAdminGate(ctx); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("создание: %v", err)
	}
	if err := bare.AdminGateOff(ctx); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("выключение: %v", err)
	}
	if _, err := bare.RotateAdminGate(ctx, core.AsActor(owner)); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("смена: %v", err)
	}
	if _, err := bare.AdminGateLink(ctx, core.AsActor(owner)); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("ссылка: %v", err)
	}
	if bare.AdminGatePass("") {
		t.Fatal("ворота без настроек открыты")
	}
}
