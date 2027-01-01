package bot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// onceTTL это сколько бот помнит нажатую кнопку оплаты: второй клик по той же кнопке не платит второй раз.
const onceTTL = 2 * time.Minute

// once пропускает кнопку один раз. Ядро и так не спишет за одну покупку дважды, но второй клик по старой
// кнопке «Оплатить» продлил бы подписку ещё раз: это отдельная покупка с точки зрения ядра.
// Ключ: кто нажал, в каком сообщении и что. Если действие не удалось, ключ снимает forget.
func (b *Bot) once(r *req, d Data) bool { return b.onceKey(pressKey(r.from.ID, r.msgID, d)) }

// pressID это ключ повтора ядра для одного нажатия. Telegram повторяет то же нажатие с тем же id, если бот упал
// до ответа, поэтому повтор после перезапуска ничего не купит второй раз, а новое нажатие это новое действие.
// Звать до answer: тот стирает id нажатия. Без нажатия ключа нет, и ядро откажет с ErrInvalid.
func pressID(r *req) string {
	if r.cbID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("press:" + r.cbID))
	return hex.EncodeToString(sum[:16])
}

func pressKey(who int64, msg int, d Data) string {
	return itoa(who) + ":" + strconv.Itoa(msg) + ":" + d.Act + ":" + strings.Join(d.Args, ":")
}

func (b *Bot) onceKey(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	for k, at := range b.pressed {
		if now.Sub(at) > onceTTL {
			delete(b.pressed, k)
		}
	}
	if _, seen := b.pressed[key]; seen {
		return false
	}
	b.pressed[key] = now
	return true
}

// forget снимает отметку нажатия: действие не удалось, повторный клик должен сработать.
func (b *Bot) forget(key string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pressed, key)
}

// afterPaid показывает итог действия, за которое деньги уже списаны: покупки, докупки, подарка. Экран ошибки
// дальше не предлагает «Повторить»: то же нажатие позже купило бы второй раз. Итог, который Telegram не принял
// правкой (ответ 5xx, обрыв), уходит новым сообщением, иначе абонент не узнает, что покупка прошла.
func (b *Bot) afterPaid(ctx context.Context, r *req, show func() error) error {
	r.press = ""
	err := show()
	if err == nil || r.msgID == 0 {
		return err
	}
	b.log.Warn("итог покупки не встал правкой, шлём новым сообщением", "user", r.user.ID, "err", err)
	r.msgID = 0
	return show()
}

// showTariffs показывает тарифы, которые абонент может купить: продаваемые и тариф его подписки, даже скрытый.
// Сюда ведут «Купить» и «Продлить».
func (b *Bot) showTariffs(ctx context.Context, r *req) error {
	list, err := b.core.TariffsFor(ctx, r.user.ID)
	if err != nil {
		return err
	}
	s := Screen{Photo: "buy", Text: b.t(r, "buy.tariffs", nil)}
	if len(list) == 0 {
		s.Text = b.t(r, "buy.no_tariffs", nil)
	}
	for _, t := range list {
		s.Rows = append(s.Rows, []Button{{Text: t.Name, Data: data("bt", t.ID)}})
	}
	s.Rows = append(s.Rows, b.up(r, "tariffs"))
	return b.show(ctx, r, s)
}

// onTariff показывает сроки тарифа с ценами.
func (b *Bot) onTariff(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	s := Screen{Photo: "period", Blocks: afterHeading(textBlocks(b.t(r, "buy.periods", map[string]string{"tariff": t.Name, "traffic": b.gb(r, t.TrafficBytes), "devices": b.count(r, t.Devices)})),
		table([][]tg.TableCell{b.row(r, "row.traffic", tg.HTMLToRich(b.gb(r, t.TrafficBytes))), b.row(r, "row.devices", tg.HTMLToRich(b.count(r, t.Devices)))}))}
	for _, p := range t.Periods {
		s.Rows = append(s.Rows, []Button{{Key: "btn.period", Text: b.t(r, "btn.period", map[string]string{"days": strconv.Itoa(p.Days), "price": money(p.Price)}),
			Data: data("bp", t.ID, p.Days)}})
	}
	stars, err := b.core.StarsFor30(ctx, r.user.ID, t)
	if err != nil {
		return err
	}
	if stars > 0 && b.core.CheckStarsSub(ctx, r.user.ID, t.ID) == nil {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.stars_sub", data("ss", t.ID))})
	}
	s.Rows = append(s.Rows, b.up(r, "periods"))
	return b.show(ctx, r, s)
}

// onPeriod показывает подтверждение с ценой. Денег не хватает: недостача цифрами и пополнение на разницу,
// а выбор запоминается в корзине ядра и купится сам после оплаты.
func (b *Bot) onPeriod(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	q, err := b.core.Quote(ctx, r.user.ID, id, int(days))
	if err != nil {
		return err
	}
	vars := map[string]string{"tariff": t.Name, "days": strconv.FormatInt(days, 10), "price": money(q.Price),
		"balance": money(q.Balance), "missing": money(q.Missing), "starts": b.day(r, q.StartsAt)}
	confirm, need := "buy.confirm", "buy.need"
	if q.Queued { // другой тариф при живой подписке: начнётся, когда закончится текущий
		confirm, need = "buy.queue_confirm", "buy.queue_need"
	}
	if q.Missing == 0 {
		return b.show(ctx, r, Screen{Blocks: b.priceBlocks(r, confirm, vars, false), Rows: [][]Button{
			{b.btn(r, "btn.pay_balance", data("bok", id, days, q.Price)).as(stylePay)}, b.up(r, "confirm", id)}})
	}
	if err := b.core.RememberBuy(ctx, r.user.ID, id, int(days), q.Price); err != nil {
		return err
	}
	return b.show(ctx, r, Screen{Blocks: b.priceBlocks(r, need, vars, true), Rows: [][]Button{
		{Button{Key: "btn.topup_missing", Text: b.t(r, "btn.topup_missing", vars), Data: data("tp", q.Missing)}.as(stylePay)}, b.up(r, "confirm", id)}})
}

// onBuy покупает с баланса по цене с кнопки. Повторный клик по той же кнопке получает «уже обрабатываем»,
// повтор того же нажатия после перезапуска ядро не покупает второй раз.
func (b *Bot) onBuy(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	price, ok := d.Int(2)
	if !ok {
		return b.onPeriod(ctx, r, d) // кнопка до сверки цены: покажем подтверждение с текущей ценой
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	out, err := b.core.BuyOrRemember(ctx, r.user.ID, id, int(days), price, pressID(r))
	if err != nil || out.Short != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	if errors.Is(err, core.ErrPriceChanged) {
		_ = b.fail(ctx, r, err)
		return b.onPeriod(ctx, r, d)
	}
	if out.Short != nil {
		return b.onPeriod(ctx, r, d) // баланс успел уменьшиться: покажем недостачу
	}
	if err != nil {
		return err
	}
	return b.afterPaid(ctx, r, func() error { return b.showBought(ctx, r, out.Sub) })
}

// showBought показывает итог покупки тарифа: подписка продлена или новый тариф ждёт конца текущего.
func (b *Bot) showBought(ctx context.Context, r *req, sub core.Subscription) error {
	if sub.NextTariffID != 0 {
		t, err := b.core.Tariff(ctx, sub.NextTariffID)
		if err != nil {
			return err
		}
		return b.show(ctx, r, Screen{Text: b.t(r, "buy.queued", map[string]string{"tariff": t.Name, "date": b.day(r, sub.ExpiresAt)}),
			Rows: [][]Button{{b.btn(r, "btn.sub", "sub")}, b.up(r, "bought")}})
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "buy.done", map[string]string{"date": b.day(r, sub.ExpiresAt)}),
		Rows: [][]Button{{b.btn(r, "btn.connect", "con").as(styleMain)}, b.up(r, "bought")}})
}

// priceBlocks это текст покупки с таблицей под заголовком: срок, цена, баланс и, если не хватает, недостача.
func (b *Bot) priceBlocks(r *req, key string, vars map[string]string, short bool) []tg.RichBlock {
	rows := [][]tg.TableCell{
		b.row(r, "row.term", b.tr(r, "row.days", map[string]string{"days": vars["days"]})),
		b.row(r, "row.price", tg.Bold(vars["price"])),
		b.row(r, "row.on_balance", vars["balance"]),
	}
	if short {
		rows = append(rows, b.row(r, "row.missing", tg.Bold(vars["missing"])))
	}
	return afterHeading(textBlocks(b.t(r, key, vars)), table(rows))
}
