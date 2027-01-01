package core_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/redact"
)

// keyIP это адрес своего сервиса владельца в тестах ключей чтения.
const keyIP = "198.51.100.7"

// keyEnv это ядро с фильтром секретов журнала: по нему видно, что ключ не уйдёт в журнал.
type keyEnv struct {
	*env
	set *redact.Set
}

func newKeyEnv(t *testing.T) *keyEnv {
	t.Helper()
	e := newEnv(t)
	for k, v := range map[string]string{"manual.enabled": "true", "manual.details": "Карта 0000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	set := &redact.Set{}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Secrets: set,
		Gateways: []core.Gateway{manual.New(e.cfg)}})
	return &keyEnv{env: e, set: set}
}

// readKey заводит ключ чтения через «Да» владельца и отдаёт ключ.
func (e *keyEnv) readKey(t *testing.T, name, ip string) string {
	t.Helper()
	ctx := context.Background()
	token, p, err := e.c.RequestReadKey(ctx, core.AsActor(owner), name, ip)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, p.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	return token
}

func (e *keyEnv) keys(t *testing.T) []core.ReadKey {
	t.Helper()
	list, err := e.c.ReadKeys(context.Background(), core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// Ключ показывается один раз, в заявке и в базе только SHA-256, работает ключ только после «Да».
func TestReadKeyWorksAfterYes(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token, p, err := e.c.RequestReadKey(ctx, core.AsActor(owner), "  Север  ", keyIP)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(token, "wk_") || len(token) < 3+32 || p.ID == 0 || p.ExpiresAt.IsZero() {
		t.Fatalf("ключ %d знаков, заявка %+v", len(token), p)
	}
	if e.set.String(token) != redact.Mask {
		t.Error("ключ не попал в фильтр журнала")
	}
	var cf core.Confirm
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		var err error
		cf, err = tx.Confirm(p.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(token))
	if cf.Kind != "add_read_key" || strings.Contains(string(cf.Payload), token) || !strings.Contains(string(cf.Payload), hex.EncodeToString(sum[:])) {
		t.Errorf("заявка %s: %s", cf.Kind, cf.Payload)
	}
	for _, task := range e.st.Tasks() {
		if strings.Contains(string(task.Payload), token) {
			t.Errorf("ключ в очереди: %s", task.Kind)
		}
	}
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); !errors.Is(err, core.ErrSessionGone) {
		t.Errorf("до «Да»: %v", err)
	}
	if e.c.ReadKeyPass(ctx, token) {
		t.Error("ворота пустили ключ до «Да»")
	}
	if len(e.keys(t)) != 0 {
		t.Error("ключ в списке до «Да»")
	}
	if err := e.c.AnswerConfirm(ctx, p.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	list := e.keys(t)
	if len(list) != 1 || list[0].Name != "Север" || list[0].IP != keyIP || !list[0].CreatedAt.Equal(e.clock.Now()) ||
		!list[0].SeenAt.IsZero() || !list[0].DisabledAt.IsZero() || list[0].ID == 0 {
		t.Fatalf("список: %+v", list)
	}
	if _, k, err := e.c.ReadKeyActor(ctx, token, keyIP); err != nil || k.ID != list[0].ID || !k.SeenAt.Equal(e.clock.Now()) {
		t.Errorf("после «Да»: %+v %v", k, err)
	}
	if !e.c.ReadKeyPass(ctx, token) {
		t.Error("ворота не пустили живой ключ")
	}
	for _, a := range e.st.Audit() {
		if strings.Contains(a.Target+a.Details["name"]+a.Details["server_ip"], token) {
			t.Errorf("ключ в журнале: %+v", a)
		}
	}
	if !hasAudit(e.st.Audit(), "request:add_read_key") || !hasAudit(e.st.Audit(), "approve:add_read_key") {
		t.Errorf("журнал: %+v", e.st.Audit())
	}
}

func hasAudit(log []core.AuditEntry, action string) bool {
	for _, a := range log {
		if a.Action == action {
			return true
		}
	}
	return false
}

func TestReadKeyRejected(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token, p, err := e.c.RequestReadKey(ctx, core.AsActor(owner), "Север", keyIP)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, p.ID, owner, false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); !errors.Is(err, core.ErrSessionGone) {
		t.Errorf("после «Нет»: %v", err)
	}
	if len(e.keys(t)) != 0 {
		t.Error("ключ в списке после «Нет»")
	}
}

func TestReadKeyInput(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	cases := []struct {
		name, key, ip, wantIP string
		ok                    bool
	}{
		{"IPv4", "Север", "203.0.113.9", "203.0.113.9", true},
		{"IPv6 в коротком виде", "Север", "2001:DB8:0:0::1", "2001:db8::1", true},
		{"IPv4 внутри IPv6", "Север", "::ffff:203.0.113.9", "203.0.113.9", true},
		{"имя 40 знаков", strings.Repeat("ю", 40), keyIP, keyIP, true},
		{"пробелы вокруг адреса", "Север", " 203.0.113.9 ", "203.0.113.9", true},
		{"пустое имя", "  ", keyIP, "", false},
		{"имя 41 знак", strings.Repeat("ю", 41), keyIP, "", false},
		{"управляющий знак в имени", "Се\nвер", keyIP, "", false},
		{"не UTF-8", "Се\xffвер", keyIP, "", false},
		{"нет адреса", "Север", "", "", false},
		{"сеть вместо адреса", "Север", "203.0.113.0/24", "", false},
		{"два адреса", "Север", "203.0.113.9,203.0.113.10", "", false},
		{"имя сайта", "Север", "example.com", "", false},
		{"зона IPv6", "Север", "fe80::1%eth0", "", false},
		{"адрес с портом", "Север", "203.0.113.9:443", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, p, err := e.c.RequestReadKey(ctx, core.AsActor(owner), tc.key, tc.ip)
			if !tc.ok {
				if !errors.Is(err, core.ErrInvalid) {
					t.Fatalf("ждали ErrInvalid, получили %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := e.c.AnswerConfirm(ctx, p.ID, owner, true); err != nil {
				t.Fatal(err)
			}
			list := e.keys(t)
			if got := list[len(list)-1]; got.IP != tc.wantIP {
				t.Errorf("адрес %q, ждали %q", got.IP, tc.wantIP)
			}
		})
	}
}

func TestReadKeyActorChecks(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token := e.readKey(t, "Север", "2001:db8::7")
	cases := []struct {
		name, token, ip string
		want            error
	}{
		{"свой адрес", token, "2001:db8::7", nil},
		{"свой адрес в другой записи", token, "2001:DB8:0::7", nil},
		{"чужой адрес", token, "2001:db8::8", core.ErrForbidden},
		{"без адреса", token, "", core.ErrForbidden},
		{"чужой ключ", "wk_" + strings.Repeat("a", 43), "2001:db8::7", core.ErrSessionGone},
		{"без приставки", strings.TrimPrefix(token, "wk_"), "2001:db8::7", core.ErrSessionGone},
		{"пустой", "", "2001:db8::7", core.ErrSessionGone},
		{"слишком длинный", token + strings.Repeat("a", 200), "2001:db8::7", core.ErrSessionGone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := e.c.ReadKeyActor(ctx, tc.token, tc.ip); !errors.Is(err, tc.want) && (tc.want != nil || err != nil) {
				t.Errorf("ждали %v, получили %v", tc.want, err)
			}
		})
	}
	if e.c.ReadKeyPass(ctx, "wk_"+strings.Repeat("a", 43)) || e.c.ReadKeyPass(ctx, "") {
		t.Error("ворота пустили чужой ключ")
	}
}

// Время последнего запроса пишется не чаще раза в минуту: обычный запрос по ключу идёт чтением.
func TestReadKeySeenOncePerMinute(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token := e.readKey(t, "Север", keyIP)
	first := e.clock.Now()
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(30 * time.Second)
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); err != nil {
		t.Fatal(err)
	}
	if got := e.keys(t)[0].SeenAt; !got.Equal(first) {
		t.Errorf("через 30 секунд: %v, ждали %v", got, first)
	}
	e.clock.Add(31 * time.Second)
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); err != nil {
		t.Fatal(err)
	}
	if got := e.keys(t)[0].SeenAt; !got.Equal(e.clock.Now()) {
		t.Errorf("через минуту: %v, ждали %v", got, e.clock.Now())
	}
	if _, _, err := e.c.ReadKeyActor(ctx, token, "203.0.113.1"); !errors.Is(err, core.ErrForbidden) {
		t.Fatal(err)
	}
	e.clock.Add(2 * time.Minute)
	if _, _, err := e.c.ReadKeyActor(ctx, token, "203.0.113.1"); !errors.Is(err, core.ErrForbidden) {
		t.Fatal(err)
	}
	if got := e.keys(t)[0].SeenAt; got.Equal(e.clock.Now()) {
		t.Error("запрос с чужого адреса записан как работа ключа")
	}
}

// Ключ отключается сразу, без «Да»: и новый вход, и Actor, выданный до отключения.
func TestReadKeyDisable(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token := e.readKey(t, "Север", keyIP)
	other := e.readKey(t, "Юг", "203.0.113.20")
	actor, _, err := e.c.ReadKeyActor(ctx, token, keyIP)
	if err != nil {
		t.Fatal(err)
	}
	id := e.keys(t)[0].ID
	if err := e.c.DisableReadKey(ctx, core.AsActor(owner), id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.ReadKeyActor(ctx, token, keyIP); !errors.Is(err, core.ErrSessionGone) {
		t.Errorf("отключённый ключ: %v", err)
	}
	if e.c.ReadKeyPass(ctx, token) {
		t.Error("ворота пустили отключённый ключ")
	}
	if _, err := e.c.Overview(ctx, actor, core.PeriodToday); !errors.Is(err, core.ErrSessionGone) {
		t.Errorf("Actor отключённого ключа: %v", err)
	}
	if _, _, err := e.c.ReadKeyActor(ctx, other, "203.0.113.20"); err != nil {
		t.Errorf("второй ключ: %v", err)
	}
	list := e.keys(t)
	if len(list) != 2 || !list[0].DisabledAt.Equal(e.clock.Now()) || !list[1].DisabledAt.IsZero() {
		t.Errorf("список: %+v", list)
	}
	log := e.st.Audit()
	last := log[len(log)-1]
	if last.Action != "read_key.off" || last.AdminTg != owner || last.Target != "read_key:"+strconv.FormatInt(id, 10) || last.Details["name"] != "Север" {
		t.Errorf("журнал: %+v", last)
	}
	if err := e.c.DisableReadKey(ctx, core.AsActor(owner), 999); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("нет такого ключа: %v", err)
	}
}

// Ключ это только чтение: права stats и users, без записи, без разделов владельца и любого админа.
func TestReadKeyReadOnly(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	token := e.readKey(t, "Север", keyIP)
	actor, _, err := e.c.ReadKeyActor(ctx, token, keyIP)
	if err != nil {
		t.Fatal(err)
	}
	id := e.keys(t)[0].ID
	reads := []struct {
		name string
		call func() error
	}{
		{"обзор", func() error { _, err := e.c.Overview(ctx, actor, core.PeriodToday); return err }},
		{"абоненты", func() error { _, err := e.c.FindUsers(ctx, actor, "", "", 0); return err }},
		{"карточка", func() error { _, err := e.c.UserCard(ctx, actor, e.user.ID); return err }},
		{"платежи", func() error { _, err := e.c.Payments(ctx, actor, core.PaymentFilter{}, 0); return err }},
		{"рефералы", func() error { _, err := e.c.RefLeaders(ctx, actor); return err }},
	}
	for _, r := range reads {
		if err := r.call(); err != nil {
			t.Errorf("%s: %v", r.name, err)
		}
	}
	a, err := e.c.Require(ctx, actor, core.PermUsers, "GET /api/admin/users")
	if err != nil || a.Owner || len(a.Perms) != 2 {
		t.Errorf("права ключа: %+v %v", a, err)
	}
	before := e.st.Fingerprint()
	denied := []struct {
		name string
		call func() error
	}{
		{"бан", func() error { return e.c.Ban(ctx, actor, e.user.ID, "тест") }},
		{"команда", func() error { _, err := e.c.Team(ctx, actor); return err }},
		{"заявки любого админа", func() error { _, err := e.c.PendingConfirms(ctx, actor); return err }},
		{"новый ключ", func() error { _, _, err := e.c.RequestReadKey(ctx, actor, "Юг", keyIP); return err }},
		{"право владельца", func() error { _, err := e.c.Require(ctx, actor, core.PermOwner, "x"); return err }},
		{"отключить себя", func() error { return e.c.DisableReadKey(ctx, actor, id) }},
	}
	for _, d := range denied {
		n := len(e.st.Audit())
		if err := d.call(); !errors.Is(err, core.ErrForbidden) {
			t.Errorf("%s: ждали ErrForbidden, получили %v", d.name, err)
			continue
		}
		log := e.st.Audit()
		if len(log) != n+1 || !strings.HasPrefix(log[n].Action, "denied:") || log[n].Target != "read_key:"+strconv.FormatInt(id, 10) {
			t.Errorf("%s: отказ в журнале %+v", d.name, log[n:])
		}
	}
	// Ответ в поддержке ключу не положен: реплай без связи с абонентом отказывает, как человеку без права support.
	if _, err := e.c.SupportUser(ctx, actor, -5, 999); !errors.Is(err, core.ErrForbidden) {
		t.Errorf("поддержка: %v", err)
	}
	if e.st.Fingerprint() != before {
		t.Error("отказ ключу поменял состояние")
	}
}

// Платёж в списке у ключа не предлагает ни подтвердить, ни вернуть: ключ не владелец и без grant.
func TestReadKeyPaymentsNoActions(t *testing.T) {
	ctx := context.Background()
	e := newKeyEnv(t)
	if _, _, err := e.c.CreatePayment(ctx, e.user.ID, "manual", 50000); err != nil {
		t.Fatal(err)
	}
	token := e.readKey(t, "Север", keyIP)
	actor, _, err := e.c.ReadKeyActor(ctx, token, keyIP)
	if err != nil {
		t.Fatal(err)
	}
	mine, err := e.c.Payments(ctx, core.AsActor(owner), core.PaymentFilter{}, 0)
	if err != nil || len(mine.Items) != 1 || !mine.Items[0].CanConfirm {
		t.Fatalf("владельцу: %+v %v", mine.Items, err)
	}
	page, err := e.c.Payments(ctx, actor, core.PaymentFilter{}, 0)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("ключу: %+v %v", page.Items, err)
	}
	if r := page.Items[0]; r.CanConfirm || r.CanRefund {
		t.Errorf("ключу предложено действие: %+v", r)
	}
}

// Имя и адрес ключа приходят из формы админки: проверка не падает на любом вводе, годный ответ уже чистый
// и проходит проверку снова без изменений.
func FuzzReadKeyInput(f *testing.F) {
	for _, s := range [][2]string{{"Север", keyIP}, {" Юг ", "2001:db8::1"}, {"", ""}, {"a\x00b", "::ffff:1.2.3.4"}, {"x", "fe80::1%eth0"}} {
		f.Add(s[0], s[1])
	}
	f.Fuzz(func(t *testing.T, name, ip string) {
		n, addr, err := core.ReadKeyInput(name, ip)
		if err != nil {
			if !errors.Is(err, core.ErrInvalid) {
				t.Fatalf("ошибка не ErrInvalid: %v", err)
			}
			return
		}
		if r := []rune(n); len(r) == 0 || len(r) > 40 || strings.TrimSpace(n) != n {
			t.Fatalf("имя %q", n)
		}
		n2, addr2, err := core.ReadKeyInput(n, addr)
		if err != nil || n2 != n || addr2 != addr {
			t.Fatalf("повтор: %q %q %v", n2, addr2, err)
		}
	})
}
