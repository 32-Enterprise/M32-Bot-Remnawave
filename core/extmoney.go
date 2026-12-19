package core

import "github.com/32-Enterprise/worker/texts"

// extMoney это сумма в валюте кассы (ExtAmount, возврат) для тревоги админам. Рубли идут копейками: их бот пишет
// рублями, как amount. Другую валюту рублями писать нельзя, она идёт готовой строкой с кодом: звёзды Telegram целыми,
// остальное в сотых долях, как считает касса Stripe.
func extMoney(n int64, currency string) string {
	switch currency {
	case "", "RUB":
		return itoa(n)
	case "XTR":
		return itoa(n) + " XTR"
	}
	return texts.Decimal(n) + " " + currency
}
