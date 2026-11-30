package core_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// botUUID это UUID пользователя панели номер n для тестов переезда.
func botUUID(n int) string { return fmt.Sprintf("%08x-aaaa-4bbb-8ccc-%012x", n, n) }

// inPanel кладёт в панель пользователя бота с UUID номер n: 50 ГБ, 3 устройства, срок days дней от сейчас.
func (e *env) inPanel(n, days int, status string) core.PanelEntry {
	en := core.PanelEntry{Ref: botUUID(n), Username: fmt.Sprintf("bot_%d", n), Status: status,
		ExpireAt: e.clock.Now().AddDate(0, 0, days), CreatedAt: t0, SubURL: "https://sub.example/" + botUUID(n),
		TrafficBytes: 50 * gb, Devices: 3, Reset: "MONTH", Squads: []string{"sq-1"}}
	e.panel.AddListed(en)
	return en
}

func (e *env) importBot(t *testing.T, b core.MigBundle) core.BotImportReport {
	t.Helper()
	if b.Source == "" {
		b.Source = core.MigBedolaga
	}
	rep, err := e.c.ImportBot(context.Background(), core.AsActor(owner), b, true)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func (e *env) tgUser(t *testing.T, tg int64) core.User {
	t.Helper()
	u, err := e.c.UserByTg(context.Background(), tg)
	if err != nil {
		t.Fatalf("абонент %d: %v", tg, err)
	}
	return u
}

func (e *env) mailUser(t *testing.T, email string) (core.User, error) {
	t.Helper()
	var u core.User
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		var err error
		u, err = tx.UserByEmail(email)
		return err
	})
	return u, err
}

func (e *env) mailOn(t *testing.T) {
	t.Helper()
	if err := e.cfg.Set("mail.enabled", "true"); err != nil {
		t.Fatal(err)
	}
}

// importLedger это строки истории переезда: ключ → сумма.
func importLedger(e *env) map[string]int64 {
	out := map[string]int64{}
	for _, l := range e.st.AllLedger() {
		if l.Reason == core.ReasonImport {
			out[l.Key] += l.Amount
		}
	}
	return out
}

// Правила для одного абонента: кого переносим, кого нет и что получает тот, кто у нас уже есть.
func TestImportBotUsers(t *testing.T) {
	const bigBalance = 100_000_001
	cases := []struct {
		name   string
		setup  func(t *testing.T, e *env)
		user   core.MigUser
		reason string
		check  func(t *testing.T, e *env, rep core.BotImportReport)
	}{
		{name: "новый по Telegram ID с балансом", user: core.MigUser{Ref: 1, TgID: 5001, Username: "neo", Lang: "en", Balance: 15000, Paid: true},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				u := e.tgUser(t, 5001)
				if u.Lang != "en" || u.Username != "neo" || u.Balance != 15000 || !u.TrialUsed || !u.BannedAt.IsZero() {
					t.Fatalf("абонент: %+v", u)
				}
				if rep.Created != 1 || rep.Balances != 1 || rep.BalanceSum != 15000 {
					t.Fatalf("отчёт: %+v", rep)
				}
				if l := importLedger(e); l["bot:bedolaga:1"] != 15000 || len(l) != 1 {
					t.Fatalf("история: %v", l)
				}
			}},
		{name: "новый без пробного и оплат", user: core.MigUser{Ref: 1, TgID: 5001},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if u := e.tgUser(t, 5001); u.TrialUsed || u.Lang != "ru" || u.Balance != 0 || rep.Balances != 0 {
					t.Fatalf("абонент: %+v, отчёт %+v", u, rep)
				}
			}},
		{name: "брал пробный", user: core.MigUser{Ref: 1, TgID: 5001, TrialUsed: true},
			check: func(t *testing.T, e *env, _ core.BotImportReport) {
				if !e.tgUser(t, 5001).TrialUsed {
					t.Fatal("пробный не отмечен взятым")
				}
			}},
		{name: "бан сохраняется", user: core.MigUser{Ref: 1, TgID: 5001, Banned: true},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if e.tgUser(t, 5001).BannedAt.IsZero() || rep.Bans != 1 {
					t.Fatalf("бан не перенесён: %+v", rep)
				}
			}},
		{name: "удалённый не переносится", user: core.MigUser{Ref: 1, TgID: 5001, Deleted: true, Balance: 100}, reason: "удалён в боте"},
		{name: "без Telegram ID и почты", user: core.MigUser{Ref: 1, Balance: 100}, reason: "нет Telegram ID и почты"},
		{name: "по почте", setup: func(t *testing.T, e *env) { e.mailOn(t) },
			user: core.MigUser{Ref: 1, Email: " Neo@Example.com ", EmailVerified: true, Balance: 500},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				u, err := e.mailUser(t, "neo@example.com")
				if err != nil || u.TgID != 0 || u.Balance != 500 || rep.Created != 1 {
					t.Fatalf("абонент по почте: %+v %v, отчёт %+v", u, err, rep)
				}
			}},
		{name: "почта уже у нас", setup: func(t *testing.T, e *env) {
			e.mailOn(t)
			e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 2, Email: "neo@example.com", EmailVerified: true, Balance: 500}}})
		},
			user: core.MigUser{Ref: 1, Email: "neo@example.com", EmailVerified: true, Balance: 300},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if u, _ := e.mailUser(t, "neo@example.com"); u.Balance != 800 || rep.Kept != 1 || rep.Created != 0 {
					t.Fatalf("баланс %d, отчёт %+v", u.Balance, rep)
				}
			}},
		{name: "по почте, а вход по почте выключен", user: core.MigUser{Ref: 1, Email: "neo@example.com", EmailVerified: true},
			reason: "нет Telegram ID, а вход по почте выключен"},
		{name: "почта не подтверждена", setup: func(t *testing.T, e *env) { e.mailOn(t) },
			user: core.MigUser{Ref: 1, Email: "neo@example.com"}, reason: "нет Telegram ID, почта не подтверждена"},
		{name: "почта не подходит", setup: func(t *testing.T, e *env) { e.mailOn(t) },
			user: core.MigUser{Ref: 1, Email: "neo at example", EmailVerified: true}, reason: "нет Telegram ID, почта не подходит"},
		{name: "пустой у нас дополняется", setup: func(t *testing.T, e *env) {
			if _, err := e.c.Register(context.Background(), 3001, "petr", "ru"); err != nil {
				t.Fatal(err)
			}
		},
			user: core.MigUser{Ref: 1, TgID: 3001, Username: "other", Lang: "en", Banned: true, TrialUsed: true, Balance: 100},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				u := e.tgUser(t, 3001)
				if u.Lang != "en" || u.BannedAt.IsZero() || !u.TrialUsed || u.Balance != 100 || u.Username != "petr" {
					t.Fatalf("абонент: %+v", u)
				}
				if rep.Filled != 1 || rep.Created != 0 || rep.Bans != 1 {
					t.Fatalf("отчёт: %+v", rep)
				}
			}},
		{name: "с деньгами у нас: только баланс", setup: func(t *testing.T, e *env) { e.topup(t, 500) },
			user: core.MigUser{Ref: 1, TgID: 1001, Lang: "en", Banned: true, Balance: 700},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				u := e.tgUser(t, 1001)
				if u.Balance != 1200 || u.Lang != "ru" || !u.BannedAt.IsZero() || rep.Kept != 1 || rep.Bans != 0 {
					t.Fatalf("абонент: %+v, отчёт %+v", u, rep)
				}
			}},
		{name: "с подпиской у нас: только баланс", setup: func(t *testing.T, e *env) {
			e.bought(t)
			e.topup(t, -e.balance(t))
		},
			user: core.MigUser{Ref: 1, TgID: 1001, Lang: "en", Balance: 700},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if u := e.tgUser(t, 1001); u.Balance != 700 || u.Lang != "ru" || rep.Kept != 1 {
					t.Fatalf("абонент: %+v, отчёт %+v", u, rep)
				}
			}},
		{name: "баланса нет", user: core.MigUser{Ref: 1, TgID: 5001, Balance: 999, NoBalance: true},
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if u := e.tgUser(t, 5001); u.Balance != 0 || len(importLedger(e)) != 0 || rep.Balances != 0 {
					t.Fatalf("баланс перенесён: %+v", u)
				}
			}},
		{name: "баланс меньше нуля", user: core.MigUser{Ref: 1, TgID: 5001, Balance: -5}, reason: "баланс меньше нуля",
			check: func(t *testing.T, e *env, rep core.BotImportReport) {
				if e.tgUser(t, 5001).Balance != 0 || rep.Created != 1 {
					t.Fatalf("отчёт: %+v", rep)
				}
			}},
		{name: "баланс больше предела", user: core.MigUser{Ref: 1, TgID: 5001, Balance: bigBalance}, reason: "баланс больше предела, перенесите вручную",
			check: func(t *testing.T, e *env, _ core.BotImportReport) {
				if e.tgUser(t, 5001).Balance != 0 {
					t.Fatal("баланс перенесён")
				}
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{tc.user}})
			if tc.reason != "" && rep.Reasons[tc.reason] != 1 {
				t.Fatalf("нет причины %q: %+v", tc.reason, rep.Reasons)
			}
			if tc.reason != "" && tc.check == nil {
				if _, err := e.c.UserByTg(context.Background(), 5001); !errors.Is(err, core.ErrNotFound) {
					t.Fatalf("пропущенный абонент заведён: %v", err)
				}
				if len(importLedger(e)) != 0 {
					t.Fatal("пропущенному перенесён баланс")
				}
			}
			if tc.check != nil {
				tc.check(t, e, rep)
			}
		})
	}
}

// Дубли в бэкапе: из записей с одним Telegram ID или одной почтой берётся с меньшим исходным id (заведена раньше),
// удалённые в выборе не участвуют, повтор исходного id пропускается.
func TestImportBotDuplicates(t *testing.T) {
	e := newEnv(t)
	e.mailOn(t)
	rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{
		{Ref: 7, TgID: 5001, Username: "late"},
		{Ref: 3, TgID: 5001, Username: "early"},
		{Ref: 2, TgID: 5001, Username: "deleted", Deleted: true},
		{Ref: 11, Email: "a@b.cd", EmailVerified: true, Balance: 100},
		{Ref: 10, Email: "A@B.cd", EmailVerified: true, Balance: 200},
		{Ref: 3, TgID: 5002},
	}})
	if u := e.tgUser(t, 5001); u.Username != "early" {
		t.Fatalf("из дублей взят %q", u.Username)
	}
	if u, _ := e.mailUser(t, "a@b.cd"); u.Balance != 200 {
		t.Fatalf("из дублей почты взят баланс %d", u.Balance)
	}
	want := map[string]int{"Telegram ID повторяется в бэкапе": 1, "почта повторяется в бэкапе": 1, "удалён в боте": 1,
		"исходный id повторяется в бэкапе": 1}
	if !reflect.DeepEqual(rep.Reasons, want) || rep.Created != 2 {
		t.Fatalf("отчёт: %+v", rep)
	}
	if _, err := e.c.UserByTg(context.Background(), 5002); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("заведён абонент с повторным исходным id")
	}
}
