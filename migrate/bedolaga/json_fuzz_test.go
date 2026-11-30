package bedolaga

import (
	"bytes"
	"testing"
)

// Любой database.json даёт набор или понятную ошибку, без паники и не больше предела строк.
func FuzzReadJSON(f *testing.F) {
	for _, seed := range []string{
		dumpJSON(fixture[:1], "orm-1.0"),
		`{"data": {"users": [{"id": 1, "telegram_id": 5}], "x": [[{}]]}, "metadata": null}`,
		`{"data": {"subscriptions": [{"id": 1, "user_id": 1, "end_date": "2026-01-01", "connected_squads": "[\"x\"]"}]}}`,
		`{"data": {"users": [1]}}`, `{"data": []}`, `[]`, "\xef\xbb\xbf{}",
	} {
		f.Add([]byte(seed))
	}
	const maxRows = 20
	f.Fuzz(func(t *testing.T, data []byte) {
		bl := newBuilder()
		err := readJSON(bytes.NewReader(data), maxRows, bl)
		if err != nil {
			if len(err.Error()) > 300 {
				t.Fatalf("ошибка слишком длинная: %d", len(err.Error()))
			}
			return
		}
		if n := len(bl.b.Users) + len(bl.b.Subs) + len(bl.b.Promos) + len(bl.uses); n > maxRows*len(tables) {
			t.Fatalf("строк %d при пределе %d", n, maxRows)
		}
	})
}
