package bedolaga

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/pgdump"
)

func fromSQL(dump string) (core.MigBundle, error) {
	bl := newBuilder()
	if err := readSQL(strings.NewReader(dump), pgdump.Limits{Rows: 100}, bl); err != nil {
		return core.MigBundle{}, err
	}
	return bl.finish()
}

// database.sql Bedolaga: абоненты с балансом в копейках, без Telegram, удалённый, заблокированный, дубль
// Telegram ID; несколько подписок у абонента; промокоды всех видов; битые даты и огромные числа.
func TestReadSQL(t *testing.T) {
	got, err := fromSQL(dumpSQL(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, wantBundle()) {
		t.Fatalf("набор не тот:\nполучили %+v\nждали    %+v", got, wantBundle())
	}
	if _, err := fromSQL("COPY public.customer (id) FROM stdin;\n1\n\\.\n"); !errors.Is(err, ErrNoUsers) {
		t.Fatalf("дамп другого бота: %v", err)
	}
	if _, err := fromSQL("COPY public.users (id) FROM stdin;\n1\n"); err == nil {
		t.Fatal("незакрытый COPY принят")
	}
}

// Плохие строки абонентов не роняют чтение: строка пропускается или поле не переносится, с предупреждением.
func TestReadRowWarnings(t *testing.T) {
	dump := "COPY public.users (id, telegram_id, balance_kopeks, email, has_had_paid_subscription, referred_by_id) FROM stdin;\n" +
		"\\N\t1\t0\t\\N\tf\t\\N\n" +
		"1\t-5\t10.5\t\\N\tf\t\\N\n" +
		"2\tabc\t0\t" + strings.Repeat("я", 300) + "\tmaybe\t-1\n" +
		"\\.\n"
	got, err := fromSQL(dump)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.MigWarning{
		{Table: "users", Reason: "id: нет id или не положительное целое, строка пропущена"},
		{Table: "users", Ref: 1, Reason: "balance_kopeks: значение не того вида: баланс не целое число копеек, абонент пропущен"},
		{Table: "users", Ref: 2, Reason: "email: длиннее 255 символов, не перенесено"},
		{Table: "users", Ref: 2, Reason: "has_had_paid_subscription: не булево, взято false"},
		{Table: "users", Ref: 2, Reason: "referred_by_id: не id абонента, пригласивший не перенесён"},
		{Table: "users", Ref: 2, Reason: "telegram_id: не положительное целое, абонент без Telegram"},
	}
	if !reflect.DeepEqual(got.Warnings, want) {
		t.Fatalf("предупреждения:\n%v\nждали\n%v", got.Warnings, want)
	}
	if len(got.Users) != 1 || got.Users[0] != (core.MigUser{Ref: 2}) {
		t.Fatalf("абоненты: %+v", got.Users)
	}
}
