package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/texts"
)

// cfgEnv это ядро с редактором текстов.
type cfgEnv struct {
	*env
	c  *core.Core
	tx *texts.Texts
}

func newCfgEnv(t *testing.T) *cfgEnv {
	t.Helper()
	e := newEnv(t)
	if err := e.cfg.Set("summary.tz", "UTC"); err != nil {
		t.Fatal(err)
	}
	tx := coretest.NewTexts(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Texts: tx})
	return &cfgEnv{env: e, c: c, tx: tx}
}

func TestSetText(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if err := setText(ctx, e.c, owner, "trial.done", "ru", "Готово, ещё {days} дн."); err != nil {
		t.Fatal(err)
	}
	if got := e.tx.Render("trial.done", "ru", map[string]string{"days": "5"}); got != "Готово, ещё 5 дн." {
		t.Errorf("абонент видит %q", got)
	}
	log := e.st.Audit()
	if a := log[len(log)-1]; a.Action != "text.set" || a.Target != "trial.done" || a.Details["lang"] != "ru" {
		t.Errorf("журнал: %+v", a)
	}
}

func TestSetTextTypoInPlaceholder(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	before := e.tx.Raw("trial.done", "ru")
	err := setText(ctx, e.c, owner, "trial.done", "ru", "Ещё {dayz} дн.")
	var d interface{ Detail() string }
	if !errors.Is(err, core.ErrBadText) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "{days}") {
		t.Fatalf("ошибка должна называть допустимые подстановки: %v", err)
	}
	if e.tx.Raw("trial.done", "ru") != before {
		t.Errorf("текст с опечаткой сохранился")
	}
}

func TestSetTextLimits(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if err := setText(ctx, e.c, owner, "btn.ban", "ru", strings.Repeat("я", 65)); !errors.Is(err, core.ErrTooLong) {
		t.Errorf("подпись кнопки 65: %v", err)
	}
	if err := setText(ctx, e.c, owner, "btn.ban", "ru", strings.Repeat("я", 64)); err != nil {
		t.Errorf("подпись кнопки 64: %v", err)
	}
	if err := setText(ctx, e.c, owner, "trial.done", "ru", strings.Repeat("я", 4097)); !errors.Is(err, core.ErrTooLong) {
		t.Errorf("сообщение 4097: %v", err)
	}
	if err := setText(ctx, e.c, owner, "trial.done", "ru", "  "); !errors.Is(err, core.ErrBadText) {
		t.Errorf("пустой текст: %v", err)
	}
	if err := setText(ctx, e.c, owner, "нет.такого", "ru", "x"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("неизвестный ключ: %v", err)
	}
	if err := setText(ctx, e.c, owner, "trial.done", "РУ", "x"); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("неверный язык: %v", err)
	}
}

// Счёт звёздами: Telegram принимает заголовок до 32 знаков и описание до 255, длиннее не сохраняется.
func TestStarsTextLimit(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	for _, c := range []struct {
		key, param string
		limit      int
	}{
		{"stars.title", "{amount}", 32}, {"stars.sub_title", "{tariff}", 32}, {"app.stars_title", "", 32},
		{"stars.desc", "{amount}", 255}, {"stars.sub_desc", "", 255}, {"app.stars_desc", "", 255},
	} {
		text := func(n int) string { return c.param + strings.Repeat("я", n-len(c.param)) }
		if err := setText(ctx, e.c, owner, c.key, "ru", text(c.limit+1)); !errors.Is(err, core.ErrTooLong) {
			t.Errorf("%s, %d знаков: %v", c.key, c.limit+1, err)
		}
		if err := setText(ctx, e.c, owner, c.key, "ru", text(c.limit)); err != nil {
			t.Errorf("%s, %d знаков: %v", c.key, c.limit, err)
		}
	}
}

func TestResetText(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	def := e.tx.Raw("trial.done", "ru")
	if err := setText(ctx, e.c, owner, "trial.done", "ru", "Другой {days}"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.ResetText(ctx, core.AsActor(owner), "trial.done", "ru"); err != nil {
		t.Fatal(err)
	}
	if e.tx.Raw("trial.done", "ru") != def {
		t.Errorf("после сброса текст не равен умолчанию")
	}
	log := e.st.Audit()
	if log[len(log)-1].Action != "text.reset" {
		t.Errorf("журнал: %+v", log[len(log)-1])
	}
}

func TestTextHelperDenied(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	helperWith(t, e.env, 50, core.PermUsers, core.PermBroadcast, core.PermTariffs)
	for name, fn := range map[string]func() error{
		"set":   func() error { return setText(ctx, e.c, 50, "trial.done", "ru", "x {days}") },
		"reset": func() error { return e.c.ResetText(ctx, core.AsActor(50), "trial.done", "ru") },
		"list":  func() error { _, err := e.c.TextList(ctx, core.AsActor(50)); return err },
	} {
		if err := fn(); !errors.Is(err, core.ErrOwnerOnly) {
			t.Errorf("%s: помощнику ждали отказ владельцу, получили %v", name, err)
		}
	}
	if e.tx.Raw("trial.done", "ru") == "x {days}" {
		t.Errorf("текст изменён помощником")
	}
	n := 0
	for _, a := range e.st.Audit() {
		if strings.HasPrefix(a.Action, "denied:text.") {
			n++
		}
	}
	if n != 3 {
		t.Errorf("записей об отказе %d", n)
	}
}

func TestTextList(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if err := setText(ctx, e.c, owner, "trial.done", "en", "Paid, {days} left"); err != nil {
		t.Fatal(err)
	}
	list, err := e.c.TextList(ctx, core.AsActor(owner))
	if err != nil || len(list) == 0 {
		t.Fatal(err)
	}
	for _, it := range list {
		if it.Key != "trial.done" {
			continue
		}
		if !it.Changed["en"] || it.Changed["ru"] || it.Value["en"] != "Paid, {days} left" || it.Value["ru"] != it.Default["ru"] || len(it.Params) != 1 {
			t.Errorf("%+v", it)
		}
		return
	}
	t.Error("нет ключа trial.done")
}

// Текст, который бот шлёт как разметку Telegram, проходит проверку разметки; тексты кабинета и подписи кнопок нет.
func TestSetTextMarkupCheck(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	for _, bad := range []string{"<script>x</script> {days}", "<b>не закрыт {days}", `<a href="javascript:alert(1)">x</a> {days}`, "a < b {days}"} {
		if err := setText(ctx, e.c, owner, "trial.done", "ru", bad); !errors.Is(err, core.ErrBadMarkup) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if e.tx.Raw("trial.done", "ru") != e.tx.Raw("trial.done", "en") && strings.Contains(e.tx.Raw("trial.done", "ru"), "script") {
		t.Error("плохой текст сохранён")
	}
	if err := setText(ctx, e.c, owner, "trial.done", "ru", "<b>Готово</b>, ещё {days} дн."); err != nil {
		t.Errorf("верная разметка: %v", err)
	}
	if err := setText(ctx, e.c, owner, "btn.ban", "ru", "A < B"); err != nil {
		t.Errorf("подпись кнопки это простой текст: %v", err)
	}
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, "<script>x</script>"); !errors.Is(err, core.ErrBadMarkup) || e.c.Maintenance() {
		t.Errorf("техработы с чужим тегом: %v", err)
	}
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, "Вернёмся в <b>15:00</b>"); err != nil {
		t.Errorf("техработы с разметкой: %v", err)
	}
}
