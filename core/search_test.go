package core_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
)

// searchLine это найденное строкой по видам: ники, номера платежей, коды промокодов, коды кампаний.
func searchLine(r core.SearchResult) string {
	var users, pays, promos, camps []string
	for _, u := range r.Users {
		users = append(users, u.User.Username+"/"+u.Status)
	}
	for _, p := range r.Payments {
		pays = append(pays, fmt.Sprint(p.Payment.ID))
	}
	for _, p := range r.Promos {
		promos = append(promos, p.Code)
	}
	for _, c := range r.Campaigns {
		camps = append(camps, c.Code)
	}
	j := func(s []string) string { return strings.Join(s, ",") }
	return "абоненты=" + j(users) + " платежи=" + j(pays) + " промокоды=" + j(promos) + " кампании=" + j(camps)
}

// searchEnv заводит абонентов, платёж, промокоды и кампании для поиска и отдаёт номер платежа.
func searchEnv(t *testing.T) (*consoleEnv, int64) {
	t.Helper()
	ctx := context.Background()
	e := newConsoleEnv(t)
	for _, name := range []string{"ivan_petrov", "Ivanov", "maria"} {
		if _, err := e.c.Register(ctx, int64(2000+len(name)), name, "ru"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	p := e.pending(t, 2011, 25000) // ivan_petrov
	for _, code := range []string{"SPRING25", "SPRING_X"} {
		if _, err := e.c.SavePromo(ctx, core.AsActor(owner), core.Promo{Code: code, Kind: core.PromoDays, Value: 7, MaxUses: 1}); err != nil {
			t.Fatal(err)
		}
	}
	for code, name := range map[string]string{"blog": "Канал «Техно»", "video": "Видео обзоры"} {
		if _, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: code, Name: name, Active: true}); err != nil {
			t.Fatal(err)
		}
	}
	return e, p.ID
}

// Поиск по всему: разбор запроса, виды по правам, точный ник первым, не больше 8 в виде, журнал не пишется.
func TestAdminSearch(t *testing.T) {
	ctx := context.Background()
	e, payID := searchEnv(t)
	e.addHelper(t, 50, core.PermUsers)
	e.addHelper(t, 51, core.HelperPerms...)
	e.addHelper(t, 52, core.PermPromo, core.PermBroadcast)
	pay := fmt.Sprint(payID)
	cases := []struct {
		name  string
		actor int64
		q     string
		want  string
	}{
		{"ник: точный первым", owner, "@ivan", "абоненты=ivan/trial,Ivanov/none,ivan_petrov/none платежи= промокоды= кампании="},
		{"ник без учёта регистра", owner, " @IVANO ", "абоненты=Ivanov/none платежи= промокоды= кампании="},
		{"номер платежа", owner, "#" + pay, "абоненты= платежи=" + pay + " промокоды= кампании="},
		{"число: Telegram ID и номер платежа", owner, "2011", "абоненты=ivan_petrov/none платежи= промокоды= кампании="},
		{"код промокода: точный первым", owner, "spring25", "абоненты= платежи= промокоды=SPRING25 кампании="},
		{"начало кода промокода, знак _ как есть", owner, "spring_", "абоненты= платежи= промокоды=SPRING_X кампании="},
		{"начало кода, новые первыми", owner, "SPR", "абоненты= платежи= промокоды=SPRING_X,SPRING25 кампании="},
		{"слово названия кампании", owner, "техно", "абоненты= платежи= промокоды= кампании=blog"},
		{"начало названия кириллицей", owner, "ВИД", "абоненты= платежи= промокоды= кампании=video"},
		{"код кампании", owner, "BLO", "абоненты= платежи= промокоды= кампании=blog"},
		{"середина слова не ищется", owner, "ехно", "абоненты= платежи= промокоды= кампании="},
		{"помощник с правом абонентов", 50, "#" + pay, "абоненты= платежи= промокоды= кампании="},
		{"помощник с правом абонентов ищет код", 50, "spr", "абоненты= платежи= промокоды= кампании="},
		{"помощник со всеми правами", 51, "#" + pay, "абоненты= платежи=" + pay + " промокоды= кампании="},
		{"помощник с промокодами", 52, "spr", "абоненты= платежи= промокоды=SPRING_X,SPRING25 кампании="},
		{"помощник с промокодами ищет ник", 52, "@ivan", "абоненты= платежи= промокоды= кампании="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(e.st.Audit())
			r, err := e.c.AdminSearch(ctx, core.AsActor(tc.actor), tc.q)
			if err != nil {
				t.Fatal(err)
			}
			if got := searchLine(r); got != tc.want {
				t.Errorf("%q:\n%s\nждали:\n%s", tc.q, got, tc.want)
			}
			if n := len(e.st.Audit()) - before; n != 0 {
				t.Errorf("поиск записал журнал: %d", n)
			}
		})
	}
	// Число без знака ищет и платёж с таким номером.
	r, err := e.c.AdminSearch(ctx, core.AsActor(owner), pay)
	if err != nil || len(r.Payments) != 1 || r.Payments[0].Payment.ID != payID || r.Payments[0].Username != "ivan_petrov" ||
		r.Payments[0].GatewayTitle != "Перевод по реквизитам" || !r.Payments[0].CanConfirm {
		t.Errorf("число как номер платежа: %+v (%v)", r.Payments, err)
	}
}

// Не больше 8 в виде.
func TestAdminSearchLimit(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	for i := range 12 {
		if _, err := e.c.Register(ctx, int64(7000+i), fmt.Sprintf("bulk%02d", i), "ru"); err != nil {
			t.Fatal(err)
		}
	}
	r, err := e.c.AdminSearch(ctx, core.AsActor(owner), "bulk")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Users) != 8 || r.Users[0].User.Username != "bulk11" {
		t.Errorf("ждали 8 новых первыми: %s", searchLine(r))
	}
}

// Запрос пустой, длиннее 64 знаков или не того вида отклоняется с кодом ошибки, к базе запроса нет.
func TestAdminSearchBadQuery(t *testing.T) {
	ctx := context.Background()
	f := &fault{}
	e := newConsoleEnv(t)
	c := core.New(core.Deps{Store: faultStore{Inspect: e.st, f: f}, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	cases := []struct {
		q    string
		want error
	}{
		{"", core.ErrInvalid},
		{"   ", core.ErrInvalid},
		{"@", core.ErrInvalid},
		{"@  ", core.ErrInvalid},
		{"#", core.ErrInvalid},
		{"#abc", core.ErrInvalid},
		{"#0", core.ErrInvalid},
		{"#99999999999999999999", core.ErrInvalid},
		{"ab\xff", core.ErrInvalid},
		{strings.Repeat("я", 65), core.ErrTooLong},
	}
	for _, tc := range cases {
		f.arm(0)
		if _, err := c.AdminSearch(ctx, core.AsActor(owner), tc.q); !errors.Is(err, tc.want) {
			t.Errorf("%q: %v, ждали %v", tc.q, err, tc.want)
		}
		if n := f.calls(); n != 0 {
			t.Errorf("%q: к хранилищу %d запросов", tc.q, n)
		}
	}
	f.arm(0)
	if _, err := c.AdminSearch(ctx, core.AsActor(owner), strings.Repeat("я", 64)); err != nil || f.calls() == 0 {
		t.Errorf("64 знака: %v, запросов %d", err, f.calls())
	}
}

// Разбор запроса не падает на любом вводе, принятый запрос всегда от 1 до 64 знаков, вид запроса согласован с ним.
func FuzzParseSearch(f *testing.F) {
	for _, s := range []string{"@ivan", "#48213", "48213", "ан", "", " ", "@", "#", "#-1", "SPRING_25", strings.Repeat("x", 65), "a\xffb", "@ #1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		q, err := core.ParseSearch(s)
		if err != nil {
			if !errors.Is(err, core.ErrInvalid) && !errors.Is(err, core.ErrTooLong) {
				t.Fatalf("%q: ошибка без кода: %v", s, err)
			}
			return
		}
		trimmed := strings.TrimSpace(s)
		if n := utf8.RuneCountInString(trimmed); n < 1 || n > 64 || q.Text == "" || !strings.Contains(trimmed, q.Text) {
			t.Fatalf("%q: принят %+v", s, q)
		}
		switch {
		case q.Nick && (q.Payment || q.ID != 0 || trimmed[0] != '@'):
			t.Fatalf("%q: ник %+v", s, q)
		case q.Payment && (q.ID <= 0 || trimmed[0] != '#'):
			t.Fatalf("%q: платёж %+v", s, q)
		case q.ID < 0:
			t.Fatalf("%q: номер %+v", s, q)
		case q.ID > 0:
			if n, err := strconv.ParseInt(q.Text, 10, 64); err != nil || n != q.ID {
				t.Fatalf("%q: номер %+v", s, q)
			}
		}
	})
}
