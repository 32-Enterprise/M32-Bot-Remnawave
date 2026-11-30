// Package migratetest собирает маленькие бэкапы Bedolaga и remnashop для тестов команды переезда и админки.
// Колонки по моделям ботов, как в тестах пакетов migrate/bedolaga и migrate/remnashop.
package migratetest

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bedolaga это архив backup_*.tar.gz, как его пишет бот: metadata.json и database.sql (pg_dump plain).
// Абоненты: 1 (Telegram 7001, 150,50 ₽, подписка до 2099 года на пользователя панели uuid), 2 удалён,
// 3 заблокирован и приглашён первым. Промокод BONUS100 на 100 ₽ и скидочный DISC, который не переносится.
func Bedolaga(t testing.TB, uuid string) []byte {
	t.Helper()
	dump := `--
-- PostgreSQL database dump
--
SET client_encoding = 'UTF8';

COPY public.promocodes (id, code, type, balance_bonus_kopeks, subscription_days, max_uses, current_uses, valid_until, is_active, first_purchase_only) FROM stdin;
20	BONUS100	balance	10000	0	10	0	\N	t	f
21	DISC	discount	15	0	5	0	\N	t	f
\.

COPY public.subscriptions (id, user_id, status, is_trial, end_date, traffic_limit_gb, device_limit, subscription_url, remnawave_uuid) FROM stdin;
10	1	active	f	2099-01-01 00:00:00+00	100	3	https://sub.example/abc	` + uuid + `
\.

COPY public.users (id, telegram_id, username, first_name, status, language, balance_kopeks, has_had_paid_subscription, referred_by_id, created_at) FROM stdin;
1	7001	ivan	Иван	active	ru	15050	t	\N	2026-01-02 03:04:05+00
2	7002	\N	\N	deleted	ru	500	f	\N	2026-02-01 00:00:00+00
3	7003	li	\N	blocked	en	0	f	1	2026-03-01 00:00:00+00
\.
`
	meta := `{"format_version": "2.0", "database": {"type": "postgresql", "format": "sql"}}`
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, f := range []struct{ name, body string }{{"metadata.json", meta}, {"database.sql", dump}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o600, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Remnashop это дамп db_backup_*.sql, как его пишет remnashop. Абоненты: 1 (Telegram 8001, подписка до 2099 года
// на пользователя панели uuid, баллы 50, которые не переносятся) и 2 только с почтой.
func Remnashop(uuid string) []byte {
	return []byte(strings.Join([]string{
		`--`,
		`-- PostgreSQL database dump`,
		`--`,
		`COPY public.subscriptions (id, user_remna_id, user_id, status, is_trial, traffic_limit, device_limit, internal_squads, expire_at, url) FROM stdin;`,
		"11\t" + uuid + "\t1\tACTIVE\tf\t50\t3\t{}\t2099-01-01 00:00:00+00\thttps://sub.example/b",
		`\.`,
		``,
		`COPY public.users (id, telegram_id, auth_type, email, is_email_verified, username, name, language, points, is_blocked, is_trial_available, current_subscription_id, created_at) FROM stdin;`,
		"1\t8001\tTELEGRAM\t\\N\tf\tanna\tАнна\tRU\t50\tf\tf\t11\t2026-01-01 10:00:00+00",
		"2\t\\N\tEMAIL\tb@x.example\tt\t\\N\t\\N\tEN\t0\tf\tt\t\\N\t2026-01-02 00:00:00+00",
		`\.`,
		``,
	}, "\n"))
}

// File пишет data во временный каталог теста и отдаёт путь.
func File(t testing.TB, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
