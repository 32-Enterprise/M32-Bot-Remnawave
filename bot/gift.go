package bot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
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
	s := Screen{Photo: "gifts", Text: b.t(r, "gift.tariffs", nil)}
	if len(list) == 0 {
		s.Text = b.t(r, "buy.no_tariffs", nil)
	}
	for _, t := range list {
		s.Rows = append(s.Rows, []Button{{Text: t.Name, Data: data("gt", t.ID)}})
	}
	s.Rows = append(s.Rows, []Button{b.btn(r, "btn.gift_mine", "gl")}, b.up(r, "gift_tariffs"))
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
		s.Rows = append(s.Rows, []Button{{Key: "btn.period", Text: b.t(r, "btn.period", map[string]string{"days": strconv.Itoa(p.Days), "price": money(p.Price)}),
			Data: data("gp", t.ID, p.Days)}})
	}
	s.Rows = append(s.Rows, b.up(r, "gift_periods"))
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
	back := b.up(r, "gift_confirm", id)
	if q.Missing == 0 {
		return b.show(ctx, r, Screen{Blocks: b.priceBlocks(r, "gift.confirm", vars, false), Rows: [][]Button{
			{b.btn(r, "btn.gift_pay", data("gok", id, days, q.Price)).as(stylePay)}, back}})
	}
	return b.show(ctx, r, Screen{Blocks: b.priceBlocks(r, "gift.need", vars, true), Rows: [][]Button{
		{Button{Key: "btn.topup_missing", Text: b.t(r, "btn.topup_missing", vars), Data: data("tp", q.Missing)}.as(stylePay)}, back}})
}

// onGiftBuy покупает подарок по цене с кнопки. Цена изменилась или кнопка старая, без цены: ничего не списано,
// подтверждение показывается заново с текущей ценой. Повторный клик по той же кнопке получает «уже обрабатываем».
// Ссылка уходит отдельным сообщением: экран потом правится, а ссылка в базе не хранится и показывается один раз.
func (b *Bot) onGiftBuy(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	price, ok := d.Int(2)
	if !ok {
		return b.onGiftPeriod(ctx, r, d)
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
	out, err := b.core.BuyGift(ctx, r.user.ID, id, int(days), price, key)
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	if errors.Is(err, core.ErrPriceChanged) {
		_ = b.fail(ctx, r, err)
		return b.onGiftPeriod(ctx, r, d)
	}
	if err != nil {
		return err
	}
	if out.Short != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
		return b.onGiftPeriod(ctx, r, d) // баланс успел уменьшиться: покажем недостачу
	}
	r.press = "" // подарок куплен: повтор нажатия после ошибки ниже купил бы второй, а ссылка есть в «Мои подарки»
	link := b.giftLink(out.Code)
	if err := b.say(ctx, r.chatID, b.t(r, "gift.done", map[string]string{"link": link, "ttl": strconv.Itoa(b.core.GiftTTLDays())})); err != nil {
		return err
	}
	var uerr error
	if r.user, uerr = b.core.UserByTg(ctx, r.from.ID); uerr != nil {
		return uerr
	}
	return b.afterPaid(ctx, r, func() error { return b.showMenu(ctx, r) })
}

// claimGift отдаёт подарок по ссылке g_<код>: итог экраном, ошибка текстом с кодом и меню.
func (b *Bot) claimGift(ctx context.Context, r *req, code string) error {
	got, err := b.core.ClaimGift(ctx, r.user.ID, code)
	if err != nil {
		return b.fail(ctx, r, err)
	}
	key, btn := "gift.claimed", b.btn(r, "btn.connect", "con")
	if got.Queued {
		key, btn = "gift.claimed_queued", b.btn(r, "btn.sub", "sub")
	}
	return b.show(ctx, r, Screen{Text: b.t(r, key, map[string]string{"tariff": got.TariffName,
		"days": strconv.Itoa(got.Gift.Days), "date": b.day(r, got.Sub.ExpiresAt)}),
		Rows: [][]Button{{btn}, b.up(r, "gift_claimed")}})
}

// newKey делает случайный ключ повтора для одного нажатия: 32 знака.
func newKey() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", errors.New("нет случайных байт")
	}
	return strings.ToLower(hex.EncodeToString(raw)), nil
}

// showMyGifts показывает подарки, которые ждут получателя: показать ссылку заново или вернуть деньги.
func (b *Bot) showMyGifts(ctx context.Context, r *req) error {
	list, err := b.core.MyGifts(ctx, r.user.ID)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "gift.mine", nil)}
	now := b.now()
	for _, g := range list {
		if g.Status(now) != "open" {
			continue
		}
		t, err := b.core.Tariff(ctx, g.TariffID)
		if err != nil {
			return err
		}
		s.Rows = append(s.Rows, []Button{
			{Key: "btn.gift_show", Text: b.t(r, "btn.gift_show", map[string]string{"tariff": t.Name, "days": strconv.Itoa(g.Days)}), Data: data("gs", g.ID)},
			b.btn(r, "btn.gift_back", data("gr", g.ID))})
	}
	if len(s.Rows) == 0 {
		s.Text = b.t(r, "gift.mine_empty", nil)
	}
	s.Rows = append(s.Rows, b.up(r, "gift_mine"))
	return b.show(ctx, r, s)
}

// onGiftShow присылает ссылку подарка заново отдельным сообщением.
func (b *Bot) onGiftShow(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	code, g, err := b.core.GiftCode(ctx, r.user.ID, id)
	if err != nil {
		return err
	}
	link := b.giftLink(code)
	if link == "" {
		return core.ErrInternal
	}
	return b.say(ctx, r.chatID, b.t(r, "gift.again", map[string]string{"link": link, "date": b.day(r, g.ExpiresAt)}))
}

// onGiftBack возвращает деньги за подарок, который ещё не забрали.
func (b *Bot) onGiftBack(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	g, err := b.core.CancelGift(ctx, r.user.ID, id)
	if err != nil {
		return err
	}
	if err := b.say(ctx, r.chatID, b.t(r, "gift.returned", map[string]string{"amount": money(g.Price)})); err != nil {
		return err
	}
	if r.user, err = b.core.UserByTg(ctx, r.from.ID); err != nil {
		return err
	}
	return b.showMyGifts(ctx, r)
}
