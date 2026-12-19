package core

import (
	"context"
	"strconv"
	"time"
)

// Части проверки бота и причины, по которым часть не прошла. Итог несёт только эти коды: текст ошибки внешней
// системы может содержать токен и остаётся в журнале процесса.
const (
	CheckPanel   = "panel"    // панель отвечает
	CheckMessage = "message"  // проверочное сообщение ушло владельцу
	ReasonDown   = "down"     // панель не ответила или не приняла запрос
	ReasonUnsent = "not_sent" // Telegram не принял сообщение: владелец не начинал диалог с ботом или бот недоступен
)

// CheckPart это часть проверки бота: прошла ли она, а если нет, код причины.
type CheckPart struct {
	Key    string // CheckPanel или CheckMessage
	OK     bool
	Reason string // пусто, если часть прошла
}

// SetupCheckResult это итог проверки бота: части по порядку, прошла ли проверка целиком и первая настройка после неё.
type SetupCheckResult struct {
	OK    bool
	Parts []CheckPart
	Setup Setup
}

// SetupCheck проверяет бота с экрана первой настройки, только владелец: спрашивает панель лёгким запросом и шлёт
// владельцу в Telegram сообщение по ключу admin.setup_check. Ошибка панели или Telegram не прерывает проверку,
// а попадает в итог кодом причины. Отметка setup.checked_at и журнал пишутся одной транзакцией: проверка прошла,
// отметка ставится, не прошла, снимается. Прошла, а остальные шаги уже сделаны: первая настройка скрывается там же.
func (c *Core) SetupCheck(ctx context.Context, actor Actor) (SetupCheckResult, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "setup.check"); err != nil {
		return SetupCheckResult{}, err
	}
	cfg, err := c.configAdmin()
	if err != nil {
		return SetupCheckResult{}, err
	}
	before, err := c.setup(ctx)
	if err != nil {
		return SetupCheckResult{}, err
	}
	parts := []CheckPart{c.checkPanel(ctx), c.checkMessage(ctx)}
	ok := parts[0].OK && parts[1].OK
	err = c.ownerAction(ctx, actor, "setup.check", func(tx Tx, now time.Time, res *ownerResult) error {
		res.Details = map[string]string{CheckPanel: strconv.FormatBool(parts[0].OK), CheckMessage: strconv.FormatBool(parts[1].OK)}
		checked := "0"
		if ok {
			checked = strconv.FormatInt(now.Unix(), 10)
		}
		if err := c.setupWrite(tx, cfg, "setup.checked_at", checked, now, res); err != nil {
			return err
		}
		if ok && before.restDone() && !c.cfg.Bool("setup.done") {
			return c.setupWrite(tx, cfg, "setup.done", "true", now, res)
		}
		return nil
	})
	if err != nil {
		return SetupCheckResult{}, err
	}
	after, err := c.setup(ctx)
	if err != nil {
		return SetupCheckResult{}, err
	}
	return SetupCheckResult{OK: ok, Parts: parts, Setup: after}, nil
}

// checkPanel спрашивает у панели список сквадов: запрос лёгкий и требует принятого токена.
func (c *Core) checkPanel(ctx context.Context) CheckPart {
	part := CheckPart{Key: CheckPanel, Reason: ReasonDown}
	l, ok := c.panel.(SquadLister)
	if !ok {
		return part
	}
	if _, err := l.Squads(ctx); err != nil {
		c.log.Warn("проверка бота: панель не ответила", "err", err)
		return part
	}
	return CheckPart{Key: CheckPanel, OK: true}
}

// checkMessage шлёт владельцу в личку проверочное сообщение.
func (c *Core) checkMessage(ctx context.Context) CheckPart {
	if err := c.notifier.Owner(ctx, AdminTask{Key: "admin.setup_check"}); err != nil {
		c.log.Warn("проверка бота: сообщение владельцу не ушло", "err", err)
		return CheckPart{Key: CheckMessage, Reason: ReasonUnsent}
	}
	return CheckPart{Key: CheckMessage, OK: true}
}

// restDone говорит, что сделаны все шаги, кроме проверки бота.
func (s Setup) restDone() bool {
	for _, st := range s.Steps {
		if st.Key != StepCheck && !st.Done {
			return false
		}
	}
	return true
}

// setupWrite пишет настройку первой настройки в транзакцию действия. Общий путь настроек эти ключи не меняет.
func (c *Core) setupWrite(tx Tx, cfg ConfigAdmin, key, value string, now time.Time, res *ownerResult) error {
	ch, err := cfg.PrepareSet(key, value)
	if err != nil {
		return err
	}
	return c.writeChange(tx, cfg, ch, now, res)
}
