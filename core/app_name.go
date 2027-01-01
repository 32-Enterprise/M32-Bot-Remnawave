package core

import "strings"

// appNameKey это ключ текста с нейтральным словом: им сервис называется, пока нет ни app.name, ни имени бота.
const appNameKey = "app.name_default"

// SetBotTitle запоминает имя бота (first_name из getMe). Его видит абонент вместо названия, пока app.name пусто.
// Зовёт процесс после ответа Telegram при старте и после смены токена, ядро после смены имени в «Профиле бота».
func (c *Core) SetBotTitle(name string) { c.botTitle.Store(strings.TrimSpace(name)) }

// AppName это название сервиса для показа на языке lang: бот, Mini App, кабинет, письма и манифест берут его
// отсюда. Пустой lang значит язык по умолчанию.
func (c *Core) AppName(lang string) string { return c.AppNameOf(c.cfg.String("app.name"), lang) }

// AppNameOf это название для показа по значению app.name, в том числе из черновика превью: само значение,
// иначе имя бота, иначе нейтральное слово по ключу. Без текстов (только в тестах) пусто.
func (c *Core) AppNameOf(name, lang string) string {
	if n := strings.TrimSpace(name); n != "" {
		return n
	}
	if t, _ := c.botTitle.Load().(string); t != "" {
		return t
	}
	if c.texts == nil {
		return ""
	}
	return c.texts.Raw(appNameKey, lang)
}
