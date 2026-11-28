package bot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"github.com/bini69-oi/worker/core"
)

// giftLink собирает ссылку подарка. Имя бота ещё не известно: ссылки нет, и отдавать подарок нельзя.
func (b *Bot) giftLink(code string) string {
	name := b.botName()
	if name == "" {
		return ""
	}
	return "https://t.me/" + name + "?start=g_" + code
}

// showGiftTariffs показывает тарифы, из которых можно сделать подарок.
func (b *Bot) showGiftTariffs(ctx context.Context, r *req) error {
	if !b.cfg.Bool("gifts.enabled") {
		return core.ErrGiftOff
	}
	list, err := b.core.Tariffs(ctx)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "gift.tariffs", nil)}
	if len(list) == 0 {
		s.Text = b.t(r, "buy.no_tariffs", nil)
	}
	for _, t := range list {
		s.Rows = append(s.Rows, []Button{{Text: t.Name, Data: data("gt", t.ID)}})
	}
	s.Rows = append(s.Rows, b.back(r, "m"))
	return b.show(ctx, r, s)
}

// onGiftTariff показывает сроки тарифа с ценами.
func (b *Bot) onGiftTariff(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "gift.periods", map[string]string{"tariff": t.Name})}
	for _, p := range t.Periods {
		s.Rows = append(s.Rows, []Button{{Text: b.t(r, "btn.period", map[string]string{"days": strconv.Itoa(p.Days), "price": money(p.Price)}),
			Data: data("gp", t.ID, p.Days)}})
	}
	s.Rows = append(s.Rows, b.back(r, "gf"))
	return b.show(ctx, r, s)
}

// onGiftPeriod показывает подтверждение с ценой. Денег не хватает: недостача и пополнение на разницу.
func (b *Bot) onGiftPeriod(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	q, err := b.core.GiftQuote(ctx, r.user.ID, id, int(days))
	if err != nil {
		return err
	}
	vars := map[string]string{"tariff": t.Name, "days": strconv.FormatInt(days, 10), "price": money(q.Price),
		"balance": money(q.Balance), "missing": money(q.Missing)}
	back := b.back(r, data("gt", id))
	if q.Missing == 0 {
		return b.show(ctx, r, Screen{Text: b.t(r, "gift.confirm", vars), Rows: [][]Button{
			{b.btn(r, "btn.gift_pay", data("gok", id, days))}, back}})
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "gift.need", vars), Rows: [][]Button{
		{{Text: b.t(r, "btn.topup_missing", vars), Data: data("tp", q.Missing)}}, back}})
}

// onGiftBuy покупает подарок. Повторный клик по той же кнопке получает «уже обрабатываем». Ссылка уходит отдельным
// сообщением: экран потом правится, а ссылка в базе не хранится и показывается один раз.
func (b *Bot) onGiftBuy(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	if b.botName() == "" {
		return core.ErrInternal // без имени бота ссылку подарка не собрать, а деньги списывать нельзя
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	key, err := newKey()
	if err != nil {
		return err
	}
	out, err := b.core.BuyGift(ctx, r.user.ID, id, int(days), key)
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
		return err
	}
	if out.Short != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
		return b.onGiftPeriod(ctx, r, d) // баланс успел уменьшиться: покажем недостачу
	}
	link := b.giftLink(out.Code)
	if err := b.say(ctx, r.chatID, b.t(r, "gift.done", map[string]string{"link": link, "ttl": strconv.Itoa(b.core.GiftTTLDays())})); err != nil {
		return err
	}
	var uerr error
	if r.user, uerr = b.core.UserByTg(ctx, r.from.ID); uerr != nil {
		return uerr
	}
	return b.showMenu(ctx, r)
}

// claimGift отдаёт подарок по ссылке g_<код>: итог экраном, ошибка текстом с кодом и меню.
func (b *Bot) claimGift(ctx context.Context, r *req, code string) error {
	got, err := b.core.ClaimGift(ctx, r.user.ID, code)
	if err != nil {
		_ = b.fail(ctx, r, err)
		return b.showMenu(ctx, r)
	}
	key, btn := "gift.claimed", b.btn(r, "btn.connect", "con")
	if got.Queued {
		key, btn = "gift.claimed_queued", b.btn(r, "btn.sub", "sub")
	}
	return b.show(ctx, r, Screen{Text: b.t(r, key, map[string]string{"tariff": got.TariffName,
		"days": strconv.Itoa(got.Gift.Days), "date": date(got.Sub.ExpiresAt)}),
		Rows: [][]Button{{btn}, b.back(r, "m")}})
}

// newKey делает случайный ключ повтора для одного нажатия: 32 знака.
func newKey() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", errors.New("нет случайных байт")
	}
	return strings.ToLower(hex.EncodeToString(raw)), nil
}
