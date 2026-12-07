package core

import (
	"sync"
	"time"
)

// Состояния заявки после «Да», которые видит админка.
const (
	ConfirmRunning = "running" // «Да» нажато, действие ещё выполняется
	ConfirmFailed  = "failed"  // «Да» нажато, но действие не выполнилось
)

// runs помнит действия после «Да», которые ещё идут или упали: админка не перечитывает экран раньше времени
// и видит сбой. Удачное действие отсюда уходит, заявка видна как yes. В базу не пишется: после перезапуска
// заявка с «Да» видна как yes, а сбой остаётся в журнале процесса.
type runs struct {
	mu sync.Mutex
	m  map[int64]run
}

type run struct {
	at  time.Time
	err error // nil, пока действие идёт
}

// start отмечает, что действие заявки началось, и выбрасывает записи старше окна списка заявок.
func (r *runs) start(id int64, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m == nil {
		r.m = map[int64]run{}
	}
	for k, v := range r.m {
		if now.Sub(v.at) > confirmRecent {
			delete(r.m, k)
		}
	}
	r.m[id] = run{at: now}
}

// finish записывает итог: удача убирает запись, ошибка остаётся до конца окна.
func (r *runs) finish(id int64, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if v, ok := r.m[id]; ok && err != nil {
		v.err = err
		r.m[id] = v
		return
	}
	delete(r.m, id)
}

// status уточняет статус yes: running, failed с ошибкой или yes.
func (r *runs) status(id int64) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.m[id]
	switch {
	case !ok:
		return ConfirmYes, nil
	case v.err != nil:
		return ConfirmFailed, v.err
	}
	return ConfirmRunning, nil
}
