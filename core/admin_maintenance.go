package core

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Maintenance это состояние техработ для экрана: идут ли они и какой текст видят абоненты.
type Maintenance struct {
	On   bool
	Text string
}

// MaintenanceState отдаёт состояние техработ. Только владелец.
func (c *Core) MaintenanceState(ctx context.Context, actorTg int64) (Maintenance, error) {
	if _, err := c.Require(ctx, actorTg, PermOwner, "maintenance.get"); err != nil {
		return Maintenance{}, err
	}
	m := Maintenance{On: c.cfg.Bool("maintenance.on")}
	if c.texts != nil {
		m.Text = c.texts.Raw("bot.maintenance", "ru")
	}
	return m, nil
}

// SetMaintenance включает или выключает техработы одной кнопкой. Только владелец. Включение и выключение
// действуют сразу и пишутся в журнал. Новый непустой текст о работах видят все абоненты в боте и кабинете,
// поэтому он, как любая правка текстов, меняется только после «Да» владельца в Telegram (Pending и ConfirmID).
// Плохой текст отклоняется до включения. При выключении текст не трогается.
func (c *Core) SetMaintenance(ctx context.Context, actorTg int64, on bool, text string) (TextResult, error) {
	cfg, err := c.configAdmin()
	if err != nil {
		return TextResult{}, err
	}
	text = strings.TrimSpace(text)
	action := "maintenance.off"
	if on {
		action = "maintenance.on"
	}
	if utf8.RuneCountInString(text) > maxMessage {
		if _, err := c.Require(ctx, actorTg, PermOwner, action); err != nil {
			return TextResult{}, err
		}
		return TextResult{}, ErrTooLong
	}
	// Текст нужен при включении. При выключении он не меняется, чтобы не просить «Да» о том, чего абоненты не увидят.
	change := on && text != "" && c.texts != nil &&
		(text != c.texts.Raw("bot.maintenance", "ru") || text != c.texts.Raw("err.maintenance", "ru"))
	err = c.ownerAction(ctx, actorTg, action, func(tx Tx, now time.Time, res *ownerResult) error {
		if change {
			if err := c.checkMaintenanceText(text); err != nil {
				return err
			}
		}
		ch, err := cfg.PrepareSet("maintenance.on", strconv.FormatBool(on))
		if err != nil {
			return settingErr(err)
		}
		res.Target = "maintenance.on"
		res.Details = map[string]string{"on": strconv.FormatBool(on), "text_len": itoa(int64(utf8.RuneCountInString(text)))}
		return c.writeChange(tx, cfg, ch, now, res)
	})
	if err != nil || !change {
		return TextResult{}, err
	}
	id, err := c.RequestAction(ctx, actorTg, "maintenance_text", maintenancePayload{Text: text})
	return TextResult{Pending: err == nil, ConfirmID: id}, err
}

// maintenancePayload это новый текст о работах. Владелец перед «Да» видит его так, как увидят абоненты.
type maintenancePayload struct {
	Text string `json:"text"`
}

func (p maintenancePayload) preview() Preview { return Preview{Text: p.Text} }

// checkMaintenanceText проверяет текст о работах для обоих мест, где его видят абоненты.
func (c *Core) checkMaintenanceText(text string) error {
	if err := CheckMarkup(text); err != nil {
		return err
	}
	for _, key := range maintenanceKeys {
		if err := c.texts.Check(key, "ru", text); err != nil {
			return textErr(err)
		}
	}
	return nil
}

// maintenanceKeys это тексты, которые абонент видит во время техработ: в боте и в ошибке кабинета.
var maintenanceKeys = []string{"bot.maintenance", "err.maintenance"}

// onMaintenanceTextApproved меняет текст о работах после «Да» владельца: оба текста и журнал одной транзакцией.
func (c *Core) onMaintenanceTextApproved(ctx context.Context, payload []byte) error {
	var p maintenancePayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if c.texts == nil {
		return ErrInternal
	}
	return c.ownerAction(ctx, c.owner, "maintenance.text", func(tx Tx, now time.Time, res *ownerResult) error {
		if err := c.checkMaintenanceText(p.Text); err != nil {
			return err
		}
		for _, key := range maintenanceKeys {
			if err := tx.SaveText(key, "ru", p.Text, now); err != nil {
				return err
			}
			res.After = append(res.After, func() { c.texts.Apply(key, "ru", p.Text) })
		}
		res.Target = "maintenance.text"
		res.Details = map[string]string{"len": itoa(int64(utf8.RuneCountInString(p.Text)))}
		return nil
	})
}
