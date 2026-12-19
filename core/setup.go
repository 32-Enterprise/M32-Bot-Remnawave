package core

import (
	"context"
	"strings"
	"time"
)

// Шаги первой настройки по порядку.
const (
	StepBrand   = "brand"   // задано название сервиса
	StepTariffs = "tariffs" // есть активный тариф хотя бы с одним сроком
	StepGateway = "gateway" // есть касса, которой абонент может заплатить
	StepSupport = "support" // вопрос абонента уходит в группу или к контакту
	StepCheck   = "check"   // последняя проверка бота прошла
)

// SetupStep это шаг первой настройки: сделан ли он по живому состоянию и на каком экране админки делается.
type SetupStep struct {
	Key    string // Step*
	Done   bool
	Screen string // экран админки, где делается шаг; пусто у проверки бота: она на экране первой настройки
	Target string // что открыть на экране: у поддержки её настройка, пусто у остальных
}

// Setup это первая настройка: пять шагов по порядку, сколько не сделано и показывать ли её владельцу.
type Setup struct {
	Steps []SetupStep
	Left  int
	// Shown: владелец её не скрыл, оплаченных покупок у бота не было и не все шаги сделаны.
	Shown bool
}

// SetupState отдаёт первую настройку, только владельцу. Журнал не пишется: это чтение.
func (c *Core) SetupState(ctx context.Context, actor Actor) (Setup, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "setup.get"); err != nil {
		return Setup{}, err
	}
	return c.setup(ctx)
}

// SetupHide скрывает первую настройку по кнопке «Скрыть настройку», только владелец: отметка setup.done и запись
// журнала одной транзакцией. Отдаёт первую настройку после скрытия: шаги те же, показа больше нет.
func (c *Core) SetupHide(ctx context.Context, actor Actor) (Setup, error) {
	cfg, err := c.configAdmin()
	if err != nil {
		return Setup{}, err
	}
	err = c.ownerAction(ctx, actor, "setup.hide", func(tx Tx, now time.Time, res *ownerResult) error {
		return c.setupWrite(tx, cfg, "setup.done", "true", now, res)
	})
	if err != nil {
		return Setup{}, err
	}
	return c.setup(ctx)
}

// setup считает шаги по тому, что уже настроено: шаг, сделанный на любом экране, отмечается сам.
func (c *Core) setup(ctx context.Context) (Setup, error) {
	tariffs, err := c.store.Tariffs(ctx, true)
	if err != nil {
		return Setup{}, err
	}
	support, err := c.supportReady(ctx)
	if err != nil {
		return Setup{}, err
	}
	s := Setup{Steps: []SetupStep{
		{Key: StepBrand, Done: strings.TrimSpace(c.cfg.String("app.name")) != "", Screen: "miniapp"},
		{Key: StepTariffs, Done: withPeriod(tariffs), Screen: "tariffs"},
		// Касса тем же правилом, по которому абонент видит её в списке касс: включена и с ключами.
		{Key: StepGateway, Done: len(c.Gateways()) > 0, Screen: "gateways"},
		{Key: StepSupport, Done: support, Screen: "settings", Target: "support.contact"},
		{Key: StepCheck, Done: c.cfg.Int("setup.checked_at") > 0},
	}}
	for _, st := range s.Steps {
		if !st.Done {
			s.Left++
		}
	}
	if c.cfg.Bool("setup.done") || s.Left == 0 {
		return s, nil
	}
	paid, err := c.store.AnyPaid(ctx)
	if err != nil {
		return Setup{}, err
	}
	s.Shown = !paid
	return s, nil
}

// setupLeft это сколько шагов первой настройки осталось, пока она показывается, иначе 0. Скрытую настройку ядро
// не считает: «Нужно внимание» и меню спрашивают её на каждом переходе админки.
func (c *Core) setupLeft(ctx context.Context) (int, error) {
	if c.cfg.Bool("setup.done") {
		return 0, nil
	}
	s, err := c.setup(ctx)
	if err != nil || !s.Shown {
		return 0, err
	}
	return s.Left, nil
}

// withPeriod говорит, что среди тарифов есть тариф хотя бы с одним сроком: его абонент может купить.
func withPeriod(tariffs []Tariff) bool {
	for _, t := range tariffs {
		if len(t.Periods) > 0 {
			return true
		}
	}
	return false
}

// supportReady говорит, что вопрос абонента доходит до людей: раздел поддержки включён, и вопросы уходят в тему
// «Поддержка» группы или в настройках есть контакт.
func (c *Core) supportReady(ctx context.Context) (bool, error) {
	if !c.Feature(FeatureSupport) {
		return false, nil
	}
	if strings.TrimSpace(c.cfg.String("support.contact")) != "" {
		return true, nil
	}
	return c.SupportInChat(ctx)
}
