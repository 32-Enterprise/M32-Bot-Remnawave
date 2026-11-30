package core_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// Набор зёрен в make check: столько сценариев по столько шагов на каждом хранилище.
const (
	invSeeds = 20
	invSteps = 200
)

// Инварианты денег на случайных сценариях: несколько абонентов, зачисления и повторы вебхуков, покупки,
// докупки, промокоды, подарки, возвраты, автопродление, сдвиг часов, ручные правки, бан, рефералка.
// После каждого шага сходятся деньги, платежи, ключи повтора, сроки подписок и очередь.
// Упавший сценарий повторяется по имени: go test ./core -run 'TestMoneyInvariants/зерно_7'.
func TestMoneyInvariants(t *testing.T) {
	for seed := range uint64(invSeeds) {
		t.Run(fmt.Sprintf("зерно_%d", seed), func(t *testing.T) {
			runScenario(t, randPick{rand.New(rand.NewPCG(seed, 0x5eed))}, invSteps, fmt.Sprintf("зерно %d", seed))
		})
	}
}

// runScenario выполняет до n шагов и проверяет инварианты после каждого. На нарушении печатает,
// как повторить сценарий, номер шага и последние шаги перед ним.
func runScenario(t *testing.T, pick picker, n int, name string) {
	w := newWorld(t, pick)
	if err := w.check(); err != nil {
		t.Fatalf("%s: до первого шага: %v", name, err)
	}
	var trail []string
	passed, refused := map[string]int{}, map[string]int{}
	for i := range n {
		if pick.done() {
			break
		}
		s := w.next()
		clear(w.shrink)
		trail = append(trail, fmt.Sprintf("%d %s", i, s.name))
		err := s.run(w)
		var v *violationError
		if errors.As(err, &v) || !expected(err) {
			t.Fatalf("%s, шаг %d (%s): %v\nпоследние шаги:\n%s", name, i, s.name, err, tail(trail))
		}
		if err := w.check(); err != nil {
			t.Fatalf("%s, шаг %d (%s): %v\nпоследние шаги:\n%s", name, i, s.name, err, tail(trail))
		}
		if err != nil {
			refused[s.name+": "+err.Error()]++
		} else {
			passed[s.name]++
		}
	}
	t.Logf("%s: прошли %v\nотказы %v\nфоновые задачи %v", name, passed, refused, w.jobs)
	if err := w.checkTasks(0); err != nil {
		t.Fatalf("%s, в конце: %v", name, err)
	}
}

func tail(trail []string) string {
	return strings.Join(trail[max(0, len(trail)-15):], "\n")
}
