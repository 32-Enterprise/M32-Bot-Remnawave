package core

import "time"

// clockSlack это запас на расхождение часов кассы и сервера.
const clockSlack = 5 * time.Minute

// PaidBefore говорит, что касса приняла оплату до создания платежа (с запасом на расхождение часов):
// это оплата другого счёта с тем же номером заказа. Неизвестное время (ноль) ничего не доказывает.
func PaidBefore(at time.Time, p Payment) bool {
	return !at.IsZero() && !p.CreatedAt.IsZero() && at.Before(p.CreatedAt.Add(-clockSlack))
}
