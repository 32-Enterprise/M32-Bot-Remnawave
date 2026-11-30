package field

import "testing"

// Список групп серверов из чужого бэкапа (JSON или массив PostgreSQL) даёт UUID в нижнем регистре или ошибку,
// без паники и не длиннее предела.
func FuzzSquads(f *testing.F) {
	for _, seed := range []string{`["` + u1 + `"]`, "{" + u1 + "," + u2 + "}", `{"` + u1 + `"}`, "[]", "{}", "null",
		`[1, "x"]`, `{,}`, `{""}`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, err := Squads(s)
		if err != nil {
			if got != nil {
				t.Fatal("ошибка вместе со списком")
			}
			return
		}
		if len(got) > MaxSquads {
			t.Fatalf("%d групп", len(got))
		}
		for _, u := range got {
			if norm, ok := UUID(u); !ok || norm != u {
				t.Fatalf("не UUID в нижнем регистре: %q", u)
			}
		}
	})
}
