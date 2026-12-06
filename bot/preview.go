package bot

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// previewActs это экраны, которые «Оформление» показывает в превью, и действие, которое их открывает.
// Своя страница идёт как page:<id>.
// Экран app это меню в режиме Mini App.
var previewActs = map[string]string{"app": "m", "menu": "m", "sub": "sub", "buy": "buy", "balance": "bal", "ref": "ref",
	"connect": "con", "help": "help", "gifts": "gf", "topup": "tp", "devices": "dev", "lang": "lang"}

// PreviewScreens отдаёт экраны превью по алфавиту.
func PreviewScreens() []string { return slices.Sorted(maps.Keys(previewActs)) }

// Preview это экран, как его соберёт бот: блоки Rich-сообщения, кнопки и ключ фото (своё или баннер, пусто без фото).
type Preview struct {
	Blocks []tg.RichBlock
	Rows   [][]PreviewButton
	Photo  string
}

// PreviewButton это кнопка превью с цветом и значком.
type PreviewButton struct {
	Text, Style, Icon, Action, URL string
}

// Preview собирает экран screen для админа adminTg по несохранённым настройкам draft. В Telegram ничего не уходит,
// данные абонента берутся с аккаунта админа в боте, а нет его, как у нового абонента.
func (b *Bot) Preview(ctx context.Context, adminTg int64, screen string, draft map[string]string) (Preview, error) {
	s, err := b.capture(ctx, adminTg, screen, draft)
	if err != nil {
		return Preview{}, err
	}
	p := Preview{Blocks: s.rich().Blocks}
	if ph, err := b.core.ScreenPhotoFor(ctx, s.Photo); err == nil {
		p.Photo = ph.Screen
	}
	for _, row := range s.Rows {
		var out []PreviewButton
		for _, bt := range row {
			if bt.Text != "" {
				out = append(out, PreviewButton{Text: bt.Text, Style: bt.Style, Icon: bt.Emoji, Action: bt.Data, URL: cmp.Or(bt.URL, bt.WebApp)})
			}
		}
		if len(out) > 0 {
			p.Rows = append(p.Rows, out)
		}
	}
	return p, nil
}

// SendPreview шлёт экран админу в личку настоящим Rich-сообщением: кнопки ведут в бота как обычно.
func (b *Bot) SendPreview(ctx context.Context, adminTg int64, screen string, draft map[string]string) error {
	s, err := b.capture(ctx, adminTg, screen, draft)
	if err != nil {
		return err
	}
	return b.withPhoto(ctx, s.Photo, func(id string) error {
		_, err := b.sendDressed(ctx, adminTg, s.withPhoto(id))
		return err
	})
}

// capture открывает экран обработчиком его кнопки, а show вместо отправки кладёт экран сюда. Ошибка обработчика
// превращается в экран ошибки, как у абонента.
func (b *Bot) capture(ctx context.Context, adminTg int64, screen string, draft map[string]string) (Screen, error) {
	act, ok := previewActs[screen]
	if id, page := strings.CutPrefix(screen, "page:"); page {
		n, err := strconv.Atoi(id)
		act, ok = data("pg", n), err == nil && n >= 1 && n <= maxCustom
	}
	if !ok {
		return Screen{}, core.WithDetail(core.ErrInvalid, screen)
	}
	d, err := parseData(act)
	if err != nil {
		return Screen{}, err
	}
	if screen == "app" {
		draft = maps.Clone(draft)
		if draft == nil {
			draft = map[string]string{}
		}
		draft["bot.mode"] = core.BotModeApp
	}
	r := &req{from: tg.User{ID: adminTg}, chatID: adminTg, draft: draft, capture: &Screen{}}
	if u, err := b.core.UserByTg(ctx, adminTg); err == nil {
		r.user, r.lang = u, u.Lang
	}
	if err := b.acts[d.Act](ctx, r, d); err != nil {
		if err := b.fail(ctx, r, err); err != nil {
			return Screen{}, err
		}
	}
	return *r.capture, nil
}

// setting читает настройку оформления: в превью сначала из черновика админа.
func (b *Bot) setting(r *req, key string) string {
	if r != nil {
		if v, ok := r.draft[key]; ok {
			return v
		}
	}
	return b.cfg.String(key)
}

// feature говорит, включён ли раздел: в превью с учётом несохранённого выключателя.
func (b *Bot) feature(r *req, name string) bool {
	if r != nil {
		if v, ok := r.draft[core.FeatureSetting(name)]; ok {
			return v == "true"
		}
	}
	return b.core.Feature(name)
}
