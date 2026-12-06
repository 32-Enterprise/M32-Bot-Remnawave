package core_test

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// TestMain после всех тестов ядра сверяет журнал со списком core.AuditActions: каждое действие, которое ядро
// записало в журнал фейка за прогон, есть в списке. На полном прогоне ещё и каждое своё действие из списка
// хоть раз записано: лишнее в списке значит, что действие переименовали или убрали. Проверка идёт на фейке:
// он видит, что запись пришла из ядра, а не из теста.
func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 && !onSQLite() {
		if bad := auditMismatch(); bad != "" {
			fmt.Fprintln(os.Stderr, bad)
			code = 1
		}
	}
	os.Exit(code)
}

// testKinds это виды заявок, которые подключают сами тесты через OnApproved.
var testKinds = []string{"export", "broadcast"}

func auditMismatch() string {
	listed := core.AuditActions()
	written := coretest.AuditWritten()
	var unlisted, stale []string
	for _, a := range written {
		_, kind, composite := strings.Cut(a, ":")
		if strings.HasPrefix(a, "denied:") || (composite && slices.Contains(testKinds, kind)) {
			continue
		}
		if !slices.Contains(listed, a) {
			unlisted = append(unlisted, a)
		}
	}
	if f := flag.Lookup("test.run"); f != nil && f.Value.String() == "" {
		for _, a := range listed {
			if !strings.Contains(a, ":") && !slices.Contains(written, a) {
				stale = append(stale, a)
			}
		}
	}
	var out []string
	if len(unlisted) > 0 {
		out = append(out, "ядро пишет в журнал действия, которых нет в core.AuditActions: "+strings.Join(unlisted, " "))
	}
	if len(stale) > 0 {
		out = append(out, "в core.AuditActions действия, которых ядро ни разу не записало: "+strings.Join(stale, " "))
	}
	return strings.Join(out, "\n")
}

// Список действий журнала без повторов и по алфавиту: по нему админка сверяет свои подписи.
func TestAuditActionsList(t *testing.T) {
	list := core.AuditActions()
	if !slices.IsSorted(list) || len(slices.Compact(slices.Clone(list))) != len(list) {
		t.Fatalf("список не по алфавиту или с повторами: %v", list)
	}
	for _, a := range []string{"login", "setting.set", "request:setting", "approve:bot_token", "reject:login"} {
		if !slices.Contains(list, a) {
			t.Errorf("нет действия %s", a)
		}
	}
}
