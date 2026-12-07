package bot

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func previewText(p Preview) string {
	var sb strings.Builder
	for _, row := range p.Rows {
		for _, bt := range row {
			sb.WriteString("[" + bt.Style + " " + bt.Text + " " + bt.Action + bt.URL + "]")
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// Превью собирает экран, как его покажет бот, по несохранённым правкам и ничего не шлёт в Telegram.
func TestPreview(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.start(t)
	p, err := e.b.Preview(ctx, owner, "menu", map[string]string{
		"bot.buttons":       `{"btn.buy":{"style":"primary","emoji":"⭐"}}`,
		"feature.referrals": "false",
		"bot.menu":          `[["buy","sub"],["ref","promo"]]`,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := previewText(p)
	if !strings.Contains(got, "[primary ⭐ Купить или продлить buy]") || strings.Contains(got, "Пригласить") || !strings.HasSuffix(got, "promo]\n") {
		t.Fatalf("превью меню:\n%s", got)
	}
	if len(p.Blocks) == 0 || p.Photo != "" {
		t.Fatalf("блоки %d, фото %q", len(p.Blocks), p.Photo)
	}
	if calls := e.api.take(); len(calls) != 0 {
		t.Fatalf("превью ушло в Telegram: %s", render(calls))
	}
	// Черновик не меняет настоящий бот.
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); !strings.Contains(got, "Пригласить") || strings.Contains(got, "⭐") {
		t.Fatalf("черновик просочился в бота: %s", got)
	}
	if _, err := e.b.Preview(ctx, owner, "nope", nil); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("чужой экран: %v", err)
	}
	if err := e.c.SetScreenPhoto(ctx, e.c.ConsoleActor(), "default", jpegBytes(t)); err != nil {
		t.Fatal(err)
	}
	e.api.take()
	if p, _ = e.b.Preview(ctx, owner, "balance", nil); p.Photo != "default" {
		t.Fatalf("баннер в превью баланса: %q", p.Photo)
	}
}

// «Прислать мне» шлёт экран админу Rich-сообщением с фото и текущим оформлением, экран абонента не трогает.
func TestSendPreview(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.start(t)
	if err := e.c.SetScreenPhoto(ctx, e.c.ConsoleActor(), "menu", jpegBytes(t)); err != nil {
		t.Fatal(err)
	}
	e.api.take()
	if err := e.b.SendPreview(ctx, owner, "menu", map[string]string{"bot.buttons": `{"btn.sub":{"style":"danger"}}`}); err != nil {
		t.Fatal(err)
	}
	calls := e.api.take()
	got := render(calls)
	if len(calls) != 1 || calls[0].method != "send" || calls[0].chat != owner || !strings.Contains(got, "[фото photo") || !strings.Contains(got, "(danger) 📱 Моя подписка → sub") {
		t.Fatalf("прислать мне: %s", got)
	}
}

// Значки из устаревшей настройки переезжают в оформление кнопок, свой значок важнее старого.
func TestDesignLooks(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.button_emoji", "btn.buy=111, btn.sub=222", "bot.buttons", `{"btn.sub":{"icon":"999","style":"primary"}}`)
	want := `{"btn.buy":{"icon":"111"},"btn.sub":{"icon":"999","style":"primary"}}`
	if got := e.b.DesignLooks(); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	bs := e.b.DesignButtons()
	i := slices.IndexFunc(bs, func(b DesignButton) bool { return b.Key == "btn.back" })
	if i < 0 || !bs[i].NoHide || bs[i].Text == "" {
		t.Fatalf("кнопка «Назад»: %+v", bs)
	}
	if _, _, legacy := e.b.DesignSaved(); !legacy {
		t.Fatal("старая настройка значков задана, а legacy нет")
	}
	if items := e.b.DesignItems(); len(items) != len(menuItems) || items[0].Text == "" {
		t.Fatalf("пункты меню: %+v", items)
	}
}

// Проблемы черновика «Оформления» находят те же проверки, что и запись настроек: checkMenu, checkCustom,
// checkButtons. Текст проблемы это подсказка проверки владельцу.
func TestDesignDraftProblems(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	menu, custom, buttons := `[["sub"]]`, `[{"id":11,"text":"Канал","url":"https://t.me/x"}]`, `{"btn.back":{"hide":true}}`
	got, err := e.c.CheckSettings(ctx, e.c.ConsoleActor(), map[string]string{"bot.menu": menu, "bot.custom": custom,
		"bot.buttons": buttons, "feature.promo": "false"})
	if err != nil {
		t.Fatal(err)
	}
	want := []core.SettingProblem{
		{Key: "bot.buttons", Code: core.ErrBadSetting.Code, Text: checkButtons(buttons).String()},
		{Key: "bot.custom", Code: core.ErrBadSetting.Code, Text: checkCustom(custom).String()},
		{Key: "bot.menu", Code: core.ErrBadSetting.Code, Text: checkMenu(menu).String()},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("проблемы:\n%+v\nждали\n%+v", got, want)
	}
	got, err = e.c.CheckSettings(ctx, e.c.ConsoleActor(), map[string]string{"bot.menu": `[["sub","buy"],["c:1"]]`,
		"bot.custom": `[{"id":1,"text":"Канал","url":"https://t.me/x"}]`})
	if err != nil || len(got) != 0 {
		t.Errorf("годный черновик: %+v %v", got, err)
	}
}

// Пределы конструктора меню отдаёт бот: у фронта нет своих чисел.
func TestDesignLimits(t *testing.T) {
	e := newEnv(t)
	want := DesignLimits{MenuRows: maxMenuRows, MenuInRow: maxMenuInRow, Custom: maxCustom, CustomText: maxCustomText,
		PageTitle: maxPageTitle, PageBody: maxPageBody, CustomURL: maxCustomURL}
	if got := e.b.DesignLimits(); got != want || got.MenuRows == 0 {
		t.Fatalf("пределы: %+v", got)
	}
}

// Меню по умолчанию отдаёт бот: конструктор не держит свою копию, правка копии не трогает бота.
func TestDesignDefaultMenu(t *testing.T) {
	e := newEnv(t)
	got := e.b.DesignDefaultMenu()
	if len(got) == 0 || !slices.EqualFunc(got, parseMenu(""), slices.Equal) {
		t.Fatalf("меню по умолчанию: %v", got)
	}
	got[0][0] = "x"
	if e.b.DesignDefaultMenu()[0][0] == "x" {
		t.Fatal("копия меню делит память с ботом")
	}
}
