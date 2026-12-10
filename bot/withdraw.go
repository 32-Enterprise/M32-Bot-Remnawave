package bot

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Вывод денег за друзей из «Друзей»: «Вывести», сумма сообщением или кнопкой «Всё», реквизиты сообщением,
// проверка заявки и «Отправить заявку». Заявку создаёт нажатие: у него есть ключ повтора ядра (pressID).

// withdrawShown это сколько решённых заявок показывает экран «Друзья».
const withdrawShown = 3

// maxWithdrawRub это предел суммы, которую бот вообще разбирает: защита от опечатки. Настоящий предел это
// «можно вывести» из ядра.
const maxWithdrawRub = 10_000_000

// withdrawDraft это заявка между реквизитами и кнопкой «Отправить заявку». Живёт как ожидание ввода (waitTTL)
// и только в памяти: реквизиты не пишутся ни в базу до заявки, ни в логи.
type withdrawDraft struct {
	amount  int64
	details string
	until   time.Time
}

// withdrawFriends дописывает в «Друзья» вывод: строки «Можно вывести» и «Станет доступно позже» (бонусы на удержании
// с ближайшей датой), открытую заявку с «Отменить заявку» или
// «Вывести», последние решённые заявки. Вывод выключен и открытой заявки нет: ничего.
func (b *Bot) withdrawFriends(ctx context.Context, r *req, s *Screen, rows *[][]tg.TableCell) error {
	v, err := b.core.UserWithdraw(ctx, r.user.ID)
	if err != nil || !v.Show() {
		return err
	}
	*rows = append(*rows, b.row(r, "row.withdraw_available", tg.RichText(money(v.Money.Available))))
	if m := v.Money; m.Later > 0 && !m.LaterAt.IsZero() {
		later := map[string]string{"amount": money(m.Later), "date": date(m.LaterAt)}
		*rows = append(*rows, b.row(r, "row.withdraw_later", b.tr(r, "ref.withdraw_later", later)))
	}
	up := s.Rows[len(s.Rows)-1]
	s.Rows = s.Rows[:len(s.Rows)-1]
	var line string
	switch {
	case v.Open != nil:
		line = b.t(r, "ref.withdraw_open", map[string]string{"amount": money(v.Open.Amount), "date": date(v.Open.CreatedAt)})
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.withdraw_cancel", data("wdc", v.Open.ID))})
	case v.Money.Available >= v.Min:
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.withdraw", "wd")})
	default:
		line = b.t(r, "ref.withdraw_from", map[string]string{"min": money(v.Min)})
	}
	s.Rows = append(s.Rows, up)
	if line != "" {
		s.Blocks = append(s.Blocks, tg.HTMLParagraphs(line)...)
	}
	var done [][]tg.TableCell
	for _, w := range v.History {
		if w.Status != core.WithdrawOpen && len(done) < withdrawShown {
			done = append(done, []tg.TableCell{tg.Cell(tg.NewDateTime(date(w.CreatedAt), w.CreatedAt.Unix(), "d")),
				tg.Cell(tg.RichText(money(w.Amount))), tg.Cell(b.tr(r, "withdraw."+string(w.Status), nil))})
		}
	}
	if len(done) > 0 {
		s.Blocks = append(s.Blocks, tg.NewHeading(b.tr(r, "ref.withdraw_history", nil), 4), table(done))
	}
	return nil
}

// onWithdraw спрашивает сумму: сообщением или кнопкой «Всё». Вывод выключен, заявка уже есть или выводить
// нечего: ошибка ядра с её текстом.
func (b *Bot) onWithdraw(ctx context.Context, r *req, _ Data) error {
	v, err := b.withdrawable(ctx, r)
	if err != nil {
		return err
	}
	b.expect(r, waitWdAmount)
	vars := map[string]string{"min": money(v.Min), "available": money(v.Money.Available), "amount": money(v.Money.Available)}
	return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_amount", vars), Rows: [][]Button{
		{Button{Key: "btn.withdraw_all", Text: b.t(r, "btn.withdraw_all", vars), Data: data("wda", v.Money.Available)}},
		b.cancel(r, waitWdAmount)}})
}

// withdrawable это вывод абонента, если сейчас можно оставить заявку.
func (b *Bot) withdrawable(ctx context.Context, r *req) (core.UserWithdraw, error) {
	v, err := b.core.UserWithdraw(ctx, r.user.ID)
	switch {
	case err != nil:
		return v, err
	case !v.On:
		return v, core.ErrWithdrawOff
	case v.Open != nil:
		return v, core.ErrWithdrawOpen
	case v.Money.Available < v.Min:
		return v, core.ErrWithdrawMin
	}
	return v, nil
}

// onWithdrawAll это кнопка «Всё»: сумма в кнопке, дальше реквизиты.
func (b *Bot) onWithdrawAll(ctx context.Context, r *req, d Data) error {
	amount, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	return b.askDetails(ctx, r, amount)
}

// onWithdrawAmount принимает сумму сообщением: рубли, можно с копейками через запятую или точку. Не число или
// не от порога до доступного: бот пишет, какая сумма нужна, и ждёт дальше.
func (b *Bot) onWithdrawAmount(ctx context.Context, r *req, _ wait, text string) error {
	v, err := b.withdrawable(ctx, r)
	if err != nil {
		return err
	}
	amount, ok := parseRub(text)
	if !ok || amount < v.Min || amount > v.Money.Available {
		b.expect(r, waitWdAmount)
		vars := map[string]string{"min": money(v.Min), "available": money(v.Money.Available)}
		return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_bad_amount", vars), Rows: [][]Button{b.cancel(r, waitWdAmount)}})
	}
	return b.askDetails(ctx, r, amount)
}

// askDetails спрашивает реквизиты, сумма ждёт в аргументе ожидания.
func (b *Bot) askDetails(ctx context.Context, r *req, amount int64) error {
	b.expectArg(r, waitWdDetails, strconv.FormatInt(amount, 10))
	return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_details", nil), Rows: [][]Button{b.cancel(r, waitWdDetails)}})
}

// onWithdrawDetails проверяет реквизиты правилом ядра и показывает заявку целиком перед отправкой. Неверные
// реквизиты: ошибка E5095, бот ждёт их дальше (inputAgain).
func (b *Bot) onWithdrawDetails(ctx context.Context, r *req, w wait, text string) error {
	amount, err := strconv.ParseInt(w.arg, 10, 64)
	if err != nil || amount <= 0 {
		return core.ErrInvalid
	}
	details, err := core.CleanDetails(text)
	if err != nil {
		return err
	}
	b.mu.Lock()
	now := b.now()
	for k, d := range b.drafts {
		if now.After(d.until) {
			delete(b.drafts, k)
		}
	}
	b.drafts[r.from.ID] = withdrawDraft{amount: amount, details: details, until: now.Add(waitTTL)}
	b.mu.Unlock()
	return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_confirm", map[string]string{"amount": money(amount), "details": details}),
		Rows: [][]Button{{b.btn(r, "btn.withdraw_send", "wdok").as(styleMain)}, {b.btn(r, "btn.cancel", "ref")}}})
}

// onWithdrawSend отправляет заявку из черновика. Черновика нет (прошло 10 минут или кнопку нажали второй раз):
// снова «Друзья», там видно, ушла ли заявка.
func (b *Bot) onWithdrawSend(ctx context.Context, r *req, _ Data) error {
	b.mu.Lock()
	d, ok := b.drafts[r.from.ID]
	delete(b.drafts, r.from.ID)
	b.mu.Unlock()
	if !ok || b.now().After(d.until) {
		return b.showRef(ctx, r)
	}
	w, err := b.core.RequestWithdraw(ctx, r.user.ID, d.amount, d.details, pressID(r))
	if err != nil {
		return err
	}
	vars := map[string]string{"amount": money(w.Amount), "id": strconv.FormatInt(w.ID, 10)}
	return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_sent", vars), Rows: [][]Button{b.up(r, "withdraw_done")}})
}

// onWithdrawCancel отменяет открытую заявку: сумма возвращается на баланс.
func (b *Bot) onWithdrawCancel(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	w, err := b.core.CancelWithdraw(ctx, r.user.ID, id)
	if err != nil {
		return err
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "ref.withdraw_canceled", map[string]string{"amount": money(w.Amount)}),
		Rows: [][]Button{b.up(r, "withdraw_done")}})
}

// parseRub разбирает сумму абонента в копейки: целые рубли или рубли с 1-2 знаками копеек через запятую
// или точку, от копейки до maxWithdrawRub. Пробелы по краям можно, внутри и знаки нельзя.
func parseRub(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	whole, frac, dot := strings.Cut(strings.Replace(s, ",", ".", 1), ".")
	if whole == "" || len(whole) > 8 || dot && (frac == "" || len(frac) > 2) {
		return 0, false
	}
	for _, c := range whole + frac {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	rub, _ := strconv.ParseInt(whole, 10, 64)
	kop := int64(0)
	if frac != "" {
		kop, _ = strconv.ParseInt(frac, 10, 64)
		if len(frac) == 1 {
			kop *= 10
		}
	}
	total := rub*100 + kop
	if total <= 0 || rub > maxWithdrawRub {
		return 0, false
	}
	return total, true
}
