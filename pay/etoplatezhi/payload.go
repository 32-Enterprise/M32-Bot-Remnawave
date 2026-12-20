package etoplatezhi

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
)

// payload это платёж в ответе API и в вебхуке.
type payload struct {
	Payment struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Date   string `json:"date"` // с поясом: 2026-11-20T10:15:30+0000
		Sum    struct {
			Amount   json.Number `json:"amount"`
			Currency string      `json:"currency"`
		} `json:"sum"`
	} `json:"payment"`
	Customer struct {
		ID string `json:"id"` // customer_id из ссылки счёта: наш номер абонента
	} `json:"customer"`
}

// otherInvoice говорит, что платёж кассы относится к другому счёту с тем же payment_id: он другого абонента
// или проведён до создания платежа p. Чего нет в ответе, то не проверяется.
func (pl payload) otherInvoice(p core.Payment) bool {
	if c := pl.Customer.ID; c != "" && c != strconv.FormatInt(p.UserID, 10) {
		return true
	}
	at, err := time.Parse("2006-01-02T15:04:05-0700", pl.Payment.Date)
	return err == nil && pay.PaidBefore(at, p)
}

// kopecks отдаёт сумму: целое число копеек в рублях, дробь, пустое значение и чужая валюта это ошибка.
func (pl payload) kopecks() (int64, error) {
	n, err := strconv.ParseInt(string(pl.Payment.Sum.Amount), 10, 64)
	if err != nil || n <= 0 {
		return 0, errors.New("в ответе Это платежи нет суммы в копейках")
	}
	if c := pl.Payment.Sum.Currency; c != "" && !strings.EqualFold(c, "RUB") {
		return 0, errors.New("платёж Это платежи не в рублях")
	}
	return n, nil
}
