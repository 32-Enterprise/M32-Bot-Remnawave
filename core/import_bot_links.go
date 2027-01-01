package core

import (
	"errors"
	"time"
)

// referral ставит связь «кто привёл» абоненту, которого переезд завёл или дополнил, если пригласивший тоже
// переносится и уже есть у нас. Своя связь у абонента остаётся, сам себя и друг друга не приглашают. Бонусы
// за прошлое не начисляются: связь даёт пригласившему только будущие проценты с покупок.
func (r *botRun) referral(tx Tx, m MigUser, rep *BotImportReport, _ time.Time) error {
	inviter, ok := r.plan.byRef[m.ReferrerRef]
	if !ok || m.ReferrerRef == m.Ref {
		return nil
	}
	if fresh, err := r.userMarked(tx, botMarkNew, m); err != nil || !fresh {
		return err
	}
	u, err := r.ours(tx, m)
	if err != nil || u.ReferrerID != 0 {
		return err
	}
	ref, err := r.ours(tx, inviter)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil // пригласившего переезд пропустил
	case err != nil:
		return err
	case ref.ID == u.ID || ref.ReferrerID == u.ID:
		return nil
	}
	if err := tx.SetReferrer(u.ID, ref.ID); err != nil {
		return err
	}
	rep.Referrals++
	return nil
}

// promo переносит промокод с остатком активаций и отмечает его использованным у перенесённых абонентов, которые
// им пользовались: второй раз они тот же код не активируют. Код без предела активаций (и код на дни с пределом
// больше promo.days_max_uses) переносится выключенным: у нас такие коды не сохраняются (savePromoTx), включит
// его админ, задав предел.
func (r *botRun) promo(tx Tx, m MigPromo, rep *BotImportReport, now time.Time) error {
	key := r.promoKey(m)
	done, err := marked(tx, botMark, key, r.key(m.Ref, true), func() error {
		_, err := tx.Promo(m.Code)
		return err
	})
	if err != nil || done {
		if done {
			rep.skip(m.Ref, true, skipImported)
		}
		return err
	}
	if _, err := tx.Promo(m.Code); err == nil {
		rep.skip(m.Ref, true, promoExists)
		return nil
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	users, err := r.promoUsers(tx, m.Code)
	if err != nil {
		return err
	}
	p := Promo{Code: m.Code, Kind: m.Kind, Value: m.Value, NewOnly: m.NewOnly, ExpiresAt: m.ExpiresAt, Active: m.Active, CreatedAt: now}
	if m.MaxUses > 0 {
		p.MaxUses = m.MaxUses - m.Uses + len(users)
	}
	if p.Active && (p.MaxUses == 0 || p.Kind == PromoDays && int64(p.MaxUses) > r.c.cfg.Int("promo.days_max_uses")) {
		p.Active = false
		rep.PromosOff++
	}
	if p.ID, err = tx.SavePromo(p); err != nil {
		return err
	}
	for _, id := range users {
		if err := tx.UsePromo(p.ID, id, now); err != nil {
			return err
		}
	}
	rep.Promos++
	rep.PromoUses += len(users)
	return mark(tx, botMark, key, now)
}

// promoUsers это наши абоненты, которые в боте пользовались кодом, без повторов.
func (r *botRun) promoUsers(tx Tx, code string) ([]int64, error) {
	var out []int64
	seen := map[int64]bool{}
	for _, ref := range r.plan.uses[code] {
		u, err := r.ours(tx, r.plan.byRef[ref])
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !seen[u.ID] {
			seen[u.ID] = true
			out = append(out, u.ID)
		}
	}
	return out, nil
}
