package panel

import (
	"encoding/json"
	"testing"
	"time"
)

// Первое подключение абонента панель отдаёт в userTraffic (2.x новее и 3.x), а старые 2.x на верхнем уровне.
// null читается как «не подключался», а поля нет или значение непонятно: неизвестно (known ложно), разбор ответа
// из-за них не падает.
func TestFirstConnectedAt(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		v3    bool
		body  string
		want  time.Time
		known bool
	}{
		{"2.8.1, не подключался", false, `{"uuid":"a","userTraffic":{"usedTrafficBytes":0,"lifetimeUsedTrafficBytes":0,` +
			`"onlineAt":null,"lastConnectedNodeUuid":null,"firstConnectedAt":null}}`, time.Time{}, true},
		{"2.x, подключался", false, `{"uuid":"a","userTraffic":{"firstConnectedAt":"2026-12-08T10:00:00.000Z"}}`, at, true},
		{"3.x, подключался", true, `{"id":101,"userTraffic":{"firstConnectedAt":"2026-12-08T13:00:00.000+03:00"}}`, at, true},
		{"старая 2.x, подключался", false, `{"uuid":"a","firstConnectedAt":"2026-12-08T10:00:00.000Z"}`, at, true},
		{"старая 2.x, не подключался", false, `{"uuid":"a","firstConnectedAt":null}`, time.Time{}, true},
		{"поля нет", false, `{"uuid":"a"}`, time.Time{}, false},
		{"userTraffic null", false, `{"uuid":"a","userTraffic":null}`, time.Time{}, false},
		{"непонятное значение", false, `{"uuid":"a","userTraffic":{"firstConnectedAt":12345},"firstConnectedAt":"вчера"}`, time.Time{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var u wireUser
			if err := json.Unmarshal([]byte(c.body), &u); err != nil {
				t.Fatalf("ответ не разобран: %v", err)
			}
			res := contract{v3: c.v3}.result(u, false)
			got := res.FirstConnectedAt
			if !got.Equal(c.want) || got.Location() != time.UTC || res.ConnectKnown != c.known {
				t.Fatalf("первое подключение %v (известно %v), ждали %v (%v)", got, res.ConnectKnown, c.want, c.known)
			}
		})
	}
}

// Разбор первого подключения не падает ни на каком значении и не выдумывает время: известное время всегда UTC,
// неизвестное поле без времени.
func FuzzSeenAt(f *testing.F) {
	for _, s := range []string{`null`, `"2026-12-08T10:00:00.000Z"`, `"2026-12-08T13:00:00+03:00"`, `12345`, `"вчера"`, `{}`, `[]`, `""`, `true`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		var v seenAt
		if err := v.UnmarshalJSON(raw); err != nil {
			t.Fatalf("ошибка разбора %q: %v", raw, err)
		}
		if !v.known && !v.at.IsZero() {
			t.Fatalf("неизвестное поле со временем %v", v.at)
		}
		if !v.at.IsZero() && v.at.Location() != time.UTC {
			t.Fatalf("время не в UTC: %v", v.at)
		}
	})
}
