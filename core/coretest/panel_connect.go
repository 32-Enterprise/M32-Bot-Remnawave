package coretest

import "time"

// Connect отмечает первое подключение абонента, как его запоминает панель: дальше Get отдаёт это время.
func (p *Panel) Connect(ref string, at time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.seen[ref]; !ok {
		p.seen[ref] = at
	}
}
