package bot

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// historyLines это сколько последних движений денег показывает экран баланса.
const historyLines = 10

// showBalance показывает баланс и последние движения денег.
func (b *Bot) showBalance(ctx context.Context, r *req) error {
	list, err := b.core.History(ctx, r.user.ID, historyLines)
	if err != nil {
		return err
	}
	s := Screen{Photo: "balance", Blocks: textBlocks(b.t(r, "balance.show", map[string]string{"balance": money(r.user.Balance), "history": ""})),
		Rows: [][]Button{{b.btn(r, "btn.topup", "tp").as(stylePay)}, b.up(r, "balance")}}
	if len(list) > 0 {
		rows := make([][]tg.TableCell, 0, len(list))
		for _, e := range list {
			amount := money(e.Amount)
			if e.Amount > 0 {
				amount = "+" + amount
			}
			rows = append(rows, []tg.TableCell{tg.Cell(tg.NewDateTime(date(e.CreatedAt), e.CreatedAt.Unix(), "d")), tg.Cell(amount),
				tg.Cell(b.tr(r, "reason."+string(e.Reason), nil))})
		}
		s.Blocks = append(s.Blocks, tg.NewHeading(b.tr(r, "balance.history", map[string]string{"list": ""}), 4), table(rows))
	}
	return b.show(ctx, r, s)
}

// showRef показывает реферальную ссылку и цифры приглашений: в режиме дней вместо заработанных денег полученные дни.
func (b *Bot) showRef(ctx context.Context, r *req) error {
	st, err := b.core.RefStats(ctx, r.user.ID)
	if err != nil {
		return err
	}
	link := "https://t.me/" + b.botName() + "?start=ref_" + r.user.RefCode
	s := Screen{Photo: "ref", Blocks: textBlocks(b.t(r, "ref.show", map[string]string{"link": link, "bonus": b.refBonus(r),
		"invited": strconv.Itoa(st.Invited), "bought": strconv.Itoa(st.Bought), "earned": money(st.Earned)})),
		Rows: [][]Button{{Button{Key: "btn.copy_ref", Text: b.t(r, "btn.copy_ref", nil), Copy: link}.as(styleMain)}, b.up(r, "ref")}}
	got := b.row(r, "row.earned", money(st.Earned))
	if b.core.RefReward() == core.RefRewardDays {
		got = b.row(r, "row.earned_days", strconv.Itoa(st.Days))
	}
	rows := [][]tg.TableCell{b.row(r, "row.invited", strconv.Itoa(st.Invited)), b.row(r, "row.bought", strconv.Itoa(st.Bought)), got}
	at := len(s.Blocks)
	if err := b.withdrawFriends(ctx, r, &s, &rows); err != nil {
		return err
	}
	s.Blocks = slices.Insert(s.Blocks, at, tg.RichBlock(table(rows)))
	return b.show(ctx, r, s)
}

// refBonus это строка о том, что получит пригласивший за первую оплату друга, с пустой строкой перед ней, по режиму
// бонуса: в режиме дней дни подписки из ядра (RefDays), иначе деньги из ref.first_fixed и ref.first_percent, а при
// включённом выводе ещё и что их можно вывести. Ничего нет: строки нет.
func (b *Bot) refBonus(r *req) string {
	if b.core.RefReward() == core.RefRewardDays {
		if days := b.core.RefDays(); days > 0 {
			return "\n\n" + b.t(r, "ref.bonus_days", map[string]string{"days": strconv.Itoa(days)})
		}
		return ""
	}
	fixed, pct := b.cfg.Int("ref.first_fixed"), b.cfg.Int("ref.first_percent")
	vars := map[string]string{"amount": money(fixed), "percent": strconv.FormatInt(pct, 10)}
	key := ""
	switch {
	case fixed > 0 && pct > 0:
		key = "ref.bonus_both"
	case fixed > 0:
		key = "ref.bonus_fixed"
	case pct > 0:
		key = "ref.bonus_percent"
	default:
		return ""
	}
	text := "\n\n" + b.t(r, key, vars)
	if b.core.WithdrawOn() {
		text += " " + b.t(r, "ref.bonus_withdraw", nil)
	}
	return text
}

func (b *Bot) onPromoAsk(ctx context.Context, r *req, _ Data) error {
	if err := b.core.Need(core.FeaturePromo); err != nil {
		return err
	}
	b.expect(r, waitPromo)
	return b.show(ctx, r, Screen{Text: b.t(r, "promo.ask", nil), Rows: [][]Button{b.cancel(r, waitPromo)}})
}

func (b *Bot) onPromoInput(ctx context.Context, r *req, _ wait, text string) error {
	return b.applyPromo(ctx, r, text)
}

// applyPromo применяет код и пишет, что он дал. Зовут ввод кода и ссылка promo_.
func (b *Bot) applyPromo(ctx context.Context, r *req, code string) error {
	p, err := b.core.ApplyPromo(ctx, r.user.ID, code)
	if err != nil {
		return err
	}
	text := b.t(r, "promo.days", map[string]string{"days": strconv.FormatInt(p.Value, 10)})
	if p.Kind == core.PromoMoney {
		text = b.t(r, "promo.money", map[string]string{"amount": money(p.Value)})
	}
	if err := b.say(ctx, r.chatID, text); err != nil {
		return err
	}
	if r.user, err = b.core.UserByTg(ctx, r.from.ID); err != nil {
		return err
	}
	return b.showMenu(ctx, r)
}

// showLangs показывает языки, на которых у бота есть тексты.
func (b *Bot) showLangs(ctx context.Context, r *req) error {
	if err := b.core.Need(core.FeatureLang); err != nil {
		return err
	}
	s := Screen{Photo: "lang", Text: b.t(r, "lang.choose", nil)}
	var row []Button
	for _, l := range b.tx.Langs() {
		row = append(row, Button{Text: strings.ToUpper(l), Data: data("ln", l)})
	}
	s.Rows = append(s.Rows, row, b.up(r, "langs"))
	return b.show(ctx, r, s)
}

func (b *Bot) onLang(ctx context.Context, r *req, d Data) error {
	if len(d.Args) != 1 {
		return core.ErrInvalid
	}
	if err := b.core.SetLang(ctx, r.user.ID, d.Args[0]); err != nil {
		return err
	}
	r.lang = d.Args[0]
	return b.showMenu(ctx, r)
}
