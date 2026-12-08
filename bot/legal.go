package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
)

// showLegal просит согласиться с офертой и политикой текущей версии. Помощь и вопрос о платеже доступны и без согласия.
func (b *Bot) showLegal(ctx context.Context, r *req) error {
	t, on := b.core.LegalTerms()
	if !on {
		return b.showMenu(ctx, r)
	}
	var rows [][]Button
	if t.OfferURL != "" {
		rows = append(rows, []Button{{Key: "btn.legal_offer", Text: b.t(r, "btn.legal_offer", nil), URL: t.OfferURL}})
	}
	if t.PrivacyURL != "" {
		rows = append(rows, []Button{{Key: "btn.legal_privacy", Text: b.t(r, "btn.legal_privacy", nil), URL: t.PrivacyURL}})
	}
	rows = append(rows, []Button{b.btn(r, "btn.legal_accept", data("tos", t.Version)).as(stylePay)}, []Button{b.btn(r, "btn.support", "help")})
	_ = b.answer(ctx, r, "")
	return b.show(ctx, r, Screen{Photo: "legal", Text: b.t(r, "legal.ask", nil), Rows: rows})
}

// onLegal принимает согласие. Версия в кнопке та, что абонент видел: если условия сменились за это время,
// согласие не записывается и экран показывается заново с новой версией.
func (b *Bot) onLegal(ctx context.Context, r *req, d Data) error {
	if len(d.Args) != 1 {
		return b.showLegal(ctx, r)
	}
	err := b.core.AcceptLegal(ctx, r.user.ID, d.Args[0])
	if errors.Is(err, core.ErrInvalid) {
		return b.showLegal(ctx, r)
	}
	if err != nil {
		return err
	}
	r.user.LegalVersion = d.Args[0]
	link := b.takeAfterLegal(r.from.ID)
	switch link.kind {
	case "g":
		return b.claimGift(ctx, r, link.code)
	case "promo":
		if err := b.applyPromo(ctx, r, link.code); err != nil {
			if serr := b.showMenu(ctx, r); serr != nil {
				return serr
			}
			return b.fail(ctx, r, err) // поверх меню: окно или экран с кнопкой шага
		}
		return nil
	}
	return b.startMenu(ctx, r)
}

// maxAfterLegal это предел памяти для начатого до согласия: промокод или подарок из ссылки.
const maxAfterLegal = 1000

// startLink это ссылка /start, которая ждёт согласия: вид (promo или g) и код.
type startLink struct{ kind, code string }

// rememberAfterLegal запоминает промокод или подарок из ссылки, пока абонент не согласился.
func (b *Bot) rememberAfterLegal(tgID int64, link startLink) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.afterLegal == nil || len(b.afterLegal) >= maxAfterLegal {
		b.afterLegal = map[int64]startLink{}
	}
	b.afterLegal[tgID] = link
}

// takeAfterLegal отдаёт запомненную ссылку и забывает её.
func (b *Bot) takeAfterLegal(tgID int64) startLink {
	b.mu.Lock()
	defer b.mu.Unlock()
	link := b.afterLegal[tgID]
	delete(b.afterLegal, tgID)
	return link
}
