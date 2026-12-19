package texts

import (
	"strconv"
	"strings"
)

// Money пишет копейки рублями: 25000 это «250 ₽», 25050 это «250,50 ₽», 100000 это «1 000 ₽». Тысячи отделяются
// неразрывным пробелом, чтобы сумма не рвалась на две строки. Им пишут суммы и бот, и ядро (условия автоплатежа).
func Money(kop int64) string { return Decimal(kop) + " ₽" }

// Decimal пишет сумму в сотых долях валюты числом, как Money, но без знака рубля: 299 центов это «2,99».
func Decimal(minor int64) string {
	sign := ""
	if minor < 0 {
		sign, minor = "-", -minor
	}
	digits := strconv.FormatInt(minor/100, 10)
	var sb strings.Builder
	sb.WriteString(sign)
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			sb.WriteRune(' ')
		}
		sb.WriteRune(d)
	}
	if k := minor % 100; k != 0 {
		sb.WriteString("," + strconv.FormatInt(k/10, 10) + strconv.FormatInt(k%10, 10))
	}
	return sb.String()
}
