package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/migrate"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/stars"
	"github.com/32-Enterprise/worker/settings"
)

const (
	adminOwner = 1
	ownerPass  = "correct horse battery"
	adminIP    = "203.0.113.5:4000"
)

var adminT0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// adminEnv это сервер админки на фейках: ядро, часы, хранилище, панель.
type adminEnv struct {
	t       *testing.T
	s       *Server
	c       *core.Core
	st      *coretest.Store
	clock   *coretest.Clock
	cfg     *settings.Settings
	panel   *coretest.Panel
	notes   *coretest.Notifier
	stars   *stars.Gateway
	rec     *gatewaytest.FakeRecurrer
	sender  *coretest.Sender
	owner   string // cookie владельца
	backups string // каталог бэкапов переезда
	tg      *adminTG
	group   *adminGroup
	profile *adminProfile
}

// adminGroup это Telegram для группы уведомлений: группа «Админы» с темами, бот в ней админ.
type adminGroup struct {
	gone   map[int64]bool // номера тем, которых в группе нет
	probes int
	next   int64
}

func (g *adminGroup) GroupInfo(context.Context, int64) (core.GroupInfo, error) {
	return core.GroupInfo{Title: "Админы", Forum: true, Rights: core.ChatRights{Status: "administrator", ManageTopics: true, DeleteMessages: true}}, nil
}

func (g *adminGroup) ProbeTopic(_ context.Context, _, thread int64, _ string) error {
	if g.gone[thread] {
		return core.ErrTopicGone
	}
	g.probes++
	return nil
}

func (g *adminGroup) CreateTopic(context.Context, int64, string) (int64, error) {
	g.next++
	return 200 + g.next, nil
}

// adminTG это Telegram для смены токена бота: принимает только токен 123:good.
type adminTG struct{ webhook, changed string }

func (f *adminTG) CheckToken(_ context.Context, token string) error {
	if token != "123:good" {
		return errors.New("Unauthorized")
	}
	return nil
}

func (f *adminTG) SetWebhook(_ context.Context, token string) error { f.webhook = token; return nil }
func (f *adminTG) TokenChanged(_ context.Context, token string)     { f.changed = token }

func newAdminEnv(t *testing.T) *adminEnv {
	t.Helper()
	return newAdminEnvWith(t, nil, nil)
}

// newAdminEnvWith это окружение с ботом для превью оформления и загрузкой фото.
func newAdminEnvWith(t *testing.T, design Designer, photos core.PhotoUploader) *adminEnv {
	t.Helper()
	st := coretest.NewStore()
	e := &adminEnv{t: t, st: st, clock: coretest.NewClock(adminT0), cfg: coretest.NewConfig(t),
		panel: coretest.NewPanel(), notes: &coretest.Notifier{Users: st}, tg: &adminTG{}, group: &adminGroup{gone: map[int64]bool{}},
		profile: newAdminProfile()}
	// Сквады пробного выбраны, как у настроенного бота: без них пробный не выдаётся, а «Нужно внимание» об этом говорит.
	for k, v := range map[string]string{"manual.enabled": "true", "manual.details": "Карта 0000", "stars.enabled": "true", "fake.enabled": "true",
		"recurring.enabled": "true", "trial.squads": "11111111-1111-4111-8111-111111111111"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.cfg.Set("summary.tz", "UTC"); err != nil {
		t.Fatal(err)
	}
	// Первая настройка скрыта, как у бота, который уже работает: её сигнал и число шагов в меню не попадают в общие
	// эталоны. Экран первой настройки проверяют свои тесты.
	if err := e.cfg.Set("setup.done", "true"); err != nil {
		t.Fatal(err)
	}
	// Проверка подключения после выдачи подписки здесь не нужна: её задача заняла бы номер в общем счётчике фейка
	// и сдвинула номера абонентов и платежей в эталонах, на которые опираются тесты админки.
	if err := e.cfg.Set("notify.connect_minutes", "0"); err != nil {
		t.Fatal(err)
	}
	e.stars = stars.New(e.cfg)
	e.rec = gatewaytest.NewFakeRecurrer("s")
	e.sender = &coretest.Sender{}
	e.backups = filepath.Join(t.TempDir(), "import")
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: adminOwner, Sender: e.sender, Texts: coretest.NewTexts(t),
		Gateways: []core.Gateway{manual.New(e.cfg), e.stars, e.rec}, Methods: e.cfg,
		BotBackups: migrate.Files{Dir: e.backups, Max: core.MaxBotBackup}, Photos: photos, Telegram: e.tg, Group: e.group,
		Profile: e.profile})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// Часы лимита запросов идут вперёд сами: тесты шлют много запросов подряд, а часы ядра стоят на месте.
	var tick atomic.Int64
	e.s = New(Deps{Text: fakeTexts, Log: log, Now: func() time.Time { return adminT0.Add(time.Duration(tick.Add(1)) * time.Second) }})
	RegisterAdmin(e.s, AdminDeps{Core: e.c, Bot: func() string { return "test_bot" }, Design: design, Now: e.clock.Now})
	if err := e.c.SetOwnerPassword(context.Background(), ownerPass); err != nil {
		t.Fatal(err)
	}
	e.owner = e.session(adminOwner, ownerPass)
	return e
}

// session проводит вход через ядро и отдаёт cookie сессии.
func (e *adminEnv) session(tg int64, pass string) string {
	e.t.Helper()
	ctx := context.Background()
	info := core.LoginInfo{IP: "203.0.113.5", Agent: "test"}
	step, err := e.c.LoginStart(ctx, tg, pass, info)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.c.AnswerLogin(ctx, step.ConfirmID, tg, step.Code); err != nil {
		e.t.Fatal(err)
	}
	token, _, err := e.c.LoginFinish(ctx, step.ConfirmID, step.Nonce, info)
	if err != nil {
		e.t.Fatal(err)
	}
	return AdminCookie + "=" + token
}

// do шлёт запрос с cookie. Изменяющий запрос получает заголовки защиты, как с настоящей страницы.
func (e *adminEnv) do(cookie, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.serve(rec, cookie, method, target, body)
	return rec
}

// serve отдаёт запрос админки серверу, ответ пишется в w.
func (e *adminEnv) serve(w http.ResponseWriter, cookie, method, target, body string) {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.RemoteAddr = adminIP
	req.Header.Set("User-Agent", "test")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if method != http.MethodGet {
		req.Header.Set("X-Worker", "1")
		req.Header.Set("Content-Type", "application/json")
	}
	e.s.ServeHTTP(w, req)
}

func (e *adminEnv) get(cookie, target string) *httptest.ResponseRecorder {
	return e.do(cookie, "GET", target, "")
}

func (e *adminEnv) post(cookie, target, body string) *httptest.ResponseRecorder {
	return e.do(cookie, "POST", target, body)
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var b ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("тело не JSON: %q", rec.Body)
	}
	return b.Code
}

// helper заводит помощника с правами (через «Да» владельца) и отдаёт его cookie.
func (e *adminEnv) helper(tg int64, perms ...core.Perm) string {
	e.t.Helper()
	ctx := context.Background()
	id, err := e.c.RequestAddHelper(ctx, e.c.ConsoleActor(), tg, perms, "helper password 1")
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, id.ID, adminOwner, true); err != nil {
		e.t.Fatal(err)
	}
	return e.session(tg, "helper password 1")
}

// subscriber заводит абонента с платной подпиской на 30 дней и одним устройством в панели.
func (e *adminEnv) subscriber(tg int64, name string) core.User {
	e.t.Helper()
	ctx := context.Background()
	u, err := e.c.Register(ctx, tg, name, "ru")
	if err != nil {
		e.t.Fatal(err)
	}
	tr, err := e.c.SaveTariff(ctx, e.c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Squads: []string{"a"},
		Periods: []core.Period{{Days: 30, Price: 20000}}})

	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := coretest.Adjust(ctx, e.c, u.ID, 50000, "тест"); err != nil {
		e.t.Fatal(err)
	}
	if _, err := coretest.Buy(ctx, e.c, u.ID, tr.ID, 30); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.c.ProcessDue(ctx); err != nil {
		e.t.Fatal(err)
	}
	sub, err := e.c.Sub(ctx, u.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	e.panel.AddDevice(sub.PanelUUID, "hw-1")
	return u
}

var contextBG = context.Background()

func httpReq(e *adminEnv, method, target, body, cookie string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.RemoteAddr = adminIP
	req.Header.Set("Cookie", cookie)
	return req
}

func serve(e *adminEnv, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, req)
	return rec
}

// confirmLast отвечает «Да» на последнее подтверждение владельцу.
func (e *adminEnv) confirmLast(yes bool) {
	e.t.Helper()
	var last int64
	for _, task := range e.st.Tasks() {
		if task.Kind == core.KindNotifyConfirm {
			var n core.ConfirmTask
			if err := json.Unmarshal(task.Payload, &n); err == nil && n.Kind != "login" {
				last = n.ConfirmID
			}
		}
	}
	if last == 0 {
		e.t.Fatal("нет подтверждения владельцу")
	}
	if err := e.c.AnswerConfirm(context.Background(), last, adminOwner, yes); err != nil {
		e.t.Fatal(err)
	}
	e.c.Settle() // импорт после «Да» идёт в фоне: тест смотрит на итог
}

// consent подключает автоплатёж абоненту: оплата с согласием на его тариф и вебхук кассы со способом оплаты.
func (e *adminEnv) consent(userID int64, method string) {
	e.t.Helper()
	ctx := context.Background()
	trs, err := e.c.Tariffs(ctx)
	if err != nil || len(trs) == 0 {
		e.t.Fatalf("тарифов нет: %v", err)
	}
	p, _, err := e.c.CreateSavingPayment(ctx, userID, "fake", 20000, "", core.ConsentRequest{TariffID: trs[0].ID, Days: 30, Agree: true, Amount: 20000})
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: "fake-" + strconv.FormatInt(p.ID, 10),
		ExtAmount: 20000, Status: core.PayPaid, Method: method}); err != nil {
		e.t.Fatal(err)
	}
}
