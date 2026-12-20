package bot

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Абонент без Telegram в сообщениях админам подписан тем же почтовым именем, что и в панели: e01-e09, дальше e10.
func TestMentionMailName(t *testing.T) {
	for id, want := range map[int64]string{5: "e05", 12: "e12"} {
		if got := mention(core.User{ID: id}); got != want {
			t.Fatalf("абонент %d подписан %q, ждали %q", id, got, want)
		}
	}
}
