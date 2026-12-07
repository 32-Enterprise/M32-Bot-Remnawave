package core

import "time"

// DayEnd отдаёт последнюю секунду дня ГГГГ-ММ-ДД по поясу сервера (summary.tz): срок «до даты включительно»
// один для всех, в каком бы поясе ни сидел админ.
func (c *Core) DayEnd(day string) (time.Time, error) {
	d, err := time.ParseInLocation(time.DateOnly, day, c.Location())
	if err != nil {
		return time.Time{}, ErrInvalid
	}
	return d.AddDate(0, 0, 1).Add(-time.Second), nil
}

// DayOf отдаёт день момента t по поясу сервера, ГГГГ-ММ-ДД. Нулевое время: пустая строка.
func (c *Core) DayOf(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(c.Location()).Format(time.DateOnly)
}
