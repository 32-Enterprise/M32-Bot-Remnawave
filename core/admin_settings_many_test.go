package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Несколько настроек пишутся одной транзакцией: каждая в журнал своей записью setting.set, как по одной.
func TestSetSettingsTogether(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	res, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"trial.days": "7", "support.contact": "@help"})
	if err != nil || res.Pending {
		t.Fatalf("%+v %v", res, err)
	}
	if e.cfg.Int("trial.days") != 7 || e.cfg.String("support.contact") != "@help" {
		t.Fatalf("не применилось: %d %q", e.cfg.Int("trial.days"), e.cfg.String("support.contact"))
	}
	got := map[string]string{}
	for _, a := range e.st.Audit() {
		if a.Action == "setting.set" {
			got[a.Target] = a.Details["new"]
		}
	}
	if got["trial.days"] != "7" || got["support.contact"] != "@help" || len(got) != 2 {
		t.Errorf("журнал: %v", got)
	}
	// Значение, равное умолчанию, это сброс: «Меню по умолчанию» шлёт пустые bot.menu и bot.custom вместе.
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"trial.days": "3", "support.contact": ""}); err != nil {
		t.Fatal(err)
	}
	if _, changed := e.cfg.Current("trial.days"); changed || e.cfg.String("support.contact") != "" {
		t.Errorf("сброс умолчанием: изменено %v, контакт %q", changed, e.cfg.String("support.contact"))
	}
}

// Одна плохая настройка: не пишется ни одна, ответ про первую плохую по алфавиту.
func TestSetSettingsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name   string
		values map[string]string
		want   error
	}{
		{"неверный тип", map[string]string{"trial.days": "много", "support.contact": "@help"}, core.ErrBadSetting},
		{"нет такой настройки", map[string]string{"нет.такой": "1", "support.contact": "@help"}, core.ErrNotFound},
		{"токен бота", map[string]string{"bot.token": "123:abc", "support.contact": "@help"}, core.ErrTokenOnBotScreen},
		{"секрет", map[string]string{"yookassa.secret_key": "live_0123456789", "support.contact": "@help"}, core.ErrInvalid},
		{"тема безопасности", map[string]string{"notify.security": "false", "support.contact": "@help"}, core.ErrBadSetting},
		{"пусто", map[string]string{}, core.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newCfgEnv(t)
			audit := len(e.st.Audit())
			tasks := len(e.st.Tasks())
			if _, err := e.c.SetSettings(ctx, core.AsActor(owner), tc.values); !errors.Is(err, tc.want) {
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			}
			if e.cfg.String("support.contact") != "" || len(e.st.Audit()) != audit || len(e.st.Tasks()) != tasks {
				t.Errorf("частичная запись: контакт %q, журнал +%d, задачи +%d", e.cfg.String("support.contact"),
					len(e.st.Audit())-audit, len(e.st.Tasks())-tasks)
			}
		})
	}
	e := newCfgEnv(t)
	many := map[string]string{}
	for i := range 40 {
		many["x"+strings.Repeat("y", i)] = "1"
	}
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), many); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("40 ключей разом: %v", err)
	}
}

// Связанные настройки проверяются по тому, какими они станут вместе: мягкий доступ включается вместе со сквадом,
// а выключить сквад и оставить доступ включённым нельзя.
func TestSetSettingsCheckTogether(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"grace.enabled": "true"}); !errors.Is(err, core.ErrGraceNoSquad) {
		t.Fatalf("без сквада: %v", err)
	}
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"grace.enabled": "1", "grace.squads": "sq-grace"}); err != nil {
		t.Fatalf("вместе со сквадом: %v", err)
	}
	if !e.cfg.Bool("grace.enabled") || e.cfg.String("grace.squads") != "sq-grace" {
		t.Fatal("не применилось")
	}
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"grace.squads": "", "support.contact": "@help"}); !errors.Is(err, core.ErrGraceNoSquad) {
		t.Fatalf("стёрли сквад при включённом: %v", err)
	}
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"grace.enabled": "false", "grace.squads": ""}); err != nil {
		t.Fatalf("выключили вместе: %v", err)
	}
}

// Режим Mini App и раздел Mini App проверяются вместе: включить раздел и режим разом можно, выключить раздел
// при остающемся режиме нельзя.
func TestSetSettingsBotModeTogether(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.cfg.Set("feature.app", "false"); err != nil {
		t.Fatal(err)
	}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		PublicURL: "https://vpn.example"})
	if _, err := c.SetSettings(ctx, core.AsActor(owner), map[string]string{"bot.mode": "app"}); !errors.Is(err, core.ErrNeedAppFeature) {
		t.Fatalf("режим без раздела: %v", err)
	}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), map[string]string{"bot.mode": "app", "feature.app": "true"}); err != nil {
		t.Fatalf("режим вместе с разделом: %v", err)
	}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), map[string]string{"feature.app": "false", "feature.promo": "false"}); !errors.Is(err, core.ErrAppModeOn) {
		t.Fatalf("выключили раздел при режиме app: %v", err)
	}
	if e.cfg.Bool("feature.promo") != true {
		t.Fatal("соседняя настройка записалась")
	}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), map[string]string{"bot.mode": "text", "feature.app": "false"}); err != nil {
		t.Fatalf("выключили режим и раздел вместе: %v", err)
	}
}

// Среди настроек есть денежная: все ждут одного «Да» и применяются вместе, «Нет» не меняет ни одной.
func TestSetSettingsNeedYes(t *testing.T) {
	ctx := context.Background()
	for _, yes := range []bool{true, false} {
		e := newCfgEnv(t)
		old := e.cfg.String("manual.details")
		res, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"manual.details": "Карта 1111", "support.contact": "@help"})
		if err != nil || !res.Pending || res.ConfirmID == 0 || res.ExpiresAt.IsZero() {
			t.Fatalf("%+v %v", res, err)
		}
		if e.cfg.String("manual.details") != old || e.cfg.String("support.contact") != "" {
			t.Fatal("применилось до «Да»")
		}
		confirmLast(t, e, yes)
		details, contact := e.cfg.String("manual.details"), e.cfg.String("support.contact")
		switch {
		case yes && (details != "Карта 1111" || contact != "@help"):
			t.Errorf("после «Да»: %q %q", details, contact)
		case !yes && (details != old || contact != ""):
			t.Errorf("после «Нет»: %q %q", details, contact)
		}
	}
}

// Проверка черновика отдаёт все проблемы сразу, ничего не пишет и не трогает журнал.
func TestCheckSettings(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	audit := len(e.st.Audit())
	got, err := e.c.CheckSettings(ctx, core.AsActor(owner), map[string]string{"trial.days": "много", "grace.enabled": "true",
		"support.contact": "@help", "нет.такой": "1"})
	if err != nil {
		t.Fatal(err)
	}
	want := []core.SettingProblem{
		{Key: "grace.enabled", Code: core.ErrGraceNoSquad.Code, Text: "сначала укажите сквады мягкого доступа"},
		{Key: "trial.days", Code: core.ErrBadSetting.Code, Text: "нужен тип int"},
		{Key: "нет.такой", Code: core.ErrNotFound.Code, Text: "не найдено"},
	}
	if len(got) != len(want) {
		t.Fatalf("проблемы: %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %+v, ждали %+v", i, got[i], want[i])
		}
	}
	if e.cfg.String("support.contact") != "" || len(e.st.Audit()) != audit {
		t.Error("проверка что-то записала")
	}
	if got, err := e.c.CheckSettings(ctx, core.AsActor(owner), map[string]string{"support.contact": "@help"}); err != nil || len(got) != 0 {
		t.Errorf("годный черновик: %+v %v", got, err)
	}
}
