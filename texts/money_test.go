package texts

import "testing"

// Тысячи в деньгах отделяются неразрывным пробелом: «1 000 ₽», а не «1000 ₽».
func TestMoneyThousands(t *testing.T) {
	for kop, want := range map[int64]string{
		99900:     "999 ₽",
		100000:    "1 000 ₽",
		100050:    "1 000,50 ₽",
		100000000: "1 000 000 ₽",
		-150000:   "-1 500 ₽",
	} {
		if got := Money(kop); got != want {
			t.Errorf("Money(%d) = %q, ждали %q", kop, got, want)
		}
	}
}
