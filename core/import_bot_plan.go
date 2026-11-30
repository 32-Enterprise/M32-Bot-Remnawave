package core

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Причины, по которым переезд пропускает абонента, подписку или промокод. Их видит владелец в отчёте.
const (
	botDeleted      = "удалён в боте"
	botNoID         = "нет Telegram ID и почты"
	botMailOff      = "нет Telegram ID, а вход по почте выключен"
	botMailBad      = "нет Telegram ID, почта не подходит"
	botMailNotSure  = "нет Telegram ID, почта не подтверждена"
	botDupRef       = "исходный id повторяется в бэкапе"
	botDupTg        = "Telegram ID повторяется в бэкапе"
	botDupMail      = "почта повторяется в бэкапе"
	botNegBalance   = "баланс меньше нуля"
	botBigBalance   = "баланс больше предела, перенесите вручную"
	subNoUUID       = "подписка без UUID панели"
	subNotInPanel   = "подписки нет в панели"
	subEnded        = "подписка в боте кончилась"
	subTaken        = "UUID панели уже у другого абонента"
	subOursLonger   = "у нас подписка дольше"
	subOursLive     = "у нас идёт своя подписка"
	promoUnknown    = "промокод не поддерживается: "
	promoBadCode    = "промокод: код не подходит"
	promoBadValue   = "промокод: сумма или дни вне предела"
	promoExpired    = "промокод: срок вышел"
	promoExhausted  = "промокод: активации кончились"
	promoDup        = "промокод повторяется в бэкапе"
	promoExists     = "промокод: такой код у нас уже есть"
	subDeletedState = "deleted"
)

// maxImportBalance это самый большой баланс, который переезд переносит сам: 1 000 000 ₽ в копейках. Больше похоже
// на ошибку в бэкапе, такой баланс владелец переносит вручную.
const maxImportBalance = 100_000_000

// botPlan это решения переезда, которые не зависят от нашей базы: кого из абонентов бота переносить, какую
// подписку взять и какие промокоды годятся. Считается один раз до первой транзакции.
type botPlan struct {
	users  []MigUser         // переносимые, по возрастанию исходного id; почта уже приведена к нижнему регистру
	byRef  map[int64]MigUser // переносимые по исходному id
	subs   map[int64]MigSub  // выбранная подписка по исходному id абонента
	noSub  map[int64]string  // почему у абонента подписки не будет, хотя в боте они были
	promos []MigPromo        // переносимые промокоды, код уже приведён к виду базы
	uses   map[string][]int64
}

// planBot выбирает, что переносить. Пропущенное с причиной уходит в отчёт.
//
// Из записей с одним Telegram ID (или одной почтой у абонентов без Telegram) берётся запись с меньшим исходным id:
// её бот завёл раньше, остальные пропускаются. Удалённые в выборе не участвуют.
func planBot(b MigBundle, now time.Time, mailOn bool, rep *BotImportReport) botPlan {
	p := botPlan{byRef: map[int64]MigUser{}, subs: map[int64]MigSub{}, noSub: map[int64]string{}, uses: map[string][]int64{}}
	users := slices.Clone(b.Users)
	slices.SortStableFunc(users, func(a, b MigUser) int { return cmp.Compare(a.Ref, b.Ref) })
	refs, tgs, mails := map[int64]bool{}, map[int64]bool{}, map[string]bool{}
	for _, u := range users {
		reason := ""
		switch {
		case refs[u.Ref]:
			reason = botDupRef
		case u.Deleted:
			reason = botDeleted
		case u.TgID > 0 && tgs[u.TgID]:
			reason = botDupTg
		case u.TgID <= 0:
			u.TgID = 0
			reason = mailReason(&u, mailOn, mails)
		}
		refs[u.Ref] = true
		if reason != "" {
			rep.skip(u.Ref, false, reason)
			continue
		}
		if u.TgID > 0 {
			tgs[u.TgID] = true
		} else {
			mails[u.Email] = true
		}
		p.users = append(p.users, u)
		p.byRef[u.Ref] = u
	}
	p.pickSubs(b.Subs, now)
	p.pickPromos(b, now, rep)
	return p
}

// mailReason решает судьбу абонента без Telegram: он переносится по подтверждённой почте, если у нас есть вход
// по почте. Годная почта приводится к нижнему регистру.
func mailReason(u *MigUser, mailOn bool, seen map[string]bool) string {
	if strings.TrimSpace(u.Email) == "" {
		return botNoID
	}
	if !mailOn {
		return botMailOff
	}
	email, err := NormalizeEmail(u.Email)
	switch {
	case err != nil:
		return botMailBad
	case !u.EmailVerified:
		return botMailNotSure
	case seen[email]:
		return botDupMail
	}
	u.Email = email
	return ""
}

// pickSubs выбирает каждому переносимому абоненту одну подписку: текущую, если бот её отметил, иначе с самым
// поздним сроком среди действующих (не удалённых и со сроком позже now).
func (p *botPlan) pickSubs(subs []MigSub, now time.Time) {
	byUser := map[int64][]MigSub{}
	for _, s := range subs {
		if _, ok := p.byRef[s.UserRef]; ok {
			byUser[s.UserRef] = append(byUser[s.UserRef], s)
		}
	}
	for ref, list := range byUser {
		slices.SortFunc(list, func(a, b MigSub) int { return cmp.Compare(a.Ref, b.Ref) })
		var best MigSub
		found := false
		for _, s := range list {
			if s.Current {
				best, found = s, true
				break
			}
			if s.Status != subDeletedState && s.ExpireAt.After(now) && (!found || !s.ExpireAt.Before(best.ExpireAt)) {
				best, found = s, true
			}
		}
		switch {
		case !found:
			p.noSub[ref] = subEnded
		case strings.TrimSpace(best.PanelUUID) == "":
			p.noSub[ref] = subNoUUID
		default:
			p.subs[ref] = best
		}
	}
}

// pickPromos отбирает промокоды, которые у нас будут работать так же: вид поддерживается, код подходит, сумма
// в пределах, срок не вышел и активации остались. Использования запоминаются по коду.
func (p *botPlan) pickPromos(b MigBundle, now time.Time, rep *BotImportReport) {
	promos := slices.Clone(b.Promos)
	slices.SortStableFunc(promos, func(a, b MigPromo) int { return cmp.Compare(a.Ref, b.Ref) })
	seen := map[string]bool{}
	for _, m := range promos {
		m.Code = normCode(m.Code)
		reason := promoReason(m, now)
		if reason == "" && seen[m.Code] {
			reason = promoDup
		}
		if reason != "" {
			rep.skip(m.Ref, true, reason)
			continue
		}
		seen[m.Code] = true
		p.promos = append(p.promos, m)
	}
	for _, u := range b.PromoUses {
		code := normCode(u.Code)
		if _, ok := p.byRef[u.UserRef]; ok && seen[code] && !slices.Contains(p.uses[code], u.UserRef) {
			p.uses[code] = append(p.uses[code], u.UserRef)
		}
	}
}

func promoReason(m MigPromo, now time.Time) string {
	switch {
	case m.Unsupported != "" || m.Kind != PromoMoney && m.Kind != PromoDays:
		return promoUnknown + cmp.Or(m.Unsupported, string(m.Kind), "вид не указан")
	case !promoLookRe.MatchString(m.Code):
		return promoBadCode
	case m.Value <= 0 || m.MaxUses < 0 || m.Uses < 0 || m.Kind == PromoMoney && m.Value > maxPromoMoney ||
		m.Kind == PromoDays && m.Value > maxGrantDays:
		return promoBadValue
	case !m.ExpiresAt.IsZero() && !now.Before(m.ExpiresAt):
		return promoExpired
	case m.MaxUses > 0 && m.Uses >= m.MaxUses:
		return promoExhausted
	}
	return ""
}
