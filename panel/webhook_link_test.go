package panel

import "testing"

// Ссылка подписки из события берётся, только если это адрес http или https с хостом.
func TestParseEventLink(t *testing.T) {
	cases := map[string]string{
		`"https://sub.example.com/Ab3dEf6hIj"`: "https://sub.example.com/Ab3dEf6hIj",
		`"http://sub.example.com/Ab3dEf6hIj"`:  "http://sub.example.com/Ab3dEf6hIj",
		`"ftp://sub.example.com/Ab3dEf6hIj"`:   "",
		`"sub.example.com/Ab3dEf6hIj"`:         "",
		`""`:                                   "",
		`null`:                                 "",
	}
	for raw, want := range cases {
		body := `{"scope":"user","event":"user.revoked","timestamp":"2026-11-25T11:59:00Z","data":{"id":42,` +
			`"username":"u777","subscriptionUrl":` + raw + `}}`
		ev, err := ParseEvent([]byte(body))
		if err != nil || ev.User == nil || ev.User.SubscriptionURL != want {
			t.Fatalf("%s: %+v %v", raw, ev.User, err)
		}
	}
}
