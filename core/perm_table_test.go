package core_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/texts"
)

// permFix это ядро со всем, что нужно функциям админа, и объектами, над которыми они действуют.
type permFix struct {
	*env
	c        *core.Core
	tx       *texts.Texts
	sender   *coretest.Sender
	exported int // сколько раз выполнилось внешнее действие export после «Да»
	tariff   core.Tariff
	payment  int64
	bc       int64
	promo    int64
	campaign int64
	session  string // сессия владельца
	chatCode string // код привязки группы
	icon     []byte
	design   []byte // архив своего дизайна, уже загруженный владельцем
	withdraw int64  // открытая заявка абонента на вывод денег за друзей
	readKey  int64  // ключ чтения permKey с адреса keyIP
}

// permKey это ключ чтения таблицы прав. Не настоящий: заведён прямо в хранилище по хэшу.
const permKey = "wk_permtable0000000000000000000000000000000000"

func newPermFix(t *testing.T) *permFix {
	t.Helper()
	ctx := context.Background()
	f := &permFix{env: newEnv(t), tx: coretest.NewTexts(t), sender: &coretest.Sender{}}
	for k, v := range map[string]string{"summary.tz": "UTC", "manual.enabled": "true", "manual.details": "Карта 0000"} {
		if err := f.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	f.c = core.New(core.Deps{Store: f.st, Clock: f.clock, Config: f.cfg, Panel: f.panel, Notifier: f.notes, OwnerID: owner,
		Texts: f.tx, Telegram: &fakeTG{}, Photos: &fakePhotos{}, Profile: newFakeProfile(), Sender: f.sender, Gateways: []core.Gateway{manual.New(f.cfg)}})
	f.c.OnApproved("export", core.PermStats, func(context.Context, []byte) error { f.exported++; return nil })
	var err error
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	f.tariff, err = f.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Месяц", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}, Squads: []string{"a"}})
	must(err)
	_, err = f.c.AdminAdjust(ctx, core.AsActor(owner), f.user.ID, 10000, "тест")
	must(err)
	_, err = f.c.Buy(ctx, f.user.ID, f.tariff.ID, 30)
	must(err)
	f.process(t)
	p, _, err := f.c.CreatePayment(ctx, f.user.ID, "manual", 50000)
	must(err)
	f.payment = p.ID
	b, err := f.c.CreateBroadcast(ctx, core.AsActor(owner), core.Broadcast{Segment: core.SegAll, Text: "<b>Привет</b>"})
	must(err)
	f.bc = b.ID
	pr, err := f.c.SavePromo(ctx, core.AsActor(owner), core.Promo{Code: "SPRING", Kind: core.PromoDays, Value: 7, MaxUses: 1})
	must(err)
	f.promo = pr.ID
	cm, err := f.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: "blog", Name: "Блог", Active: true})
	must(err)
	f.campaign = cm.ID
	now := f.clock.Now()
	must(f.st.Tx(ctx, func(tx core.Tx) error {
		return tx.CreateSession([]byte("owner-session-hash-0123456789abcd"), core.Session{ID: "owner-s1", AdminTg: owner, IP: info,
			CreatedAt: now, ExpiresAt: now.Add(time.Hour), SeenAt: now})
	}))
	list, err := f.c.Sessions(ctx, core.AsActor(owner))
	must(err)
	if len(list) != 1 {
		t.Fatalf("сессия владельца не записана: %+v", list)
	}
	f.session = list[0].ID
	f.chatCode, err = f.c.NewChatCode(ctx, core.AsActor(owner))
	must(err)
	f.icon = permIcon(t)
	f.design = designZip("index.html", designPage)
	_, err = f.c.UploadDesign(ctx, core.AsActor(owner), f.design)
	must(err)
	must(f.c.LinkSupport(ctx, supportChat, supportMsg, f.user.ID))
	must(f.st.Tx(ctx, func(tx core.Tx) error {
		f.withdraw, err = tx.CreateWithdrawal(core.Withdrawal{UserID: f.user.ID, Amount: 500, Details: "Карта 0000 0000 0000 1234",
			CreatedAt: now})
		if err != nil {
			return err
		}
		sum := sha256.Sum256([]byte(permKey))
		f.readKey, err = tx.CreateReadKey(sum[:], core.ReadKey{Name: "Север", IP: keyIP, CreatedAt: now})
		return err
	}))
	return f
}

// keyReads это функции админа, которые открыты ключу чтения: чтение с правом stats или users.
var keyReads = map[string]bool{"FindUsers": true, "UserCard": true, "Campaigns": true, "CampaignReport": true,
	"RefLeaders": true, "Stats": true, "Overview": true, "Payments": true, "Require": true}

// keyActor отдаёт Actor ключа чтения таблицы прав. Первый вход пишет время запроса: звать до снимка состояния.
func (f *permFix) keyActor(t *testing.T) core.Actor {
	t.Helper()
	a, _, err := f.c.ReadKeyActor(context.Background(), permKey, keyIP)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// checkKey проверяет функцию админа под ключом чтения: из keyReads проходит, остальные ErrForbidden с записью
// denied:* с номером ключа (тихие функции без записи) и без изменений.
func (f *permFix) checkKey(ctx context.Context, t *testing.T, name string, pc permCase, key core.Actor) {
	t.Helper()
	n := len(f.st.Audit())
	err := pc.call(ctx, f, key)
	if keyReads[name] {
		if refused(err) {
			t.Errorf("ключ чтения: отказ в чтении: %v", err)
		}
		return
	}
	if !errors.Is(err, core.ErrForbidden) {
		t.Errorf("ключ чтения: ждали ErrForbidden, получили %v", err)
	}
	log := f.st.Audit()[n:]
	if pc.quiet == "" && (len(log) != 1 || !strings.HasPrefix(log[0].Action, "denied:") || log[0].Target != "read_key:"+itoa(int(f.readKey))) {
		t.Errorf("ключ чтения: отказ в журнале %+v", log)
	}
}

// permIcon это иконка кабинета для таблицы прав. Она одна на все тесты: картинка собирается долго, а тесты сбоев
// собирают окружение прав сотни раз.
func permIcon(t *testing.T) []byte {
	permIconOnce.Do(func() { permIconPNG = pngOf(t, 512, 512, false) })
	return permIconPNG
}

var (
	permIconOnce sync.Once
	permIconPNG  []byte
)

// supportChat и supportMsg это сообщение абонента в группе поддержки, на которое отвечает админ.
const supportChat, supportMsg = -5, 77

// helperAs заводит помощника с правами прямо в хранилище; off отключает его.
func (f *permFix) helperAs(t *testing.T, tg int64, perms []core.Perm, off bool) {
	t.Helper()
	a := core.Admin{TgID: tg, PassHash: "x", Perms: perms, CreatedAt: f.clock.Now()}
	if off {
		a.DisabledAt = f.clock.Now()
	}
	if err := f.st.Tx(context.Background(), func(tx core.Tx) error { return tx.SaveAdmin(a) }); err != nil {
		t.Fatal(err)
	}
}

// state это всё, что функция админа могла бы поменять: хранилище (кроме журнала и тревог), настройки, тексты,
// вызовы панели и сообщения рассылки.
func (f *permFix) state() string {
	var b strings.Builder
	b.WriteString(f.st.Fingerprint())
	for _, d := range settings.Registry() {
		v, changed := f.cfg.Current(d.Key)
		b.WriteString("\n" + d.Key + "=" + v)
		if changed {
			b.WriteString(" (своё)")
		}
	}
	for _, d := range texts.Defs() {
		for _, lang := range f.tx.Langs() {
			b.WriteString("\n" + d.Key + "|" + lang + "=" + f.tx.Raw(d.Key, lang))
		}
	}
	b.WriteString("\npanel=" + itoa(f.panel.Calls) + " sent=" + itoa(len(f.sender.Sent)) + " export=" + itoa(f.exported))
	return b.String()
}

func (f *permFix) denials(actor int64) int {
	n := 0
	for _, a := range f.st.Audit() {
		if a.AdminTg == actor && strings.HasPrefix(a.Action, "denied:") {
			n++
		}
	}
	return n
}

func refused(err error) bool {
	return errors.Is(err, core.ErrForbidden) || errors.Is(err, core.ErrOwnerOnly)
}

// Каждая функция админа отказывает помощнику без нужного права, отключённому помощнику, абоненту и нулевому Actor:
// ErrForbidden или ErrOwnerOnly, запись denied:* в журнале, ничего не меняется. Функции только владельца
// отказывают помощнику со всеми правами. Помощник с нужными правами (или владелец) проверку права проходит:
// так видно, что аргументы вызова годные и отказ идёт именно от права.
func TestPermTable(t *testing.T) {
	names := slices.Sorted(func(yield func(string) bool) {
		for n := range permTable {
			if !yield(n) {
				return
			}
		}
	})
	for _, name := range names {
		pc := permTable[name]
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			f := newPermFix(t)
			type actor struct {
				who string
				tg  int64
			}
			var actors []actor
			ownerOnly := slices.Contains(pc.perms, core.PermOwner)
			switch {
			case ownerOnly:
				f.helperAs(t, 50, core.HelperPerms, false)
				actors = append(actors, actor{"помощник со всеми правами", 50})
			default:
				for i, p := range pc.perms {
					tg := int64(50 + i)
					f.helperAs(t, tg, slices.DeleteFunc(slices.Clone(core.HelperPerms), func(q core.Perm) bool { return q == p }), false)
					actors = append(actors, actor{"помощник без права " + string(p), tg})
				}
			}
			f.helperAs(t, 60, core.HelperPerms, true)
			actors = append(actors, actor{"отключённый помощник", 60}, actor{"абонент", f.user.TgID}, actor{"нулевой Actor", 0})
			key := f.keyActor(t)
			before := f.state()
			for _, a := range actors {
				n := f.denials(a.tg)
				err := pc.call(ctx, f, core.AsActor(a.tg))
				if !refused(err) {
					t.Errorf("%s: ждали ErrForbidden или ErrOwnerOnly, получили %v", a.who, err)
				}
				// Нулевой Actor ядро не выдаёт: это ошибка кода, а не чья-то попытка, в журнал писать некого.
				want := 1
				if a.tg == 0 {
					want = 0
				}
				if got := f.denials(a.tg) - n; (pc.quiet == "" || want == 0) && got != want {
					t.Errorf("%s: отказ записан в журнал %d раз, ждали %d (denied:*)", a.who, got, want)
				}
			}
			if after := f.state(); after != before {
				t.Errorf("отказ поменял состояние:\n%s", firstDiff(before, after))
			}
			// Чтение под ключом может спросить панель (устройства в карточке), отказ ключу не меняет ничего.
			f.checkKey(ctx, t, name, pc, key)
			if after := f.state(); !keyReads[name] && after != before {
				t.Errorf("отказ ключу чтения поменял состояние:\n%s", firstDiff(before, after))
			}
			ok := int64(owner)
			if !ownerOnly && len(pc.perms) > 0 {
				ok = 70
				f.helperAs(t, ok, pc.perms, false)
			}
			if err := pc.call(ctx, f, core.AsActor(ok)); refused(err) {
				t.Errorf("с нужными правами отказ: %v", err)
			}
		})
	}
}

// firstDiff показывает первую строку, где состояния разошлись.
func firstDiff(a, b string) string {
	la, lb := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(la), len(lb)) {
		if la[i] != lb[i] {
			const w = 400
			x, y := la[i], lb[i]
			j := 0
			for j < len(x) && j < len(y) && x[j] == y[j] {
				j++
			}
			from := max(0, j-w/2)
			return "было: …" + x[from:min(len(x), from+w)] + "\nстало: …" + y[from:min(len(y), from+w)]
		}
	}
	return "разная длина"
}

// Каждый экспортированный метод ядра записан: либо это функция админа в permTable, либо исключение в permExempt
// с причиной. Новый метод без записи роняет тест, так проверку права у новой функции админа не забыть.
func TestPermTableCoversCore(t *testing.T) {
	typ := reflect.TypeOf(&core.Core{})
	methods := map[string]bool{}
	for i := range typ.NumMethod() {
		name := typ.Method(i).Name
		methods[name] = true
		_, admin := permTable[name]
		why, exempt := permExempt[name]
		switch {
		case admin && exempt:
			t.Errorf("%s: и в таблице прав, и в исключениях", name)
		case !admin && !exempt:
			t.Errorf("%s: новая функция без записи в таблице прав: функцию админа добавь в permTable, "+
				"функцию абонента или служебную в permExempt с причиной", name)
		case exempt && strings.TrimSpace(why) == "":
			t.Errorf("%s: исключение без причины", name)
		}
	}
	var stale []string
	for name := range permTable {
		if !methods[name] {
			stale = append(stale, name)
		}
	}
	for name := range permExempt {
		if !methods[name] {
			stale = append(stale, name)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("записи о методах, которых в ядре нет: %v", stale)
	}
	t.Logf("функций админа %d, исключений %d", len(permTable), len(permExempt))
}
