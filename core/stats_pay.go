package core

import (
	"context"
	"math"
	"strconv"
	"time"
)

// PayStats это показатели оплат за период. RatePct это доля оплаченных среди созданных платежей в целых процентах;
// HasRate ложно, если платежей за период не было и делить не на что.
type PayStats struct {
	PayFunnel
	RatePct int
	HasRate bool
}

// PaySummary это показатели оплат периода и того же по предыдущему периоду такой же длины. RateDelta это разница доли
// в процентных пунктах; HasDelta ложно, если доли нет в одном из периодов.
type PaySummary struct {
	Now, Prev PayStats
	PrevFrom  time.Time
	RateDelta int
	HasDelta  bool
}

func payStats(f PayFunnel) PayStats {
	s := PayStats{PayFunnel: f}
	if f.Created > 0 {
		s.HasRate = true
		s.RatePct = (f.Paid*200 + f.Created) / (f.Created * 2) // с округлением к ближайшему
	}
	return s
}

// payPeriods считает показатели оплат периода [from, to) и предыдущего периода той же длины в днях.
func (c *Core) payPeriods(ctx context.Context, from, to time.Time) (PaySummary, error) {
	days := int(math.Round(to.Sub(from).Hours() / 24))
	prevFrom := from
	if days > 0 {
		prevFrom = from.AddDate(0, 0, -days)
	} else {
		prevFrom = from.Add(-to.Sub(from))
	}
	now := c.clock.Now()
	cur, err := c.store.PayFunnel(ctx, from, to, now)
	if err != nil {
		return PaySummary{}, err
	}
	prev, err := c.store.PayFunnel(ctx, prevFrom, from, now)
	if err != nil {
		return PaySummary{}, err
	}
	out := PaySummary{Now: payStats(cur), Prev: payStats(prev), PrevFrom: prevFrom}
	if out.Now.HasRate && out.Prev.HasRate {
		out.HasDelta, out.RateDelta = true, out.Now.RatePct-out.Prev.RatePct
	}
	return out, nil
}

// summaryVars это подстановки итога дня о платежах: «оплачено из созданных», доля и разница с прошлым днём.
// Нет платежей или не с чем сравнить: прочерк.
func (p PaySummary) summaryVars() map[string]string {
	rate, delta := "-", "-"
	if p.Now.HasRate {
		rate = strconv.Itoa(p.Now.RatePct) + " %"
	}
	if p.HasDelta {
		delta = strconv.Itoa(p.RateDelta)
		if p.RateDelta > 0 {
			delta = "+" + delta
		}
	}
	return map[string]string{"paid": strconv.Itoa(p.Now.Paid), "created": strconv.Itoa(p.Now.Created), "rate": rate,
		"rate_delta": delta, "failed": strconv.Itoa(p.Now.Failed), "pending": strconv.Itoa(p.Now.Pending), "refunds": strconv.Itoa(p.Now.Refunds)}
}
