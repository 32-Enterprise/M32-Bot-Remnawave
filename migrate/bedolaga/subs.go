package bedolaga

import (
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/field"
)

// sub разбирает подписку. Без срока или с лимитом, который не число, подписка пропускается: срок и лимиты
// неоткуда угадать. Плохие UUID, номер пользователя панели, ссылка и группы серверов не переносятся, подписка остаётся.
func (bl *builder) sub(r *field.Rec) {
	var ok bool
	if r.Ref, ok = r.ID("id"); !ok {
		return
	}
	s := core.MigSub{Ref: r.Ref, Status: strings.ToLower(r.Str("status", 32))}
	if s.UserRef, ok = r.ID("user_id"); !ok {
		return
	}
	s.Trial = r.Bool("is_trial", false) || s.Status == "trial"
	end, err := r.Time("end_date")
	if err != nil || end.IsZero() {
		r.Warn("end_date: срок не разобран, подписка пропущена")
		return
	}
	s.ExpireAt = end
	gb, err := r.Int("traffic_limit_gb")
	if err == nil {
		s.TrafficBytes, err = field.GB(gb)
	}
	if err != nil {
		r.Warn("traffic_limit_gb: лимит трафика не число в пределах, подписка пропущена")
		return
	}
	dev, err := r.Int("device_limit")
	if err != nil || dev < 0 || dev > 1_000_000 {
		r.Warn("device_limit: лимит устройств не число в пределах, подписка пропущена")
		return
	}
	s.Devices = int(dev)
	if s.Squads, err = field.Squads(r.Vals["connected_squads"]); err != nil {
		r.Warn("connected_squads: %v, группы серверов не перенесены", err)
	}
	s.PanelUUID = panelUUID(r, "remnawave_uuid")
	s.PanelID = r.PanelID("remnawave_id")
	s.ShortUUID = r.Str("remnawave_short_uuid", 64)
	if strings.ContainsFunc(s.ShortUUID, func(c rune) bool { return c <= ' ' }) {
		r.Warn("remnawave_short_uuid: не идентификатор, не перенесён")
		s.ShortUUID = ""
	}
	if s.SubURL = r.Str("subscription_url", 2048); s.SubURL != "" && !field.URL(s.SubURL) {
		r.Warn("subscription_url: не ссылка http или https, не перенесена")
		s.SubURL = ""
	}
	bl.b.Subs = append(bl.b.Subs, s)
}

// panelUUID читает UUID пользователя панели. Не UUID: предупреждение и пусто.
func panelUUID(r *field.Rec, col string) string {
	s := r.Str(col, 64)
	if s == "" {
		return ""
	}
	u, ok := field.UUID(s)
	if !ok {
		r.Warn("%s: не UUID, связь с панелью не перенесена", col)
	}
	return u
}

// Виды промокодов Bedolaga, которых у нас нет, и почему.
var promoUnsupported = map[string]string{
	"trial_subscription": "тип промокода trial_subscription не поддерживается: пробная подписка по коду",
	"promo_group":        "тип промокода promo_group не поддерживается: промогрупп нет",
	"discount":           "тип промокода discount не поддерживается: скидок по коду нет",
	"balance_and_days":   "тип промокода balance_and_days не поддерживается: деньги и дни одним кодом",
}

// promo разбирает промокод. Неподдерживаемый вид переносится в набор с причиной, ядро его не заведёт.
func (bl *builder) promo(r *field.Rec) {
	var ok bool
	if r.Ref, ok = r.ID("id"); !ok {
		return
	}
	p := core.MigPromo{Ref: r.Ref, Code: r.Str("code", 64), Active: r.Bool("is_active", true),
		NewOnly: r.Bool("first_purchase_only", false)}
	if p.Code == "" {
		r.Warn("code: пустой код, промокод пропущен")
		return
	}
	nums := map[string]int64{}
	for _, col := range []string{"balance_bonus_kopeks", "subscription_days", "traffic_gb", "max_uses", "current_uses"} {
		n, err := r.Int(col)
		if err != nil || n < 0 || (col != "balance_bonus_kopeks" && n > 1<<31-1) {
			r.Warn("%s: не число в пределах, промокод пропущен", col)
			return
		}
		nums[col] = n
	}
	var err error
	if p.ExpiresAt, err = r.Time("valid_until"); err != nil {
		r.Warn("valid_until: дата не разобрана, промокод пропущен")
		return
	}
	p.Uses = int(nums["current_uses"])
	p.MaxUses = int(nums["max_uses"])
	kind := strings.ToLower(r.Str("type", 50))
	switch {
	case kind == "balance":
		p.Kind, p.Value = core.PromoMoney, nums["balance_bonus_kopeks"]
	case kind == "subscription_days":
		p.Kind, p.Value = core.PromoDays, nums["subscription_days"]
	case promoUnsupported[kind] != "":
		p.Unsupported = promoUnsupported[kind]
	default:
		p.Unsupported = "тип промокода не известен"
	}
	switch {
	case p.Kind != "" && p.Value == 0:
		p.Kind, p.Unsupported = "", "промокод ничего не даёт: сумма или дни 0"
	case p.Kind != "" && p.MaxUses == 0: // у Bedolaga предел 0 значит, что код не срабатывал ни разу
		p.Kind, p.Unsupported = "", "предел использований 0: в боте код не работал"
	}
	if p.Kind == core.PromoDays && nums["traffic_gb"] > 0 {
		r.Warn("traffic_gb: трафик по промокоду не переносится, переносятся только дни")
	}
	if p.Unsupported != "" {
		p.Value = 0
		r.Warn("%s", p.Unsupported)
	}
	bl.promos[p.Ref] = p.Code
	bl.b.Promos = append(bl.b.Promos, p)
}
