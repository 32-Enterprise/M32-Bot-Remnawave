package bot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// htmlSenders это файлы, которым можно слать обычные HTML-сообщения: всё они пишут админам и в группу поддержки.
// Абонент получает только Rich-сообщения через show, send и say.
var htmlSenders = map[string]string{
	"notify_admin.go": "уведомления и подтверждения админам",
	"support.go":      "карточка абонента в группе поддержки",
	"group.go":        "ответы в группе админов",
	"group_state.go":  "пробное сообщение в тему группы админов",
}

func TestSubscriberGetsOnlyRich(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || htmlSenders[f] != "" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "api.SendMessage(") || strings.Contains(string(src), `ParseMode: "HTML"`) {
			t.Errorf("%s шлёт обычное HTML-сообщение: абоненту только Rich через show, send или say", f)
		}
	}
}
