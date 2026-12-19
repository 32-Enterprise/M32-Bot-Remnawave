package remnashop

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/pgdump"
)

const (
	uuidA = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	uuidB = "6ba7b811-9dad-11d1-80b4-00c04fd430c8"
)

// Дамп как его пишет remnashop: pg_dump без --format и --inserts, с владельцами и правами, enum заглавными,
// uuid[] массивом PostgreSQL, булевы t/f, даты timestamptz. Колонки по моделям remnashop.
const dump = `--
-- PostgreSQL database dump
--
\restrict q1
SET standard_conforming_strings = on;
CREATE TYPE public.locale AS ENUM ('RU', 'EN', 'UK');
ALTER TYPE public.locale OWNER TO remnashop;

COPY public.promocode_activations (id, promocode_id, user_id, activated_at) FROM stdin;
30	20	1	2026-03-01 00:00:00+00
31	20	2	2026-03-02 00:00:00+00
32	99	1	2026-03-03 00:00:00+00
\.

COPY public.promocodes (id, code, is_active, reward_type, reward, plan_snapshot, availability, expires_at, max_activations, is_reusable, created_at, updated_at) FROM stdin;
20	DAYS30	t	DURATION	30	\N	ALL	\N	\N	f	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
21	NEWBIE	t	DURATION	7	\N	NEW	2027-01-01 00:00:00+00	100	f	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
22	TRAF	t	TRAFFIC	10	\N	ALL	\N	\N	f	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
23	OLD	f	DURATION	5	\N	EXISTING	\N	\N	f	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
24	DISC	t	PERSONAL_DISCOUNT	10	{"a": 1}	ALL	\N	1	t	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
\.

COPY public.referral_rewards (id, referral_id, user_id, type, amount, is_issued) FROM stdin;
1	40	1	POINTS	10	t
\.

COPY public.referrals (id, referrer_id, referred_id, level, created_at, updated_at) FROM stdin;
40	1	2	FIRST	2026-02-01 00:00:00+00	2026-02-01 00:00:00+00
41	2	3	SECOND	2026-02-01 00:00:00+00	2026-02-01 00:00:00+00
42	1	99	FIRST	2026-02-01 00:00:00+00	2026-02-01 00:00:00+00
\.

COPY public.subscriptions (id, user_remna_id, user_id, status, is_trial, disabled_by_channel_leave, traffic_limit, device_limit, traffic_limit_strategy, tag, internal_squads, external_squad, expire_at, url, plan_snapshot, created_at, updated_at) FROM stdin;
10	` + uuidA + `	1	EXPIRED	t	f	0	1	NO_RESET	\N	{}	\N	2026-02-01 00:00:00+00	https://sub.example/a	{"name": "Пробный"}	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
11	` + uuidB + `	1	ACTIVE	f	f	50	3	MONTH	\N	{` + uuidA + `,` + uuidB + `}	\N	2026-12-01 12:30:00+03	https://sub.example/b	{}	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
12	` + uuidA + `	2	DELETED	f	f	0	1	NO_RESET	\N	{}	\N	infinity	https://sub.example/c	{}	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
13	nope	3	DISABLED	f	f	-1	0	NO_RESET	\N	{bad}	\N	2026-05-01 00:00:00+00	ftp://x	{}	2026-01-01 00:00:00+00	2026-01-01 00:00:00+00
\.

COPY public.transactions (id, payment_id, user_id, status, is_test, purchase_type, gateway_type, pricing, currency, created_at) FROM stdin;
50	` + uuidA + `	1	COMPLETED	f	NEW	YOOKASSA	{"final_amount": "199.00"}	RUB	2026-01-01 00:00:00+00
51	` + uuidB + `	2	COMPLETED	t	NEW	YOOKASSA	{"final_amount": 1}	RUB	2026-01-01 00:00:00+00
52	` + uuidB + `	3	PENDING	f	NEW	YOOKASSA	{}	RUB	2026-01-01 00:00:00+00
\.

COPY public.users (id, telegram_id, auth_type, email, password_hash, is_email_verified, username, referral_code, name, role, language, personal_discount, purchase_discount, points, is_blocked, is_bot_blocked, is_rules_accepted, is_trial_available, ad_link_id, current_subscription_id, created_at, updated_at) FROM stdin;
1	2001	TELEGRAM	\N	\N	f	anna	ref1	Анна	USER	RU	0	0	0	f	f	t	f	\N	11	2026-01-01 10:00:00+00	2026-01-01 10:00:00+00
2	\N	EMAIL	b@x.example	hash-secret	t	\N	ref2	\N	USER	EN	0	0	50	f	f	t	t	\N	\N	2026-01-02 00:00:00+00	2026-01-02 00:00:00+00
3	2003	TELEGRAM	\N	\N	f	\N	ref3	Тарас\tК	USER	UK	0	0	0	t	f	t	t	\N	13	bad	bad
4	2001	TELEGRAM	\N	\N	f	\N	ref4	\N	USER	\N	0	0	0	f	f	t	t	\N	\N	2026-01-03 00:00:00+00	2026-01-03 00:00:00+00
\.

GRANT ALL ON SCHEMA public TO remnashop;
\unrestrict q1
`

func dt(s string) time.Time {
	t, err := time.Parse(time.DateTime, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestRead(t *testing.T) {
	got, err := Read(strings.NewReader(dump), pgdump.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	want := core.MigBundle{
		Source: core.MigRemnashop,
		Users: []core.MigUser{
			{Ref: 1, TgID: 2001, Username: "anna", Name: "Анна", Lang: "ru", CreatedAt: dt("2026-01-01 10:00:00"),
				NoBalance: true, TrialUsed: true, Paid: true},
			{Ref: 2, Email: "b@x.example", EmailVerified: true, Lang: "en", CreatedAt: dt("2026-01-02 00:00:00"),
				NoBalance: true, ReferrerRef: 1},
			{Ref: 3, TgID: 2003, Name: "Тарас\tК", Lang: "ru", Banned: true, NoBalance: true},
			{Ref: 4, TgID: 2001, CreatedAt: dt("2026-01-03 00:00:00"), NoBalance: true},
		},
		Subs: []core.MigSub{
			{Ref: 10, UserRef: 1, PanelUUID: uuidA, SubURL: "https://sub.example/a", ExpireAt: dt("2026-02-01 00:00:00"),
				Status: "expired", Trial: true, Devices: 1},
			{Ref: 11, UserRef: 1, PanelUUID: uuidB, SubURL: "https://sub.example/b", ExpireAt: dt("2026-12-01 09:30:00"),
				Status: "active", Current: true, TrafficBytes: 50 << 30, Devices: 3, Squads: []string{uuidA, uuidB}},
			{Ref: 13, UserRef: 3, ExpireAt: dt("2026-05-01 00:00:00"), Status: "disabled", Current: true},
		},
		Promos: []core.MigPromo{
			{Ref: 20, Code: "DAYS30", Kind: core.PromoDays, Value: 30, Uses: 2, Active: true},
			{Ref: 21, Code: "NEWBIE", Kind: core.PromoDays, Value: 7, MaxUses: 100, ExpiresAt: dt("2027-01-01 00:00:00"),
				Active: true, NewOnly: true},
			{Ref: 22, Code: "TRAF", Unsupported: rewardUnsupported["TRAFFIC"], Active: true},
			{Ref: 23, Code: "OLD", Unsupported: availUnsupported["EXISTING"]},
			{Ref: 24, Code: "DISC", Unsupported: rewardUnsupported["PERSONAL_DISCOUNT"], MaxUses: 1, Active: true},
		},
		PromoUses: []core.MigPromoUse{{Code: "DAYS30", UserRef: 1}, {Code: "DAYS30", UserRef: 2}},
		Warnings: []core.MigWarning{
			{Table: "promocode_activations", Ref: 32, Reason: "промокода нет в дампе, использование пропущено"},
			{Table: "promocodes", Ref: 22, Reason: "тип промокода TRAFFIC не поддерживается: трафик по коду"},
			{Table: "promocodes", Ref: 23, Reason: "промокод только для старых абонентов: такого условия нет"},
			{Table: "promocodes", Ref: 24, Reason: "тип промокода PERSONAL_DISCOUNT не поддерживается: скидок по коду нет"},
			{Table: "referrals", Ref: 41, Reason: "level: связь не первого уровня не переносится"},
			{Table: "referrals", Ref: 42, Reason: "приглашённого нет в дампе, связь не перенесена"},
			{Table: "subscriptions", Ref: 12, Reason: "expire_at: срок не разобран, подписка пропущена"},
			{Table: "subscriptions", Ref: 13, Reason: "internal_squads: список групп серверов не разобран, группы серверов не перенесены"},
			{Table: "subscriptions", Ref: 13, Reason: "url: не ссылка http или https, не перенесена"},
			{Table: "subscriptions", Ref: 13, Reason: "user_remna_id: не UUID, связь с панелью не перенесена"},
			{Table: "users", Reason: "баллы remnashop не переносятся: их цена в рублях неизвестна; баллы были у 1 абонентов"},
			{Table: "users", Ref: 3, Reason: "created_at: дата не разобрана: дата регистрации не перенесена"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("набор не тот:\nполучили %+v\nждали    %+v", got, want)
	}
}

// Дамп с --inserts тоже читается.
func TestReadInserts(t *testing.T) {
	d := "INSERT INTO public.users (id, telegram_id, language, points, is_trial_available) VALUES (1, 5, 'EN', 0, true);\n" +
		"INSERT INTO public.subscriptions (id, user_id, user_remna_id, expire_at, traffic_limit, device_limit, internal_squads, url, status, is_trial) " +
		"VALUES (2, 1, '" + uuidA + "', '2026-12-01 00:00:00+00', 0, 0, '{}', 'https://a.example/x', 'ACTIVE', false);\n"
	got, err := Read(strings.NewReader(d), pgdump.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Users) != 1 || got.Users[0].TgID != 5 || got.Users[0].Lang != "en" || len(got.Subs) != 1 || got.Subs[0].PanelUUID != uuidA {
		t.Fatalf("набор %+v", got)
	}
}

// remnashop для панели 3.x хранит у подписки номер пользователя панели (remnawave_user_id) вместо UUID.
func TestReadPanelV3(t *testing.T) {
	d := "INSERT INTO public.users (id, telegram_id) VALUES (1, 5);\n" +
		"INSERT INTO public.subscriptions (id, user_id, remnawave_user_id, expire_at, traffic_limit, device_limit, internal_squads, url, status, is_trial) " +
		"VALUES (2, 1, 101, '2026-12-01 00:00:00+00', 0, 0, '{}', 'https://a.example/x', 'ACTIVE', false);\n"
	got, err := Read(strings.NewReader(d), pgdump.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Subs) != 1 || got.Subs[0].PanelID != 101 || got.Subs[0].PanelUUID != "" || got.Subs[0].SubURL != "https://a.example/x" {
		t.Fatalf("подписки %+v", got.Subs)
	}
}

func TestReadEdges(t *testing.T) {
	head := "COPY public.users (id, telegram_id, name, points) FROM stdin;\n1\t1\t\\N\t0\n\\.\n"
	cases := []struct {
		name, table, cols, row, warn string
		kept                         bool
	}{
		{"подписка без абонента", "subscriptions", "id, user_id, expire_at", "5\t\\N\t2026-01-01", "user_id: нет id или не положительное целое, строка пропущена", false},
		{"трафик огромный", "subscriptions", "id, user_id, expire_at, traffic_limit", "5\t1\t2026-01-01\t99999999999999", "traffic_limit: лимит трафика не число в пределах, подписка пропущена", false},
		{"устройств не число", "subscriptions", "id, user_id, expire_at, device_limit", "5\t1\t2026-01-01\tx", "device_limit: лимит устройств не число в пределах, подписка пропущена", false},
		{"номер панели не число", "subscriptions", "id, user_id, expire_at, remnawave_user_id", "5\t1\t2026-01-01\tx", "remnawave_user_id: не номер пользователя панели, связь с панелью не перенесена", true},
		{"пустой код", "promocodes", "id, code", "5\t", "code: пустой код, промокод пропущен", false},
		{"награда минус", "promocodes", "id, code, reward", "5\tA\t-1", "reward: не число в пределах, промокод пропущен", false},
		{"предел не число", "promocodes", "id, code, reward, max_activations", "5\tA\t1\tx", "max_activations: не число в пределах, промокод пропущен", false},
		{"срок кода битый", "promocodes", "id, code, reward, expires_at", "5\tA\t1\tx", "expires_at: дата не разобрана, промокод пропущен", false},
		{"неизвестная награда", "promocodes", "id, code, reward_type, reward", "5\tA\tLOTTERY\t1", "тип промокода не известен", true},
		{"неизвестно кому", "promocodes", "id, code, reward_type, reward, availability", "5\tA\tDURATION\t1\tVIP", "кому доступен промокод, не известно", true},
		{"ноль дней", "promocodes", "id, code, reward_type, reward", "5\tA\tDURATION\t0", "промокод ничего не даёт: дней 0", true},
		{"предел 0", "promocodes", "id, code, reward_type, reward, max_activations", "5\tA\tDURATION\t1\t0", "предел активаций 0: в боте код не работал", true},
		{"сам себя", "referrals", "id, referrer_id, referred_id", "5\t1\t1", "абонент пригласил сам себя, связь не перенесена", false},
		{"активация без абонента", "promocode_activations", "id, promocode_id", "5\t1", "user_id: нет id или не положительное целое, строка пропущена", false},
		{"строка без id", "transactions", "id, user_id", "x\t1", "id: нет id или не положительное целое, строка пропущена", false},
		{"Telegram минус", "users", "id, telegram_id", "5\t-3", "telegram_id: не положительное целое, абонент без Telegram", true},
		{"длинное имя", "users", "id, name", "5\t" + strings.Repeat("я", 200), "name: имя длиннее 128 символов, обрезано", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := head + "COPY public." + c.table + " (" + c.cols + ") FROM stdin;\n" + c.row + "\n\\.\n"
			got, err := Read(strings.NewReader(d), pgdump.Limits{})
			if err != nil {
				t.Fatal(err)
			}
			var reasons []string
			for _, w := range got.Warnings {
				reasons = append(reasons, w.Reason)
			}
			if !slices.Contains(reasons, c.warn) {
				t.Fatalf("предупреждения %q, ждали %q", reasons, c.warn)
			}
			n := len(got.Users) - 1 + len(got.Subs) + len(got.Promos)
			if c.table == "referrals" && got.Users[0].ReferrerRef != 0 {
				n++
			}
			if (n == 1) != c.kept {
				t.Fatalf("записей %d, ждали оставить %v", n, c.kept)
			}
		})
	}
}

func TestReadErrors(t *testing.T) {
	if _, err := Read(strings.NewReader("COPY public.customer (id) FROM stdin;\n1\n\\.\n"), pgdump.Limits{}); !errors.Is(err, ErrNoUsers) {
		t.Fatalf("дамп другого бота: %v", err)
	}
	_, err := Read(strings.NewReader(dump), pgdump.Limits{Rows: 2})
	if !errors.Is(err, pgdump.ErrTooManyRows) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("предел строк: %v", err)
	}
}
