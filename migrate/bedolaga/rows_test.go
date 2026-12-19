package bedolaga

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Плохие значения в подписках, промокодах и использованиях: строка пропускается или поле не переносится,
// и в обоих случаях остаётся предупреждение с колонкой.
func TestRowEdges(t *testing.T) {
	sub := func(over map[string]any) map[string]any {
		m := map[string]any{"id": "1", "user_id": "1", "end_date": "2026-12-01 00:00:00+00", "traffic_limit_gb": "0", "device_limit": "1"}
		for k, v := range over {
			m[k] = v
		}
		return m
	}
	promo := func(over map[string]any) map[string]any {
		m := map[string]any{"id": "1", "code": "X", "type": "balance", "balance_bonus_kopeks": "100", "max_uses": "1"}
		for k, v := range over {
			m[k] = v
		}
		return m
	}
	cases := []struct {
		name  string
		table string
		row   map[string]any
		kept  bool
		warn  string
	}{
		{"подписка без user_id", "subscriptions", sub(map[string]any{"user_id": nil}), false, "user_id: нет id или не положительное целое, строка пропущена"},
		{"подписка без id", "subscriptions", sub(map[string]any{"id": "x"}), false, "id: нет id или не положительное целое, строка пропущена"},
		{"подписка без срока", "subscriptions", sub(map[string]any{"end_date": nil}), false, "end_date: срок не разобран, подписка пропущена"},
		{"трафик не число", "subscriptions", sub(map[string]any{"traffic_limit_gb": "1.5"}), false, "traffic_limit_gb: лимит трафика не число в пределах, подписка пропущена"},
		{"трафик переполняет байты", "subscriptions", sub(map[string]any{"traffic_limit_gb": json.Number("9223372036854775807")}), false, "traffic_limit_gb: лимит трафика не число в пределах, подписка пропущена"},
		{"устройств минус", "subscriptions", sub(map[string]any{"device_limit": "-1"}), false, "device_limit: лимит устройств не число в пределах, подписка пропущена"},
		{"UUID не UUID", "subscriptions", sub(map[string]any{"remnawave_uuid": "zzz"}), true, "remnawave_uuid: не UUID, связь с панелью не перенесена"},
		{"short uuid с пробелом", "subscriptions", sub(map[string]any{"remnawave_short_uuid": "a b"}), true, "remnawave_short_uuid: не идентификатор, не перенесён"},
		{"номер панели не число", "subscriptions", sub(map[string]any{"remnawave_id": "abc"}), true, "remnawave_id: не номер пользователя панели, связь с панелью не перенесена"},
		{"номер панели минус", "subscriptions", sub(map[string]any{"remnawave_id": "-5"}), true, "remnawave_id: не номер пользователя панели, связь с панелью не перенесена"},
		{"промокод без id", "promocodes", promo(map[string]any{"id": nil}), false, "id: нет id или не положительное целое, строка пропущена"},
		{"пустой код", "promocodes", promo(map[string]any{"code": " "}), false, "code: пустой код, промокод пропущен"},
		{"сумма переполняет", "promocodes", promo(map[string]any{"balance_bonus_kopeks": "99999999999999999999"}), false, "balance_bonus_kopeks: не число в пределах, промокод пропущен"},
		{"предел огромный", "promocodes", promo(map[string]any{"max_uses": "3000000000"}), false, "max_uses: не число в пределах, промокод пропущен"},
		{"использовано минус", "promocodes", promo(map[string]any{"current_uses": "-1"}), false, "current_uses: не число в пределах, промокод пропущен"},
		{"неизвестный вид", "promocodes", promo(map[string]any{"type": "lottery"}), true, "тип промокода не известен"},
		{"сумма 0", "promocodes", promo(map[string]any{"balance_bonus_kopeks": "0"}), true, "промокод ничего не даёт: сумма или дни 0"},
		{"деньги и дни", "promocodes", promo(map[string]any{"type": "balance_and_days"}), true, promoUnsupported["balance_and_days"]},
		{"использование без промокода", "promocode_uses", map[string]any{"id": "1", "user_id": "1"}, false, "promocode_id: нет id или не положительное целое, строка пропущена"},
		{"использование без абонента", "promocode_uses", map[string]any{"id": "1", "promocode_id": "1"}, false, "user_id: нет id или не положительное целое, строка пропущена"},
		{"использование без id", "promocode_uses", map[string]any{"promocode_id": "1", "user_id": "1"}, false, "id: нет id или не положительное целое, строка пропущена"},
		{"неизвестный статус абонента", "users", map[string]any{"id": "1", "status": "frozen"}, true, "status: неизвестный статус абонента, считается активным"},
		{"длинное имя", "users", map[string]any{"id": "1", "first_name": string(make([]rune, 200))}, true, "first_name, last_name: имя длиннее 128 символов, обрезано"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bl := newBuilder()
			bl.add(c.table, c.row)
			n := len(bl.b.Users) + len(bl.b.Subs) + len(bl.b.Promos) + len(bl.uses)
			if (n == 1) != c.kept {
				t.Fatalf("строк в наборе %d, ждали оставить: %v", n, c.kept)
			}
			reasons := make([]string, len(bl.b.Warnings))
			for i, w := range bl.b.Warnings {
				reasons[i] = w.Reason
			}
			if !slices.Contains(reasons, c.warn) {
				t.Fatalf("предупреждения %q, ждали %q", reasons, c.warn)
			}
			if c.kept && len(bl.b.Promos) == 1 && (bl.b.Promos[0].Kind != "" || bl.b.Promos[0].Value != 0) {
				t.Fatalf("неподдерживаемый промокод с видом: %+v", bl.b.Promos[0])
			}
		})
	}
}

// Пустой набор не годится: это не бэкап Bedolaga, а абонент без подписки остаётся без пробного.
func TestFinish(t *testing.T) {
	if _, err := newBuilder().finish(); err != ErrNoUsers {
		t.Fatalf("пустой набор: %v", err)
	}
	bl := newBuilder()
	bl.add("users", map[string]any{"id": "1", "remnawave_uuid": "not-uuid"})
	got, err := bl.finish()
	if err != nil || len(got.Users) != 1 || got.Users[0].TrialUsed || got.Source != core.MigBedolaga {
		t.Fatalf("набор %+v %v", got, err)
	}
}
