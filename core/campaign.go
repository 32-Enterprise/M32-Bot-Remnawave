package core

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

// campaignCodeRe это вид кода кампании: латиница и цифры, до 32 знаков. Он идёт в ссылку t.me/<бот>?start=c_<код>.
var campaignCodeRe = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)

// maxCampaignName это предел названия кампании в знаках.
const maxCampaignName = 60

// hitDay это номер дня запуска в часовом поясе сводки: те же сутки, что в отчёте по периоду.
func (c *Core) hitDay(now time.Time) int64 {
	_, off := now.In(c.Location()).Zone()
	return (now.Unix() + int64(off)) / 86400
}

// RegisterCampaign принимает вход по ссылке кампании: находит абонента по Telegram ID или создаёт нового.
// Новый абонент закрепляется за кампанией навсегда, повторный вход по другой ссылке закрепление не меняет.
// Запуск засчитывается кампании при каждом входе по её ссылке. Неизвестная или выключенная кампания ничего не
// закрепляет и не считает: абонент входит как обычно.
func (c *Core) RegisterCampaign(ctx context.Context, tgID int64, username, lang, code string) (User, error) {
	if tgID <= 0 {
		return User{}, ErrInvalid
	}
	if lang == "" {
		lang = "ru"
	}
	var out User
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		var camp Campaign
		var cerr error
		if campaignCodeRe.MatchString(code) {
			camp, cerr = tx.CampaignByCode(code)
		} else {
			cerr = ErrNotFound
		}
		if cerr != nil && !errors.Is(cerr, ErrNotFound) {
			return cerr
		}
		known := cerr == nil && camp.Active

		u, err := tx.UserByTg(tgID)
		fresh := errors.Is(err, ErrNotFound)
		switch {
		case fresh:
			if out, err = c.registerTx(tx, tgID, username, lang, "", now); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			out = u
		}
		if !known {
			return nil
		}
		if fresh {
			if err := tx.PinCampaign(out.ID, camp.ID); err != nil {
				return err
			}
		}
		return tx.AddCampaignHit(camp.ID, c.hitDay(now))
	})
	return out, err
}

// SaveCampaign создаёт кампанию (ID 0) или меняет её название, долю партнёра и признак «включена». Код после
// создания не меняется: по нему уже раздали ссылки. Нужно право promo.
func (c *Core) SaveCampaign(ctx context.Context, actor Actor, in Campaign) (Campaign, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > maxCampaignName || in.PartnerPercent < 0 || in.PartnerPercent > 100 {
		return in, ErrInvalid
	}
	if in.ID == 0 && !campaignCodeRe.MatchString(in.Code) {
		return in, ErrInvalid
	}
	var out Campaign
	err := c.asAdmin(ctx, actor, PermPromo, "campaign.save", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		out = in
		if in.ID == 0 {
			out.CreatedAt = now
		}
		id, err := tx.SaveCampaign(out)
		if errors.Is(err, ErrDuplicate) {
			return "", nil, ErrCampaignCode
		}
		if err != nil {
			return "", nil, err
		}
		out.ID = id
		return "campaign:" + itoa(id), map[string]string{"code": out.Code, "percent": itoa(int64(out.PartnerPercent)),
			"active": boolText(out.Active)}, nil
	})
	if err != nil {
		return in, err
	}
	// Название и код после правки читаются из базы: код у существующей кампании остаётся прежним.
	return c.store.CampaignByID(ctx, out.ID)
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// Campaigns отдаёт кампании, новые первыми. Нужно право stats.
func (c *Core) Campaigns(ctx context.Context, actor Actor) ([]Campaign, error) {
	if _, err := c.readAs(ctx, actor, PermStats, "campaign.list"); err != nil {
		return nil, err
	}
	return c.store.Campaigns(ctx)
}

// CampaignReport считает кампанию за период [from, to): запуски, новые, пробные, оплаты, выручку за вычетом
// возвратов и долю партнёра. Доля это расчётная цифра выручка × процент, выплаты вручную. Цифры считаются запросом
// по таблицам, отдельных счётчиков нет. Нужно право stats. Период до 90 дней, дни считаются в часовом поясе from.
func (c *Core) CampaignReport(ctx context.Context, actor Actor, id int64, from, to time.Time) (CampaignReport, error) {
	if _, err := c.readAs(ctx, actor, PermStats, "campaign.report"); err != nil {
		return CampaignReport{}, err
	}
	if !to.After(from) {
		return CampaignReport{}, ErrInvalid
	}
	if to.Sub(from) > maxStatsDays*24*time.Hour {
		return CampaignReport{}, ErrPeriodTooLong
	}
	camp, err := c.store.CampaignByID(ctx, id)
	if err != nil {
		return CampaignReport{}, err
	}
	// Дни запусков по местному времени пояса from: у начала и конца периода своё смещение (между ними бывает
	// переход на летнее время), день, в котором период кончается не в полночь, входит.
	_, offTo := to.In(from.Location()).Zone()
	d, err := c.store.CampaignCounts(ctx, CampaignQuery{CampaignID: id, From: from, To: to,
		FromDay: localDay(from), ToDay: (to.Unix() + int64(offTo) + 86399) / 86400})
	if err != nil {
		return CampaignReport{}, err
	}
	rep := CampaignReport{Campaign: camp, From: from, To: to, Hits: d.Hits, New: d.New, Trials: d.Trials,
		Payments: d.Payments, Revenue: d.Gross - d.Refunded}
	rep.PartnerShare = max(rep.Revenue, 0) * int64(camp.PartnerPercent) / 100
	return rep, nil
}
