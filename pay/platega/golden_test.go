package platega

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "переписать эталоны запросов к Platega в testdata")

// golden сравнивает тело запроса к Platega с эталоном testdata/<name>.json (тот же JSON с отступами для диффа).
// С флагом -update эталон переписывается: запустите go test ./pay/platega -update и посмотрите дифф глазами.
// Вывод теста тела не печатает: в нём адрес покупателя.
func golden(t *testing.T, name string, body []byte) {
	t.Helper()
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, bytes.TrimSpace(body), "", "  "); err != nil {
		t.Fatalf("запрос для эталона %s не JSON: %v", name, err)
	}
	pretty.WriteByte('\n')
	path := filepath.Join("testdata", name+".json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, pretty.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("нет эталона %s: запустите go test ./pay/platega -update и проверьте дифф", path)
	}
	if !bytes.Equal(want, pretty.Bytes()) { // тело не печатается: в нём покупатель, разницу покажет git diff после -update
		t.Fatalf("запрос %s не совпал с эталоном: запустите go test ./pay/platega -update и посмотрите git diff", name)
	}
}

// fixture читает ответ или уведомление Platega из testdata: примеры из документации, которые разбор обязан понять.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
