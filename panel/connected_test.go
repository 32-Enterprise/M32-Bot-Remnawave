package panel

import (
	"encoding/json"
	"testing"
	"time"
)

// Первое подключение абонента панель отдаёт в userTraffic (2.x новее и 3.x), а старые 2.x на верхнем уровне.
// null и непонятное значение читаются как «не подключался», разбор ответа из-за них не падает.
func TestFirstConnectedAt(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		v3   bool
		body string
		want time.Time
	}{
		{"2.8.1, не подключался", false, `{"uuid":"a","userTraffic":{"usedTrafficBytes":0,"lifetimeUsedTrafficBytes":0,` +
			`"onlineAt":null,"lastConnectedNodeUuid":null,"firstConnectedAt":null}}`, time.Time{}},
		{"2.x, подключался", false, `{"uuid":"a","userTraffic":{"firstConnectedAt":"2026-12-08T10:00:00.000Z"}}`, at},
		{"3.x, подключался", true, `{"id":101,"userTraffic":{"firstConnectedAt":"2026-12-08T13:00:00.000+03:00"}}`, at},
		{"старая 2.x, подключался", false, `{"uuid":"a","firstConnectedAt":"2026-12-08T10:00:00.000Z"}`, at},
		{"старая 2.x, не подключался", false, `{"uuid":"a","firstConnectedAt":null}`, time.Time{}},
		{"поля нет", false, `{"uuid":"a"}`, time.Time{}},
		{"userTraffic null", false, `{"uuid":"a","userTraffic":null}`, time.Time{}},
		{"непонятное значение", false, `{"uuid":"a","userTraffic":{"firstConnectedAt":12345},"firstConnectedAt":"вчера"}`, time.Time{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var u wireUser
			if err := json.Unmarshal([]byte(c.body), &u); err != nil {
				t.Fatalf("ответ не разобран: %v", err)
			}
			got := contract{v3: c.v3}.result(u, false).FirstConnectedAt
			if !got.Equal(c.want) || got.Location() != time.UTC {
				t.Fatalf("первое подключение %v, ждали %v", got, c.want)
			}
		})
	}
}
