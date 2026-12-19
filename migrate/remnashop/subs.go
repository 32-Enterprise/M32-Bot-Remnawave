package remnashop

import (
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/field"
)

// sub разбирает подписку. traffic_limit у remnashop в гигабайтах, 0 и меньше значит без предела, как и у
// device_limit. Без срока или с лимитом, который не число, подписка пропускается.
func (bl *builder) sub(r *field.Rec) {
	s := core.MigSub{Ref: r.Ref, Status: strings.ToLower(r.Str("status", 32)), Trial: r.Bool("is_trial", false)}
	var ok bool
	if s.UserRef, ok = r.ID("user_id"); !ok {
		return
	}
	end, err := r.Time("expire_at")
	if err != nil || end.IsZero() {
		r.Warn("expire_at: срок не разобран, подписка пропущена")
		return
	}
	s.ExpireAt = end
	gb, err := r.Int("traffic_limit")
	if err == nil {
		s.TrafficBytes, err = field.GB(max(gb, 0))
	}
	if err != nil {
		r.Warn("traffic_limit: лимит трафика не число в пределах, подписка пропущена")
		return
	}
	dev, err := r.Int("device_limit")
	if err != nil || dev > 1_000_000 {
		r.Warn("device_limit: лимит устройств не число в пределах, подписка пропущена")
		return
	}
	s.Devices = int(max(dev, 0))
	if s.Squads, err = field.Squads(r.Vals["internal_squads"]); err != nil {
		r.Warn("internal_squads: %v, группы серверов не перенесены", err)
	}
	if u := r.Str("user_remna_id", 64); u != "" {
		if s.PanelUUID, ok = field.UUID(u); !ok {
			r.Warn("user_remna_id: не UUID, связь с панелью не перенесена")
		}
	}
	s.PanelID = r.PanelID("remnawave_user_id") // remnashop для панели 3.x хранит номер вместо UUID
	if s.SubURL = r.Str("url", 2048); s.SubURL != "" && !field.URL(s.SubURL) {
		r.Warn("url: не ссылка http или https, не перенесена")
		s.SubURL = ""
	}
	bl.b.Subs = append(bl.b.Subs, s)
}

// Награды промокодов remnashop, которых у нас нет. Денежной награды у remnashop нет вовсе.
var rewardUnsupported = map[string]string{
	"TRAFFIC":           "тип промокода TRAFFIC не поддерживается: трафик по коду",
	"DEVICES":           "тип промокода DEVICES не поддерживается: устройства по коду",
	"SUBSCRIPTION":      "тип промокода SUBSCRIPTION не поддерживается: тариф по коду",
	"PERSONAL_DISCOUNT": "тип промокода PERSONAL_DISCOUNT не поддерживается: скидок по коду нет",
	"PURCHASE_DISCOUNT": "тип промокода PURCHASE_DISCOUNT не поддерживается: скидок по коду нет",
}

// Кому доступен промокод: у нас есть только «всем» и «только новым».
var availUnsupported = map[string]string{
	"EXISTING": "промокод только для старых абонентов: такого условия нет",
	"INVITED":  "промокод только для приглашённых: такого условия нет",
}

// promo разбирает промокод. Использования считаются по promocode_activations в finish.
func (bl *builder) promo(r *field.Rec) {
	p := core.MigPromo{Ref: r.Ref, Code: r.Str("code", 64), Active: r.Bool("is_active", true)}
	if p.Code == "" {
		r.Warn("code: пустой код, промокод пропущен")
		return
	}
	reward, err := r.Int("reward")
	if err != nil || reward < 0 || reward > 1<<31-1 {
		r.Warn("reward: не число в пределах, промокод пропущен")
		return
	}
	limit, err := r.Int("max_activations")
	if err != nil || limit < 0 || limit > 1<<31-1 {
		r.Warn("max_activations: не число в пределах, промокод пропущен")
		return
	}
	p.MaxUses = int(limit)
	if p.ExpiresAt, err = r.Time("expires_at"); err != nil {
		r.Warn("expires_at: дата не разобрана, промокод пропущен")
		return
	}
	kind, avail := r.Str("reward_type", 32), r.Str("availability", 32)
	p.NewOnly = avail == "NEW"
	switch {
	case rewardUnsupported[kind] != "":
		p.Unsupported = rewardUnsupported[kind]
	case kind != "DURATION":
		p.Unsupported = "тип промокода не известен"
	case availUnsupported[avail] != "":
		p.Unsupported = availUnsupported[avail]
	case avail != "" && avail != "ALL" && avail != "NEW":
		p.Unsupported = "кому доступен промокод, не известно"
	case reward == 0:
		p.Unsupported = "промокод ничего не даёт: дней 0"
	case r.Has("max_activations") && limit == 0:
		p.Unsupported = "предел активаций 0: в боте код не работал"
	default:
		p.Kind, p.Value = core.PromoDays, reward
	}
	if p.Unsupported != "" {
		r.Warn("%s", p.Unsupported)
	}
	bl.promos[p.Ref] = len(bl.b.Promos)
	bl.b.Promos = append(bl.b.Promos, p)
}
