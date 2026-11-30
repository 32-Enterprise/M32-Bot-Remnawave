package texts

import (
	"strconv"
	"strings"
)

// Money пишет копейки рублями: 25000 это «250 ₽», 25050 это «250,50 ₽», 100000 это «1 000 ₽». Тысячи отделяются
// неразрывным пробелом, чтобы сумма не рвалась на две строки. Им пишут суммы и бот, и ядро (условия автоплатежа).
func Money(kop int64) string {
	sign := ""
	if kop < 0 {
		sign, kop = "-", -kop
	}
	digits := strconv.FormatInt(kop/100, 10)
	var sb strings.Builder
	sb.WriteString(sign)
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			sb.WriteRune(' ')
		}
		sb.WriteRune(d)
	}
	if k := kop % 100; k != 0 {
		sb.WriteString("," + strconv.FormatInt(k/10, 10) + strconv.FormatInt(k%10, 10))
	}
	return sb.String() + " ₽"
}
