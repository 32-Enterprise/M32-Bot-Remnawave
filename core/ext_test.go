package core_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// fakeSite это свой сайт владельца: отдаёт подписки к переезду и запоминает, о каких ему сказали.
type fakeSite struct {
	mu       sync.Mutex
	off      bool
	list     []core.ExtVless
	items    []core.ExtItem
	url      string
	err      error // сайт лежит
	movedErr error // сайт не принял переезд
	moved    []core.ExtVless
	asks     int
	others   int
}

func (s *fakeSite) On() bool { return !s.off }

func (s *fakeSite) Vless(_ context.Context, tgID int64) ([]core.ExtVless, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asks++
	if s.err != nil {
		return nil, s.err
	}
	var out []core.ExtVless
	for _, v := range s.list {
		if tgID == 0 || v.TgID == tgID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (s *fakeSite) Moved(_ context.Context, v core.ExtVless) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.movedErr != nil {
		return s.movedErr
	}
	s.moved = append(s.moved, v)
	// как настоящий сайт: переехавшая подписка из списка уходит
	s.list = slices.DeleteFunc(s.list, func(x core.ExtVless) bool { return x.SiteID == v.SiteID })
	return nil
}

func (s *fakeSite) Others(_ context.Context, _ int64) ([]core.ExtItem, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.others++
	if s.err != nil {
		return nil, "", s.err
	}
	return slices.Clone(s.items), s.url, nil
}

func (s *fakeSite) movedIDs() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []int64
	for _, v := range s.moved {
		ids = append(ids, v.SiteID)
	}
	return ids
}

// extEnv это окружение ядра со своим сайтом.
func extEnv(t *testing.T) (*env, *fakeSite) {
	t.Helper()
	e := newEnv(t)
	site := &fakeSite{url: "https://site.example"}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Ext: site})
	return e, site
}

// cabinetUser кладёт в панель пользователя сайта, как его заводит сайт: Telegram ID не пишет, лимита устройств
// нет (панель берёт общий), трафик 50 ГБ в месяц ставит ограничитель панели, сквад свой.
func (e *env) cabinetUser(ref, username string) core.PanelEntry {
	en := core.PanelEntry{Ref: ref, Username: username, Status: "ACTIVE", ExpireAt: t0.AddDate(0, 2, 14),
		CreatedAt: t0.AddDate(0, 0, -30), TrafficBytes: 50 * gb, Reset: "MONTH", Squads: []string{"vless-sq"}}
	e.panel.AddListed(en)
	return en
}

// reg заводит абонентов бота, как после /start: задача переносит подписки только им.
func (e *env) reg(t *testing.T, tgs ...int64) {
	t.Helper()
	for _, tg := range tgs {
		newEnvUser(t, e, tg)
	}
	e.st.DropTasks()
}

func (e *env) noSub(t *testing.T, tg int64) {
	t.Helper()
	u, err := e.c.UserByTg(context.Background(), tg)
	if err != nil {
		t.Fatalf("абонент %d пропал: %v", tg, err)
	}
	if _, err := e.c.Sub(context.Background(), u.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("у абонента %d появилась подписка: %v", tg, err)
	}
}

func offer(id, tg int64, en core.PanelEntry) core.ExtVless {
	return core.ExtVless{SiteID: id, TgID: tg, Ref: en.Ref, Username: en.Username, ExpiresAt: en.ExpireAt}
}

func (e *env) userSub(t *testing.T, tg int64) (core.User, core.Subscription) {
	t.Helper()
	ctx := context.Background()
	u, err := e.c.UserByTg(ctx, tg)
	if err != nil {
		t.Fatalf("абонент %d: %v", tg, err)
	}
	sub, err := e.c.Sub(ctx, u.ID)
	if err != nil {
		t.Fatalf("подписка абонента %d: %v", tg, err)
	}
	return u, sub
}

func (e *env) notesTo(userID int64, key string) int {
	n := 0
	for _, x := range e.notes.ToUsers {
		if x.UserID == userID && x.Key == key {
			n++
		}
	}
	return n
}

// Новый человек: подписка с сайта целиком в боте, у абонента в приложении не меняется ничего, кроме Telegram ID.
func TestExtPullNewKeepsEverything(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}

	n, err := e.c.ExtPull(ctx)
	if err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	u, sub := e.userSub(t, 2001)
	if !sub.Imported || sub.Trial || sub.PanelUUID != "r1" || !sub.ExpiresAt.Equal(en.ExpireAt) || sub.Status != core.SubActive {
		t.Fatalf("подписка: %+v", sub)
	}
	if !strings.HasPrefix(sub.SubURL, "https://sub.test/r1/") {
		t.Fatalf("ссылка не из панели: %q", sub.SubURL)
	}
	if sub.Own.Username != "kv_site_1" || sub.Own.TrafficBytes != 50*gb || sub.Own.Devices != 0 || sub.Own.Reset != "MONTH" || len(sub.Own.Squads) != 0 {
		t.Fatalf("лимиты: %+v", sub.Own)
	}
	if !u.TrialUsed {
		t.Fatal("человеку с подпиской с сайта оставили пробный период")
	}
	if got := site.movedIDs(); !slices.Equal(got, []int64{11}) {
		t.Fatalf("сайту сказали о переезде: %v", got)
	}
	e.process(t)
	if e.notesTo(u.ID, "notify.ext_moved") != 1 {
		t.Fatalf("уведомление о переезде: %+v", e.notes.ToUsers)
	}
	if e.notes.ToUsers[0].Vars["until"] != en.ExpireAt.Format("02.01.2006") {
		t.Fatalf("срок в уведомлении: %+v", e.notes.ToUsers[0].Vars)
	}

	// Сверка с панелью: имя, срок, трафик, устройства и сквады пользователя сайта остаются как были. Лимит
	// устройств, который в панели свой (здесь 7), бот не трогает.
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.ExpireAt, p.Devices = p.ExpireAt.AddDate(0, 1, 0), 7 })
	if _, err := e.c.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	p, ok := e.panel.User("kv_site_1")
	if !ok {
		t.Fatal("пользователь сайта переименован в панели")
	}
	if p.Ref != "r1" || !p.ExpireAt.Equal(en.ExpireAt) || p.TrafficBytes != 50*gb || p.Devices != 7 || p.Reset != "MONTH" ||
		!slices.Equal(p.Squads, []string{"vless-sq"}) || !p.Enabled || p.TgID != 2001 {
		t.Fatalf("панель после сверки: %+v", p)
	}

	// Второй круг: сайт подписку больше не отдаёт, ничего не происходит.
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("второй круг: %d %v", n, err)
	}
	if e.notesTo(u.ID, "notify.ext_moved") != 1 {
		t.Fatal("второе уведомление о переезде")
	}
}

// ext.traffic_hidden: абонент видит подписку с сайта без лимита трафика, а в панели лимит с сайта остаётся.
func TestImportedShown(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		hidden  string
		traffic int64
	}{{"false", 50 * gb}, {"true", 0}} {
		e, site := extEnv(t)
		e.reg(t, 2001)
		site.list = []core.ExtVless{offer(11, 2001, e.cabinetUser("r1", "kv_site_1"))}
		if _, err := e.c.ExtPull(ctx); err != nil {
			t.Fatal(err)
		}
		if err := e.cfg.Set("ext.traffic_hidden", c.hidden); err != nil {
			t.Fatal(err)
		}
		_, sub := e.userSub(t, 2001)
		if traffic, devices := e.c.ImportedShown(sub); traffic != c.traffic || devices != 0 {
			t.Fatalf("скрыт %s: абонент видит %d байт и %d устройств", c.hidden, traffic, devices)
		}
		e.process(t)
		if p, _ := e.panel.User("kv_site_1"); p.TrafficBytes != 50*gb {
			t.Fatalf("скрыт %s: лимит в панели %d", c.hidden, p.TrafficBytes)
		}
	}
}

// Абонент бота на пробном: подписка с сайта встаёт на место пробной, номер подписки прежний.
func TestExtPullReplacesTrial(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	trial, err := e.c.Trial(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.process(t)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	_, sub := e.userSub(t, 1001)
	if sub.ID != trial.ID || sub.Trial || !sub.Imported || sub.PanelUUID != "r1" || !sub.ExpiresAt.Equal(en.ExpireAt) {
		t.Fatalf("пробная не заменена: %+v", sub)
	}
}

// Подписка бота закончилась: её место занимает подписка с сайта.
func TestExtPullReplacesExpired(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	old := e.bought(t)
	e.clock.Add(old.ExpiresAt.Sub(e.clock.Now()) + time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	en := e.cabinetUser("r1", "kv_site_1")
	en.ExpireAt = e.clock.Now().AddDate(0, 1, 0)
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.ExpireAt = en.ExpireAt })
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	_, sub := e.userSub(t, 1001)
	if sub.ID != old.ID || !sub.Imported || sub.TariffID != 0 || sub.PanelUUID != "r1" || sub.Status != core.SubActive {
		t.Fatalf("закончившаяся не заменена: %+v", sub)
	}
}

// Живая платная подписка бота не трогается, подписка остаётся на сайте, сайту ничего не говорим.
func TestExtPullKeepsLivePaid(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	old := e.bought(t)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	_, sub := e.userSub(t, 1001)
	if sub.ID != old.ID || sub.Imported || sub.PanelUUID != old.PanelUUID || !sub.ExpiresAt.Equal(old.ExpiresAt) {
		t.Fatalf("платная подписка изменилась: %+v", sub)
	}
	if len(site.movedIDs()) != 0 {
		t.Fatal("сайту сказали о переезде, которого не было")
	}
}

// Закончившаяся подписка с оплаченной сменой тарифа: деньги абонента не теряем, подписка остаётся на сайте.
func TestExtPullKeepsPendingTariff(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	old := e.bought(t)
	old.Status, old.ExpiresAt, old.NextTariffID = core.SubExpired, t0.Add(-time.Hour), old.TariffID
	e.st.SetSub(old)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	_, sub := e.userSub(t, 1001)
	if sub.Imported || sub.NextTariffID != old.TariffID {
		t.Fatalf("подписка со сменой тарифа заменена: %+v", sub)
	}
	if len(site.movedIDs()) != 0 {
		t.Fatal("сайту сказали о переезде, которого не было")
	}
}

// Сайт не принял отметку: подписка в боте уже есть, следующий круг только говорит сайту, без второй подписки
// и второго уведомления.
func TestExtPullRetriesMoved(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	site.movedErr = errors.New("сайт лежит")
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("первый круг: %d %v", n, err)
	}
	u, first := e.userSub(t, 2001)
	site.movedErr = nil
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("второй круг: %d %v", n, err)
	}
	if got := site.movedIDs(); !slices.Equal(got, []int64{11}) {
		t.Fatalf("сайту сказали о переезде: %v", got)
	}
	_, sub := e.userSub(t, 2001)
	if sub.ID != first.ID || !sub.ExpiresAt.Equal(first.ExpiresAt) {
		t.Fatalf("повтор изменил подписку: %+v -> %+v", first, sub)
	}
	e.process(t)
	if e.notesTo(u.ID, "notify.ext_moved") != 1 {
		t.Fatalf("уведомлений о переезде: %d", e.notesTo(u.ID, "notify.ext_moved"))
	}
}

// Пользователь панели уже у другого абонента бота: чужую подписку не забираем.
func TestExtPullTakenByOther(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	en := e.listed("r1", "kv_site_1", 1001, 0)
	if _, err := e.c.ImportPanel(ctx, core.AsActor(owner), true); err != nil {
		t.Fatal(err)
	}
	e.reg(t, 2002)
	site.list = []core.ExtVless{offer(11, 2002, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	e.noSub(t, 2002)
	if len(site.movedIDs()) != 0 {
		t.Fatal("сайту сказали о переезде чужой подписки")
	}
	if _, sub := e.userSub(t, 1001); sub.PanelUUID != "r1" {
		t.Fatalf("подписка владельца изменилась: %+v", sub)
	}
}

// Отключённый в панели, нет в панели, другое имя в панели, срок разошёлся больше чем на 2 минуты: подписка ждёт,
// бот ничего не пишет.
func TestExtPullSkipsUnsafe(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	e.reg(t, 2001, 2002, 2003, 2004, 2005, 2006)
	off := e.cabinetUser("off", "kv_off")
	e.panel.Edit("kv_off", func(p *core.PanelUser) { p.Enabled = false })
	skew := e.cabinetUser("skew", "kv_skew")
	bad := offer(13, 2003, skew)
	bad.ExpiresAt = skew.ExpireAt.Add(3 * time.Minute)
	// номер с сайта указывает на другого человека в панели, срок у него тот же
	swapped := e.cabinetUser("swap", "kv_other")
	wrong := offer(16, 2005, swapped)
	wrong.Username = "kv_mine"
	noName := offer(17, 2006, swapped)
	noName.Username = ""
	site.list = []core.ExtVless{
		wrong, noName,
		offer(11, 2001, off),
		{SiteID: 12, TgID: 2002, Ref: "gone", Username: "kv_gone", ExpiresAt: t0.AddDate(0, 1, 0)},
		bad,
		{SiteID: 14, TgID: 0, Ref: "skew", ExpiresAt: skew.ExpireAt},
	}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	for _, tg := range []int64{2001, 2002, 2003, 2004, 2005, 2006} {
		e.noSub(t, tg)
	}
	if len(site.movedIDs()) != 0 || len(e.st.Tasks()) != 0 {
		t.Fatal("пропущенные подписки оставили след")
	}

	// Расхождение в пределах 2 минут (часы сайта и панели) переезду не мешает.
	ok := offer(15, 2004, skew)
	ok.ExpiresAt = skew.ExpireAt.Add(-90 * time.Second)
	site.list = []core.ExtVless{ok}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("малое расхождение: %d %v", n, err)
	}
	if _, sub := e.userSub(t, 2004); !sub.ExpiresAt.Equal(skew.ExpireAt) {
		t.Fatalf("срок не из панели: %v", sub.ExpiresAt)
	}
}

// Лежит сайт или панель: задача отдаёт ошибку, в базе ничего.
func TestExtPullDown(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	site.err = errors.New("502")
	if _, err := e.c.ExtPull(ctx); err == nil {
		t.Fatal("лежащий сайт не дал ошибки")
	}
	site.err = nil
	e.panel.SetDown(true)
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("лежащая панель: %d %v", n, err)
	}
	e.noSub(t, 2001)
	e.panel.SetDown(false)
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("после подъёма: %d %v", n, err)
	}
}

// Связь не настроена: сайт не спрашиваем вовсе.
func TestExtOff(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	site.off = true
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд без связи: %d %v", n, err)
	}
	if _, moved, err := e.c.ExtPullUser(ctx, e.user); moved || err != nil {
		t.Fatalf("вход без связи: %v %v", moved, err)
	}
	if items, url := e.c.ExtOthers(ctx, e.user.ID); items != nil || url != "" {
		t.Fatal("услуги без связи")
	}
	if site.asks != 0 || site.others != 0 {
		t.Fatal("сайт спросили без связи")
	}
	// И без сайта в зависимостях.
	if n, err := newEnv(t).c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("без сайта: %d %v", n, err)
	}
}

// Вход в бота: подписка переезжает сразу, без уведомления (абонент и так видит экран), сайт спрашиваем
// не чаще раза в 10 минут, чужая подписка из ответа сайта не берётся.
func TestExtPullUser(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	u, err := e.c.Register(ctx, 2001, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	m, moved, err := e.c.ExtPullUser(ctx, u)
	if err != nil || !moved || m.Sub.PanelUUID != "r1" || !m.Sub.ExpiresAt.Equal(en.ExpireAt) || m.Gift != 0 {
		t.Fatalf("вход: %+v %v %v", m, moved, err)
	}
	if e.st.Pending(core.KindNotifyUser) != 0 {
		t.Fatal("уведомление при входе: абонент и так видит экран")
	}
	if _, moved, _ := e.c.ExtPullUser(ctx, u); moved || site.asks != 1 {
		t.Fatalf("сайт спросили снова через минуту: %d", site.asks)
	}
	e.clock.Add(11 * time.Minute)
	if _, moved, _ := e.c.ExtPullUser(ctx, u); moved || site.asks != 2 {
		t.Fatalf("через 11 минут: moved %v, вопросов %d", moved, site.asks)
	}
}

func TestExtPullUserIgnoresForeign(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	en := e.cabinetUser("r1", "kv_site_1")
	foreign := &foreignSite{fakeSite: site, v: offer(11, 2002, en)}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Ext: foreign})
	if _, moved, err := e.c.ExtPullUser(ctx, e.user); moved || err != nil {
		t.Fatalf("чужая подписка: %v %v", moved, err)
	}
	if _, err := e.c.UserByTg(ctx, 2002); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("переехала чужая подписка")
	}
}

// foreignSite отвечает на вопрос об одном абоненте подпиской другого.
type foreignSite struct {
	*fakeSite
	v core.ExtVless
}

func (s *foreignSite) Vless(context.Context, int64) ([]core.ExtVless, error) {
	return []core.ExtVless{s.v}, nil
}

// Сайт не ответил при входе: вход идёт как обычно.
func TestExtPullUserSiteDown(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	site.err = errors.New("timeout")
	if m, moved, err := e.c.ExtPullUser(ctx, e.user); moved || err != nil || m.Sub.ID != 0 {
		t.Fatalf("лежащий сайт: %+v %v %v", m, moved, err)
	}
}

func (e *env) extKey(t *testing.T) {
	t.Helper()
	if err := e.cfg.SetSecret("ext.key", "kl_test_key_0123456789abcdef"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("ext.ip", "203.0.113.7"); err != nil {
		t.Fatal(err)
	}
}

func TestExtAuth(t *testing.T) {
	e, _ := extEnv(t)
	if e.c.ExtAuth("kl_test_key_0123456789abcdef", "203.0.113.7") {
		t.Fatal("пустили без настроенного ключа")
	}
	e.extKey(t)
	cases := []struct {
		key, ip string
		ok      bool
	}{
		{"kl_test_key_0123456789abcdef", "203.0.113.7", true},
		{"kl_test_key_0123456789abcdee", "203.0.113.7", false},
		{"kl_test_key_0123456789abcdef", "203.0.113.8", false},
		{"", "203.0.113.7", false},
		{"kl_test_key_0123456789abcdef", "", false},
		{"kl_test_key_0123456789abcdef ", "203.0.113.7", false},
	}
	for _, c := range cases {
		if got := e.c.ExtAuth(c.key, c.ip); got != c.ok {
			t.Fatalf("ключ %q адрес %q: %v", c.key, c.ip, got)
		}
	}
}

// Код продления на сайте у переехавшего абонента: дни добавляются один раз на один код.
func TestExtGrant(t *testing.T) {
	ctx := context.Background()
	e, _ := extEnv(t)
	old := e.bought(t)
	e.st.DropTasks()
	sub, err := e.c.ExtGrant(ctx, 1001, 30, "code:77")
	if err != nil || !sub.ExpiresAt.Equal(old.ExpiresAt.AddDate(0, 0, 30)) {
		t.Fatalf("продление: %+v %v", sub, err)
	}
	if e.syncTasks() != 1 {
		t.Fatalf("задач синхронизации: %d", e.syncTasks())
	}
	again, err := e.c.ExtGrant(ctx, 1001, 30, "code:77")
	if err != nil || !again.ExpiresAt.Equal(sub.ExpiresAt) {
		t.Fatalf("повтор того же кода: %+v %v", again, err)
	}
	if e.syncTasks() != 1 {
		t.Fatal("повтор поставил вторую синхронизацию")
	}
	next, err := e.c.ExtGrant(ctx, 1001, 7, "code:78")
	if err != nil || !next.ExpiresAt.Equal(sub.ExpiresAt.AddDate(0, 0, 7)) {
		t.Fatalf("второй код: %+v %v", next, err)
	}
	e.process(t)
	if e.notesTo(e.user.ID, "notify.ext_days") != 2 {
		t.Fatalf("уведомлений о продлении: %+v", e.notes.ToUsers)
	}
	p, _ := e.panel.User("u1001")
	if !p.ExpireAt.Equal(next.ExpiresAt) || !p.Enabled {
		t.Fatalf("панель после продления: %+v", p)
	}
}

// Код продления на закончившуюся переехавшую подписку включает её снова с сегодняшнего дня.
func TestExtGrantRevivesExpired(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	e.clock.Add(en.ExpireAt.Sub(e.clock.Now()) + 24*time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if p, _ := e.panel.User("kv_site_1"); p.Enabled {
		t.Fatal("закончившаяся подписка осталась включённой в панели")
	}
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.Devices = 7 })
	sub, err := e.c.ExtGrant(ctx, 1001, 30, "code:1")
	if err != nil || sub.Status != core.SubActive || !sub.ExpiresAt.Equal(e.clock.Now().AddDate(0, 0, 30)) {
		t.Fatalf("продление закончившейся: %+v %v", sub, err)
	}
	e.process(t)
	p, _ := e.panel.User("kv_site_1")
	if !p.Enabled || !p.ExpireAt.Equal(sub.ExpiresAt) || !slices.Equal(p.Squads, []string{"vless-sq"}) || p.TrafficBytes != 50*gb || p.Devices != 7 {
		t.Fatalf("панель после продления: %+v", p)
	}
}

// Сайт не дождался ответа и отдал тот же ключ второму человеку: дни уже у первого, второму отказ.
func TestExtGrantRefOncePerSite(t *testing.T) {
	ctx := context.Background()
	e, _ := extEnv(t)
	e.bought(t)
	other := newEnvUser(t, e, 2002)
	tr := e.tariff(t, "Второй", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(1), other, 1000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, other, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExtGrant(ctx, 1001, 30, "code:5"); err != nil {
		t.Fatal(err)
	}
	before, _ := e.c.Sub(ctx, other)
	if _, err := e.c.ExtGrant(ctx, 2002, 30, "code:5"); !errors.Is(err, core.ErrPromoUsed) {
		t.Fatalf("тот же код второму: %v", err)
	}
	if after, _ := e.c.Sub(ctx, other); !after.ExpiresAt.Equal(before.ExpiresAt) {
		t.Fatal("второй получил дни по чужому коду")
	}
	if _, err := e.c.ExtGrant(ctx, 1001, 30, "code:5"); err != nil {
		t.Fatalf("повтор первым: %v", err)
	}
}

func TestExtGrantRejects(t *testing.T) {
	ctx := context.Background()
	e, _ := extEnv(t)
	if _, err := e.c.ExtGrant(ctx, 9999, 30, "code:1"); !errors.Is(err, core.ErrNoSub) {
		t.Fatalf("незнакомый абонент: %v", err)
	}
	if _, err := e.c.ExtGrant(ctx, 1001, 30, "code:1"); !errors.Is(err, core.ErrNoSub) {
		t.Fatalf("абонент без подписки: %v", err)
	}
	e.bought(t)
	for _, c := range []struct {
		tg   int64
		days int
		ref  string
	}{
		{0, 30, "code:1"}, {1001, 0, "code:1"}, {1001, 366, "code:1"}, {1001, 30, ""},
		{1001, 30, strings.Repeat("x", 65)}, {1001, 30, "code:\xff"},
	} {
		if _, err := e.c.ExtGrant(ctx, c.tg, c.days, c.ref); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("%+v: %v", c, err)
		}
	}
}

// Услуги на сайте: только живые, ответ живёт 5 минут, лежащий сайт не держит кабинет минуту.
func TestExtOthers(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	site.items = []core.ExtItem{
		{Title: "AWG Германия", ExpiresAt: t0.AddDate(0, 1, 0)},
		{Title: "AWG старый", ExpiresAt: t0.Add(-time.Hour)},
	}
	items, url := e.c.ExtOthers(ctx, e.user.ID)
	if len(items) != 1 || items[0].Title != "AWG Германия" || url != "https://site.example" {
		t.Fatalf("услуги: %+v %q", items, url)
	}
	e.c.ExtOthers(ctx, e.user.ID)
	if site.others != 1 {
		t.Fatalf("сайт спросили до конца 5 минут: %d", site.others)
	}
	e.clock.Add(6 * time.Minute)
	site.err = errors.New("502")
	items, _ = e.c.ExtOthers(ctx, e.user.ID)
	if len(items) != 1 || site.others != 2 {
		t.Fatalf("сайт лежит: %+v, вопросов %d", items, site.others)
	}
	e.clock.Add(30 * time.Second)
	e.c.ExtOthers(ctx, e.user.ID)
	if site.others != 2 {
		t.Fatal("лежащий сайт спросили раньше минуты")
	}
	site.err = nil
	e.clock.Add(time.Minute)
	if items, _ := e.c.ExtOthers(ctx, e.user.ID); len(items) != 1 || site.others != 3 {
		t.Fatalf("после паузы: %+v, вопросов %d", items, site.others)
	}
	if items, _ := e.c.ExtOthers(ctx, 424242); items != nil {
		t.Fatal("услуги незнакомого абонента")
	}
}

// Свой лимит устройств в панели переезжает снимком и пишется как был.
func TestExtPullKeepsOwnDeviceLimit(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.Devices = 3 })
	site.list = []core.ExtVless{offer(11, 2001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	if _, sub := e.userSub(t, 2001); sub.Own.Devices != 3 {
		t.Fatalf("снимок устройств: %+v", sub.Own)
	}
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.Devices = 9 })
	if _, err := e.c.ExtGrant(ctx, 2001, 5, "code:1"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if p, _ := e.panel.User("kv_site_1"); p.Devices != 3 {
		t.Fatalf("лимит устройств после продления: %d", p.Devices)
	}
}

// Кого в боте нет, задача не переносит: бот не может написать первым, подпиской пока занимается сайт. Человек
// открыл бота: подписка переезжает при входе.
func TestExtPullWaitsForStart(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд без бота: %d %v", n, err)
	}
	if _, err := e.c.UserByTg(ctx, 2001); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("задача завела абонента: %v", err)
	}
	if len(site.movedIDs()) != 0 || e.panel.Calls != 0 {
		t.Fatal("задача трогала сайт или панель ради человека без бота")
	}
	u, err := e.c.Register(ctx, 2001, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if m, moved, err := e.c.ExtPullUser(ctx, u); err != nil || !moved || m.Sub.PanelUUID != "r1" {
		t.Fatalf("вход: %+v %v %v", m, moved, err)
	}
	if got := site.movedIDs(); !slices.Equal(got, []int64{11}) {
		t.Fatalf("сайту сказали: %v", got)
	}
}
