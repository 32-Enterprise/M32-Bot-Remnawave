package core

import (
	"context"
	"sort"
	"strings"
	"time"
)

// GatewayState это касса для экрана: включена ли, заполнены ли ключи, порядок, последняя оплата и ждущие платежи.
type GatewayState struct {
	Name       string
	Title      string
	Enabled    bool
	Configured bool // ключи заполнены
	Sort       int64
	LastPaidAt time.Time // нулевое время, если оплат ещё не было
	Pending    int
}

// GatewayStates отдаёт состояние всех касс. Только владелец.
func (c *Core) GatewayStates(ctx context.Context, actor Actor) ([]GatewayState, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "gateway.list"); err != nil {
		return nil, err
	}
	stats, err := c.store.GatewayStats(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]GatewayState, 0, len(c.gateways))
	for _, g := range c.gateways {
		n := g.Name()
		st := stats[n]
		out = append(out, GatewayState{Name: n, Title: c.cfg.String(n + ".title"), Enabled: c.cfg.Bool(n + ".enabled"),
			Configured: g.Configured(), Sort: c.cfg.Int(n + ".sort"), LastPaidAt: st.LastPaidAt, Pending: st.Pending})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out, nil
}

// checkGatewayKeys не даёт включить кассу без ключей: абонент увидел бы кассу, которая не работает.
func (c *Core) checkGatewayKeys(p settingPayload) error {
	name, ok := strings.CutSuffix(p.Key, ".enabled")
	if !ok || p.Reset || p.Value != "true" {
		return nil
	}
	if g, found := c.gateway(name); found && !g.Configured() {
		return ErrNoKeys
	}
	return nil
}

// checkGatewayLimits не даёт минимуму кассы стать больше максимума: такая касса не приняла бы ни одной суммы.
// Ноль и сброс значат «без предела».
func checkGatewayLimits(p settingPayload, cfg Config) error {
	name, ok := strings.CutSuffix(p.Key, ".min")
	if !ok {
		if name, ok = strings.CutSuffix(p.Key, ".max"); !ok {
			return nil
		}
	}
	view := draftConfig{base: cfg, over: map[string]string{p.Key: p.Value}}
	low, high := view.Int(name+".min"), view.Int(name+".max")
	if low > 0 && high > 0 && low > high {
		return WithDetail(ErrBadSetting, "минимум "+moneyText(low)+" больше максимума "+moneyText(high)+
			": касса не примет ни одной суммы")
	}
	return nil
}
