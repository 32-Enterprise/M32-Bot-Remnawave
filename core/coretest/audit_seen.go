package coretest

import (
	"runtime"
	"slices"
	"strings"
	"sync"
)

// auditSeen это виды действий, которые ядро записало в журнал за прогон тестов: тест сверяет их со списком
// core.AuditActions. Записи, которые тесты кладут в журнал сами, сюда не попадают.
var auditSeen sync.Map

// coreAudit это функция ядра, через которую идёт каждая запись журнала.
const coreAudit = "github.com/32-Enterprise/worker/core.(*Core).audit"

// noteAudit запоминает действие, если запись пришла из ядра.
func noteAudit(action string) {
	pcs := make([]uintptr, 16)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(3, pcs)])
	for {
		f, more := frames.Next()
		if f.Function == coreAudit {
			auditSeen.Store(action, true)
			return
		}
		if !more || !strings.HasPrefix(f.Function, "github.com/32-Enterprise/worker/") {
			return
		}
	}
}

// AuditWritten отдаёт по алфавиту виды действий, которые ядро записало в журнал фейка за этот прогон.
func AuditWritten() []string {
	var out []string
	auditSeen.Range(func(k, _ any) bool {
		out = append(out, k.(string))
		return true
	})
	slices.Sort(out)
	return out
}
