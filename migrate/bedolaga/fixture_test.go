package bedolaga

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Тестовый бэкап Bedolaga по колонкам models.py. Одни и те же данные пишутся тремя способами, как их пишет бот:
// pg_dump (COPY), database.json (orm-1.0) и database.sqlite. Набор из всех трёх должен выйти одинаковым,
// wantBundle.

type (
	date  string   // "2026-01-02 03:04:05" UTC, каждый формат пишет дату по-своему
	lit   string   // число как есть: в JSON без кавычек, в SQLite в колонку INTEGER
	squad []string // JSON-колонка connected_squads
)

type table struct {
	name  string
	cols  []string
	types []string // тип колонки в SQLite, как его создаёт SQLAlchemy
	rows  [][]any
}

const (
	uuidA = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	uuidB = "6ba7b811-9dad-11d1-80b4-00c04fd430c8"
	uuidL = "6ba7b812-9dad-11d1-80b4-00c04fd430c8"
)

var fixture = []table{
	{name: "users",
		cols: []string{"id", "telegram_id", "auth_type", "username", "first_name", "last_name", "status", "language",
			"balance_kopeks", "has_had_paid_subscription", "has_made_first_topup", "referred_by_id", "created_at",
			"remnawave_uuid", "email", "email_verified", "password_hash"},
		types: []string{"INTEGER", "BIGINT", "VARCHAR", "VARCHAR", "VARCHAR", "VARCHAR", "VARCHAR", "VARCHAR", "INTEGER",
			"BOOLEAN", "BOOLEAN", "INTEGER", "DATETIME", "VARCHAR", "VARCHAR", "BOOLEAN", "VARCHAR"},
		rows: [][]any{
			{1, 1001, "telegram", "ivan", "Иван", "Петров", "active", "ru", 15050, true, false, nil, date("2026-01-02 03:04:05"), nil, nil, false, "hash1"},
			{2, nil, "email", nil, "Mail", nil, "active", "en", 0, false, true, 1, date("2026-02-01 00:00:00"), nil, "a@b.example", true, "hash2"},
			{3, 1003, "telegram", nil, nil, nil, "deleted", "ru", 500, false, false, nil, date("2026-03-01 00:00:00"), nil, nil, false, nil},
			{4, 1004, "telegram", "li", "Ли\tЭмодзи😀", "", "blocked", "zh", -200, false, false, 1, date("2026-04-01 00:00:00"), uuidL, nil, false, nil},
			{5, 1001, "telegram", nil, nil, nil, "active", "ru", 0, false, false, nil, date("2026-05-01 00:00:00"), nil, nil, false, nil},
			{6, 1006, "telegram", nil, nil, nil, "active", "ru", lit("99999999999999999999"), false, false, nil, date("2026-06-01 00:00:00"), nil, nil, false, nil},
			{7, 1007, "telegram", nil, "", nil, "active", "", 0, false, false, nil, "not-a-date", nil, nil, false, nil},
		}},
	{name: "subscriptions",
		cols: []string{"id", "user_id", "status", "is_trial", "start_date", "end_date", "traffic_limit_gb", "device_limit",
			"connected_squads", "subscription_url", "remnawave_uuid", "remnawave_short_uuid", "remnawave_id", "autopay_enabled"},
		types: []string{"INTEGER", "INTEGER", "VARCHAR", "BOOLEAN", "DATETIME", "DATETIME", "INTEGER", "INTEGER", "JSON",
			"VARCHAR", "VARCHAR", "VARCHAR", "BIGINT", "BOOLEAN"},
		rows: [][]any{
			{10, 1, "active", false, date("2026-01-02 00:00:00"), date("2026-12-31 00:00:00"), 100, 3, squad{uuidA, uuidB}, "https://sub.example/abc", uuidA, "abc", 101, true},
			{11, 1, "expired", true, date("2026-01-01 00:00:00"), date("2026-01-04 00:00:00"), 0, 1, nil, nil, uuidB, nil, nil, false},
			{12, 2, "active", false, nil, "broken", 0, 1, nil, nil, nil, nil, nil, false},
			{13, 4, "disabled", false, nil, date("2026-08-01 00:00:00"), 10, 2, squad{"bad"}, "javascript:x", nil, nil, 102, false},
		}},
	{name: "promocodes",
		cols: []string{"id", "code", "type", "balance_bonus_kopeks", "subscription_days", "traffic_gb", "max_uses",
			"current_uses", "valid_from", "valid_until", "is_active", "first_purchase_only"},
		types: []string{"INTEGER", "VARCHAR", "VARCHAR", "INTEGER", "INTEGER", "INTEGER", "INTEGER", "INTEGER", "DATETIME",
			"DATETIME", "BOOLEAN", "BOOLEAN"},
		rows: [][]any{
			{20, "BONUS100", "balance", 10000, 0, 0, 10, 3, nil, nil, true, false},
			{21, "DAYS7", "subscription_days", 0, 7, 5, 100, 0, nil, date("2027-01-01 00:00:00"), true, true},
			{22, "DISC", "discount", 15, 24, 0, 5, 0, nil, nil, true, false},
			{23, "ZERO", "balance", 500, 0, 0, 0, 0, nil, nil, true, false},
			{24, "BADDATE", "balance", 500, 0, 0, 1, 0, nil, "garbage", true, false},
		}},
	{name: "promocode_uses",
		cols:  []string{"id", "promocode_id", "user_id", "used_at"},
		types: []string{"INTEGER", "INTEGER", "INTEGER", "DATETIME"},
		rows: [][]any{
			{30, 20, 1, date("2026-03-01 00:00:00")},
			{31, 99, 2, date("2026-03-01 00:00:00")},
		}},
	{name: "transactions", cols: []string{"id", "user_id", "amount_kopeks"}, types: []string{"INTEGER", "INTEGER", "INTEGER"},
		rows: [][]any{{40, 1, 100}}},
}

func dt(s date) time.Time {
	t, err := time.Parse(time.DateTime, string(s))
	if err != nil {
		panic(err)
	}
	return t
}

// dumpSQL пишет бэкап как pg_dump: таблицы по алфавиту, COPY с колонками, \N, t/f и экранирование.
func dumpSQL(tables []table) string {
	var b strings.Builder
	b.WriteString("--\n-- PostgreSQL database dump\n--\n\n\\restrict k3y\n\nSET client_encoding = 'UTF8';\n\n")
	sorted := append([]table(nil), tables...)
	for i := range sorted {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].name < sorted[i].name {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	esc := strings.NewReplacer("\\", "\\\\", "\t", "\\t", "\n", "\\n", "\r", "\\r")
	for _, t := range sorted {
		fmt.Fprintf(&b, "COPY public.%s (%s) FROM stdin;\n", t.name, strings.Join(t.cols, ", "))
		for _, row := range t.rows {
			for i, v := range row {
				if i > 0 {
					b.WriteByte('\t')
				}
				switch x := v.(type) {
				case nil:
					b.WriteString(`\N`)
				case bool:
					b.WriteString(map[bool]string{true: "t", false: "f"}[x])
				case date:
					b.WriteString(dt(x).Format("2006-01-02 15:04:05") + "+00")
				case squad:
					raw, _ := json.Marshal([]string(x))
					b.WriteString(esc.Replace(string(raw)))
				default:
					b.WriteString(esc.Replace(fmt.Sprint(x)))
				}
			}
			b.WriteByte('\n')
		}
		b.WriteString("\\.\n\n")
	}
	b.WriteString("\\unrestrict k3y\n")
	return b.String()
}

func wantBundle() core.MigBundle {
	return core.MigBundle{
		Source: core.MigBedolaga,
		Users: []core.MigUser{
			{Ref: 1, TgID: 1001, Username: "ivan", Name: "Иван Петров", Lang: "ru", CreatedAt: dt("2026-01-02 03:04:05"),
				Balance: 15050, Paid: true, TrialUsed: true},
			{Ref: 2, Email: "a@b.example", EmailVerified: true, Name: "Mail", Lang: "en", CreatedAt: dt("2026-02-01 00:00:00"),
				Paid: true, ReferrerRef: 1},
			{Ref: 3, TgID: 1003, Lang: "ru", Deleted: true, CreatedAt: dt("2026-03-01 00:00:00"), Balance: 500},
			{Ref: 4, TgID: 1004, Username: "li", Name: "Ли\tЭмодзи😀", Lang: "en", Banned: true,
				CreatedAt: dt("2026-04-01 00:00:00"), Balance: -200, ReferrerRef: 1},
			{Ref: 5, TgID: 1001, Lang: "ru", CreatedAt: dt("2026-05-01 00:00:00")},
			{Ref: 7, TgID: 1007},
		},
		Subs: []core.MigSub{
			{Ref: 10, UserRef: 1, PanelUUID: uuidA, PanelID: 101, ShortUUID: "abc", SubURL: "https://sub.example/abc",
				ExpireAt: dt("2026-12-31 00:00:00"), Status: "active", TrafficBytes: 100 << 30, Devices: 3, Squads: []string{uuidA, uuidB}},
			{Ref: 11, UserRef: 1, PanelUUID: uuidB, ExpireAt: dt("2026-01-04 00:00:00"), Status: "expired", Trial: true, Devices: 1},
			{Ref: 13, UserRef: 4, PanelUUID: uuidL, PanelID: 102, ExpireAt: dt("2026-08-01 00:00:00"), Status: "disabled",
				TrafficBytes: 10 << 30, Devices: 2},
		},
		Promos: []core.MigPromo{
			{Ref: 20, Code: "BONUS100", Kind: core.PromoMoney, Value: 10000, MaxUses: 10, Uses: 3, Active: true},
			{Ref: 21, Code: "DAYS7", Kind: core.PromoDays, Value: 7, MaxUses: 100, ExpiresAt: dt("2027-01-01 00:00:00"),
				Active: true, NewOnly: true},
			{Ref: 22, Code: "DISC", Unsupported: promoUnsupported["discount"], MaxUses: 5, Active: true},
			{Ref: 23, Code: "ZERO", Unsupported: "предел использований 0: в боте код не работал", Active: true},
		},
		PromoUses: []core.MigPromoUse{{Code: "BONUS100", UserRef: 1}},
		Warnings: []core.MigWarning{
			{Table: "promocode_uses", Ref: 31, Reason: "промокода нет в бэкапе, использование пропущено"},
			{Table: "promocodes", Ref: 21, Reason: "traffic_gb: трафик по промокоду не переносится, переносятся только дни"},
			{Table: "promocodes", Ref: 22, Reason: "тип промокода discount не поддерживается: скидок по коду нет"},
			{Table: "promocodes", Ref: 23, Reason: "предел использований 0: в боте код не работал"},
			{Table: "promocodes", Ref: 24, Reason: "valid_until: дата не разобрана, промокод пропущен"},
			{Table: "subscriptions", Ref: 12, Reason: "end_date: срок не разобран, подписка пропущена"},
			{Table: "subscriptions", Ref: 13, Reason: "connected_squads: список групп серверов не разобран, группы серверов не перенесены"},
			{Table: "subscriptions", Ref: 13, Reason: "subscription_url: не ссылка http или https, не перенесена"},
			{Table: "users", Ref: 6, Reason: "balance_kopeks: число вне допустимого диапазона: баланс не целое число копеек, абонент пропущен"},
			{Table: "users", Ref: 7, Reason: "created_at: дата не разобрана: дата регистрации не перенесена"},
		},
	}
}
