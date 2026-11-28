package bot

import (
	"context"
	"errors"

	"github.com/bini69-oi/worker/core"
)

// showLegal просит согласиться с офертой и политикой текущей версии. Помощь и вопрос о платеже доступны и без согласия.
func (b *Bot) showLegal(ctx context.Context, r *req) error {
	t, on := b.core.LegalTerms()
	if !on {
		return b.showMenu(ctx, r)
	}
	var rows [][]Button
	if t.OfferURL != "" {
		rows = append(rows, []Button{{Text: b.t(r, "btn.legal_offer", nil), URL: t.OfferURL}})
	}
	if t.PrivacyURL != "" {
		rows = append(rows, []Button{{Text: b.t(r, "btn.legal_privacy", nil), URL: t.PrivacyURL}})
	}
	rows = append(rows, []Button{b.btn(r, "btn.legal_accept", data("tos", t.Version))}, []Button{b.btn(r, "btn.support", "help")})
	_ = b.answer(ctx, r, "")
	return b.show(ctx, r, Screen{Text: b.t(r, "legal.ask", nil), Rows: rows})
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
	return b.showMenu(ctx, r)
}
