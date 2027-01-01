package core

import (
	"context"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// searchLimit это сколько результатов одного вида отдаёт поиск админки.
const searchLimit = 8

// SearchQuery это разобранный запрос поиска админки.
type SearchQuery struct {
	Text    string // запрос без знака вида и пробелов по краям
	Nick    bool   // @ник: только абоненты по началу ника
	Payment bool   // #номер: только платёж с этим номером
	ID      int64  // запрос это целое число больше нуля: ID абонента, Telegram ID или номер платежа; иначе 0
}

// ParseSearch разбирает запрос поиска. Пробелы по краям не считаются, длина от 1 до 64 знаков, иначе ErrInvalid
// или ErrTooLong. `@ник` ищет абонентов по началу ника, `#номер` платёж по номеру, число ищет абонента по ID
// и Telegram ID, платёж по номеру, а промокоды и кампании по началу, остальное ищет по началу ника, кода и
// слова в названии кампании.
func ParseSearch(text string) (SearchQuery, error) {
	if !utf8.ValidString(text) {
		return SearchQuery{}, ErrInvalid
	}
	text = strings.TrimSpace(text)
	switch n := utf8.RuneCountInString(text); {
	case n == 0:
		return SearchQuery{}, ErrInvalid
	case n > maxQuery:
		return SearchQuery{}, ErrTooLong
	}
	q := SearchQuery{Text: text}
	switch {
	case strings.HasPrefix(text, "@"):
		q.Nick, q.Text = true, strings.TrimSpace(text[1:])
	case strings.HasPrefix(text, "#"):
		q.Payment, q.Text = true, strings.TrimSpace(text[1:])
	}
	if q.Text == "" {
		return SearchQuery{}, ErrInvalid
	}
	if !q.Nick && isDigits(q.Text) {
		if n, err := strconv.ParseInt(q.Text, 10, 64); err == nil && n > 0 {
			q.ID = n
		}
	}
	if q.Payment && q.ID == 0 {
		return SearchQuery{}, ErrInvalid
	}
	return q, nil
}

func isDigits(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

// SearchResult это найденное по видам, не больше 8 каждого. nil значит, что вид не искали: у админа нет права
// или запрос не о нём.
type SearchResult struct {
	Users     []UserRow
	Payments  []PaymentRow
	Promos    []Promo
	Campaigns []Campaign
}

// AdminSearch ищет по всей админке: абонентов (право users), платежи (stats), промокоды (promo) и кампании (stats).
// Любой вошедший админ, вид без права не запрашивается. Запрос не той длины отклоняется до обращения к базе.
// Журнал не пишется: это чтение, которое админка повторяет на каждую букву.
func (c *Core) AdminSearch(ctx context.Context, actor Actor, text string) (SearchResult, error) {
	var out SearchResult
	q, err := ParseSearch(text)
	if err != nil {
		return out, err
	}
	a, err := c.readAs(ctx, actor, "", "search")
	if err != nil {
		return out, err
	}
	now := c.clock.Now()
	if allowed(a, PermUsers) && !q.Payment {
		us := UserSearch{ID: q.ID, NickPrefix: q.Text}
		if q.ID != 0 {
			us.NickPrefix = ""
		}
		if out.Users, err = c.store.SearchUsers(ctx, us, searchLimit); err != nil {
			return out, err
		}
		for i := range out.Users {
			out.Users[i].Status = out.Users[i].Class(now)
		}
	}
	if allowed(a, PermStats) && q.ID != 0 {
		if out.Payments, err = c.store.Payments(ctx, PaymentFilter{ID: q.ID}, searchLimit); err != nil {
			return out, err
		}
		for i := range out.Payments {
			c.fillPaymentRow(a, &out.Payments[i])
		}
	}
	if q.Nick || q.Payment {
		return out, nil
	}
	if allowed(a, PermPromo) {
		if out.Promos, err = c.store.SearchPromos(ctx, normCode(q.Text), searchLimit); err != nil {
			return out, err
		}
		for i := range out.Promos {
			out.Promos[i].Version = promoPrint(out.Promos[i])
		}
	}
	if allowed(a, PermStats) {
		if out.Campaigns, err = c.searchCampaigns(ctx, q.Text); err != nil {
			return out, err
		}
	}
	return out, nil
}

// searchCampaigns ищет кампании по началу кода или слова в названии без учёта регистра, новые первыми. Кампаний
// немного, поэтому они сравниваются здесь: SQLite без учёта регистра сравнивает только латиницу, а названия
// кампаний бывают кириллицей.
func (c *Core) searchCampaigns(ctx context.Context, text string) ([]Campaign, error) {
	list, err := c.store.Campaigns(ctx)
	if err != nil {
		return nil, err
	}
	text = strings.ToLower(text)
	out := []Campaign{}
	for _, cm := range list {
		if len(out) < searchLimit && (strings.HasPrefix(strings.ToLower(cm.Code), text) || wordPrefix(strings.ToLower(cm.Name), text)) {
			out = append(out, cm)
		}
	}
	return out, nil
}

// wordPrefix говорит, начинается ли с prefix название или слово в нём. Оба уже в нижнем регистре.
func wordPrefix(name, prefix string) bool {
	for name != "" {
		if strings.HasPrefix(name, prefix) {
			return true
		}
		i := strings.IndexFunc(name, notWord) // конец слова
		if i < 0 {
			return false
		}
		name = strings.TrimLeftFunc(name[i:], notWord) // начало следующего
	}
	return false
}

func notWord(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
