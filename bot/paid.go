package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
)

// showPaid показывает статус платежа после возврата из кассы и следующий шаг. Чужой или несуществующий платёж: меню.
func (b *Bot) showPaid(ctx context.Context, r *req, id int64) error {
	p, err := b.core.MyPayment(ctx, r.user.ID, id)
	if errors.Is(err, core.ErrNotFound) {
		return b.showMenu(ctx, r)
	}
	if err != nil {
		return err
	}
	vars := map[string]string{"amount": money(p.Amount)}
	s := Screen{Text: b.t(r, "pay.status."+string(p.Status), vars)}
	switch p.Status {
	case core.PayPending:
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.check_pay", data("pchk", p.ID))})
	case core.PayPaid:
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.sub", "sub").as(styleMain)})
	case core.PayFailed:
		s.Rows = append(s.Rows, []Button{b.topupButton(r)})
	case core.PayReview: // платить второй раз не предлагаем
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.support", "help")})
	case core.PayExpired: // деньги могли уйти: тогда разберётся поддержка
		s.Rows = append(s.Rows, []Button{b.topupButton(r), b.btn(r, "btn.support", "help")})
	}
	s.Rows = append(s.Rows, b.up(r, "paid"))
	return b.show(ctx, r, s)
}

func (b *Bot) onCheckPay(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	return b.showPaid(ctx, r, id)
}

// topupButton это «Пополнить» после неудачного счёта. Без раздела баланса пополнять на свою сумму нельзя, кнопки нет:
// новый счёт под покупку выставляется с её экрана.
func (b *Bot) topupButton(r *req) Button {
	if !b.sectionOn(r, "tp") {
		return Button{}
	}
	return b.btn(r, "btn.topup", "tp")
}
