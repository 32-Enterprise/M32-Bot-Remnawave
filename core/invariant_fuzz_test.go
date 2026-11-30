package core_test

import "testing"

// Сценарий денег под fuzz: байты задают шаги и их аргументы, инварианты те же. В CI его гоняет make fuzz,
// найденный вход ложится в testdata/fuzz и дальше идёт как обычный тест.
func FuzzMoneyInvariants(f *testing.F) {
	f.Add([]byte{0, 1, 0, 6, 1, 2, 12, 3, 40, 0, 1, 7, 2, 5, 33})
	f.Add([]byte("платёж, вебхук, покупка, подарок, возврат, часы, истечение"))
	f.Add([]byte{17, 200, 3, 3, 3, 90, 91, 92, 1, 1, 1, 250, 251, 60, 61, 62, 63, 70, 71})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 512 {
			data = data[:512]
		}
		runScenario(t, &bytePick{b: data}, len(data), "вход fuzz")
	})
}

// bytePick берёт выбор из байтов входа fuzz-теста. Байты кончились: сценарий кончился.
type bytePick struct {
	b []byte
	i int
}

func (p *bytePick) intn(n int) int {
	if p.i >= len(p.b) {
		return 0
	}
	v := int(p.b[p.i]) % n
	p.i++
	return v
}

func (p *bytePick) done() bool { return p.i >= len(p.b) }
