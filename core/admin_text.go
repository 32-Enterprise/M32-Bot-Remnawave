package core

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/texts"
)

// TextEditor это правка текстов бота. Реализует её пакет texts.
type TextEditor interface {
	// Check проверяет правку, не записывая. Запись идёт транзакцией ядра, потом Apply или ApplyReset.
	Check(key, lang, value string) error
	CheckKey(key string) error
	Apply(key, lang, value string)
	ApplyReset(key, lang string)
	// Override отдаёт правку админа. Правки нет: false, действует умолчание из кода.
	Override(key, lang string) (string, bool)
	Langs() []string
	// Raw отдаёт текст как его видит абонент: правка или умолчание.
	Raw(key, lang string) string
}

// maxButton это предел подписи кнопки Telegram.
const maxButton = 64

// Пределы счёта звёздами: заголовок до 32 знаков, описание до 255.
const (
	maxInvoiceTitle = 32
	maxInvoiceDesc  = 255
)

// textLimit это предел длины текста по ключу: подписи кнопок (btn.*) до 64 знаков, заголовок и описание счёта
// звёздами по пределам Telegram, остальное до 4096.
func textLimit(key string) int {
	switch key {
	case "stars.title", "stars.sub_title", "app.stars_title":
		return maxInvoiceTitle
	case "stars.desc", "stars.sub_desc", "app.stars_desc":
		return maxInvoiceDesc
	}
	if strings.HasPrefix(key, "btn.") {
		return maxButton
	}
	return maxMessage
}

// textErr переводит ошибку пакета texts в ошибку ядра. Пояснение для владельца ядро пишет само: что не так
// и список допустимых подстановок ключа из реестра текстов. Текст чужой ошибки наружу не идёт.
func textErr(key string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, texts.ErrUnknownKey):
		return ErrNotFound
	case errors.Is(err, texts.ErrBadLang):
		return ErrInvalid
	case errors.Is(err, texts.ErrUnknownParam):
		return WithDetail(ErrBadText, "в тексте неизвестная подстановка; допустимые: "+textParams(key))
	case errors.Is(err, texts.ErrMissingParam):
		return WithDetail(ErrBadText, "в тексте нет обязательной подстановки; нужны все: "+textParams(key))
	case errors.Is(err, texts.ErrEmptyText):
		return WithDetail(ErrBadText, "текст не может быть пустым")
	case errors.Is(err, texts.ErrBadForms):
		return WithDetail(ErrBadText, "формы числа пишутся так: {days|день|дня|дней}, от одной до трёх непустых форм; подстановки: "+textParams(key))
	}
	return err
}

// textParams перечисляет подстановки ключа из реестра текстов: {days}, {amount}.
func textParams(key string) string {
	for _, d := range texts.Defs() {
		if d.Key != key {
			continue
		}
		if len(d.Params) == 0 {
			return "подстановок нет"
		}
		out := make([]string, len(d.Params))
		for i, p := range d.Params {
			out[i] = "{" + p + "}"
		}
		return strings.Join(out, ", ")
	}
	return "подстановок нет"
}

// ProtectedText говорит, что текст не меняется из админки вовсе: подтверждения и тревоги безопасности (входы, деньги,
// сессии, отказы). Через них можно скрыть от владельца тревогу или подменить код входа. Умолчание действует всегда.
func ProtectedText(key string) bool {
	return strings.HasPrefix(key, "confirm.") || strings.HasPrefix(key, "admin.")
}

// TextResult это итог правки текста. Pending: правка ждёт «Да» владельца (заявка ConfirmID до ExpiresAt),
// до него действует прежний текст.
type TextResult struct {
	Pending   bool
	ConfirmID int64
	ExpiresAt time.Time
}

// textWaits это итог заявки на правку: ждёт «Да», если заявка создана.
func textWaits(p Pending, err error) (TextResult, error) {
	if err != nil {
		return TextResult{}, err
	}
	return TextResult{Pending: true, ConfirmID: p.ID, ExpiresAt: p.ExpiresAt}, nil
}

type textPayload struct {
	Key   string `json:"key"`
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

// SetText меняет текст бота для языка, как ChangeText, но правку, которая ждёт «Да», отдаёт ошибкой ErrConfirmPending.
func (c *Core) SetText(ctx context.Context, actor Actor, key, lang, value string) error {
	res, err := c.ChangeText(ctx, actor, key, lang, value)
	if err == nil && res.Pending {
		err = ErrConfirmPending
	}
	return err
}

// ChangeText меняет текст бота для языка. Только владелец. Неизвестная подстановка и текст длиннее предела
// (textLimit) не сохраняются. Любая правка применяется после «Да» владельца в Telegram.
func (c *Core) ChangeText(ctx context.Context, actor Actor, key, lang, value string) (TextResult, error) {
	if c.texts == nil {
		return TextResult{}, ErrInternal
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "text.set"); err != nil {
		return TextResult{}, err
	}
	if ProtectedText(key) {
		return TextResult{}, WithDetail(ErrBadText, "этот текст не меняется из админки")
	}
	if err := c.checkText(key, lang, value); err != nil {
		return TextResult{}, err
	}
	return textWaits(c.requestAction(ctx, actor, "text_set", textPayload{Key: key, Lang: lang, Value: value}))
}

// checkText проверяет правку, ничего не записывая: длина, разметка, ключ и подстановки.
func (c *Core) checkText(key, lang, value string) error {
	if utf8.RuneCountInString(value) > textLimit(key) {
		return ErrTooLong
	}
	if sentAsHTML(key) && strings.TrimSpace(value) != "" {
		if err := CheckMarkup(value); err != nil {
			return err
		}
	}
	return textErr(key, c.texts.Check(key, lang, value))
}

// onTextApproved применяет правку текста после «Да» владельца.
func (c *Core) onTextApproved(ctx context.Context, payload []byte) error {
	var p textPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	return c.setText(ctx, c.ownerActor(), p.Key, p.Lang, p.Value)
}

func (c *Core) setText(ctx context.Context, actor Actor, key, lang, value string) error {
	if utf8.RuneCountInString(value) > textLimit(key) {
		return ErrTooLong
	}
	return c.ownerAction(ctx, actor, "text.set", func(tx Tx, now time.Time, res *ownerResult) error {
		if sentAsHTML(key) && strings.TrimSpace(value) != "" {
			if err := CheckMarkup(value); err != nil {
				return err
			}
		}
		if err := c.texts.Check(key, lang, value); err != nil {
			return textErr(key, err)
		}
		if err := tx.SaveText(key, lang, value, now); err != nil {
			return err
		}
		res.Target, res.Details = key, map[string]string{"lang": lang, "len": itoa(int64(utf8.RuneCountInString(value)))}
		res.After = append(res.After, func() { c.texts.Apply(key, lang, value) })
		return nil
	})
}

// ResetText возвращает текст к умолчанию из кода. Только владелец.
func (c *Core) ResetText(ctx context.Context, actor Actor, key, lang string) error {
	if c.texts == nil {
		return ErrInternal
	}
	return c.ownerAction(ctx, actor, "text.reset", func(tx Tx, _ time.Time, res *ownerResult) error {
		if err := c.texts.CheckKey(key); err != nil {
			return textErr(key, err)
		}
		if err := tx.DeleteText(key, lang); err != nil {
			return err
		}
		res.Target, res.Details = key, map[string]string{"lang": lang}
		res.After = append(res.After, func() { c.texts.ApplyReset(key, lang) })
		return nil
	})
}

// TextInfo это текст для редактора: ключ, подстановки, умолчание и текущее значение на каждом языке.
type TextInfo struct {
	Key     string
	Params  []string
	Default map[string]string // ru, en: умолчание из кода
	Value   map[string]string // ru, en: что видит абонент сейчас
	Changed map[string]bool   // есть правка владельца
}

// TextList отдаёт все тексты для редактора. Только владелец.
func (c *Core) TextList(ctx context.Context, actor Actor) ([]TextInfo, error) {
	if c.texts == nil {
		return nil, ErrInternal
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "text.list"); err != nil {
		return nil, err
	}
	var out []TextInfo
	for _, d := range texts.Defs() {
		info := TextInfo{Key: d.Key, Params: append([]string{}, d.Params...),
			Default: map[string]string{"ru": d.Default, "en": d.En}, Value: map[string]string{}, Changed: map[string]bool{}}
		for _, lang := range []string{"ru", "en"} {
			v, changed := c.texts.Override(d.Key, lang)
			if !changed {
				v = info.Default[lang]
			}
			info.Value[lang], info.Changed[lang] = v, changed
		}
		out = append(out, info)
	}
	return out, nil
}

// sentAsHTML говорит, что текст бот шлёт с разметкой Telegram HTML: тогда он проходит ту же проверку разметки, что
// и рассылка. Тексты кабинета (app.*) идут в JSON, подписи кнопок (btn.*) это простой текст.
func sentAsHTML(key string) bool {
	return !strings.HasPrefix(key, "app.") && !strings.HasPrefix(key, "btn.")
}
