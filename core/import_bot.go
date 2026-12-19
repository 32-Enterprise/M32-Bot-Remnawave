package core

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// BotImportReport это итог переезда из чужого бота. Он одинаковый для пробного прогона и для записи.
type BotImportReport struct {
	Applied    bool
	Source     MigSource
	Created    int   // заведено абонентов, которых у нас не было
	Filled     int   // были у нас пустыми (без денег и подписки): дополнены языком, баном, пробным, пригласившим
	Kept       int   // были у нас с деньгами или подпиской: добавлен только баланс и подписка, если наша короче
	Balances   int   // перенесено балансов
	BalanceSum int64 // их сумма, копейки
	Subs       int   // перенесено подписок
	Referrals  int   // поставлено связей «кто привёл»
	Promos     int   // перенесено промокодов
	PromosOff  int   // из них выключены: у нас код без предела активаций не работает
	PromoUses  int   // перенесено использований промокодов
	Bans       int   // перенесено банов
	Reasons    map[string]int
	Skipped    []BotSkip // первые importExamples пропущенных
	// Warnings это первые importExamples предупреждений разбора бэкапа, WarningCount сколько их всего.
	Warnings     []MigWarning
	WarningCount int
}

// BotSkip это пропущенная запись бэкапа: абонент или промокод (Promo) с исходным id.
type BotSkip struct {
	Ref    int64
	Promo  bool
	Reason string
}

// Отметки переезда в notices без абонента: ref это «бот:исходный id». botMark значит, что абонент или промокод
// уже перенесён, botMarkNew что абонента завёл или дополнил переезд и ему можно поставить пригласившего.
const (
	botMark    = "import_bot"
	botMarkNew = "import_bot_new"
)

// ImportBot переносит абонентов, балансы, подписки, рефералов, промокоды и баны из бэкапа чужого бота (набор
// уже разобран пакетом migrate). Только владелец. Без apply делает всю работу в транзакции, которую откатывает,
// и отдаёт тот же отчёт; с apply пишет порциями по importBatch, каждая своей транзакцией: упавший переезд можно
// повторить, перенесённое пропустится как «уже перенесён». Панель только читается: пользователи панели по UUID
// подписок. Итог пишется в журнал действий и приходит владельцу.
func (c *Core) ImportBot(ctx context.Context, actor Actor, b MigBundle, apply bool) (BotImportReport, error) {
	rep := BotImportReport{Applied: apply, Source: b.Source, Reasons: map[string]int{}, WarningCount: len(b.Warnings)}
	rep.Warnings = slices.Clone(b.Warnings[:min(len(b.Warnings), importExamples)])
	if _, err := c.readAs(ctx, actor, PermOwner, "import.bot"); err != nil {
		return rep, err
	}
	if b.Source != MigBedolaga && b.Source != MigRemnashop {
		return rep, ErrInvalid
	}
	// Абонент без Telegram переносится, когда почта включена: войти по ней он сможет, как только заполнят SMTP.
	plan := planBot(b, c.clock.Now(), c.cfg.Bool("mail.enabled"), &rep)
	panel, err := c.botPanel(ctx, plan)
	if err != nil {
		return rep, err
	}
	r := &botRun{c: c, plan: plan, panel: panel, src: string(b.Source)}
	err = r.run(ctx, apply)
	rep.add(r.done)
	if err != nil || !apply {
		return rep, err
	}
	return rep, c.asAdmin(ctx, actor, PermOwner, "import.bot", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		vars := map[string]string{"source": string(b.Source), "users": strconv.Itoa(rep.Created), "filled": strconv.Itoa(rep.Filled),
			"subs": strconv.Itoa(rep.Subs), "balances": strconv.Itoa(rep.Balances), "amount": itoa(rep.BalanceSum),
			"skipped": strconv.Itoa(rep.skipped())}
		return "", vars, c.alert(tx, "admin.imported_bot", vars, now)
	})
}

// botPanel читает пользователей панели, на которых ссылаются выбранные подписки, по UUID в нижнем регистре.
// Подписок с UUID нет: панель не читается.
func (c *Core) botPanel(ctx context.Context, plan botPlan) (map[string]PanelEntry, error) {
	want := map[string]bool{}
	for _, s := range plan.subs {
		want[strings.ToLower(strings.TrimSpace(s.PanelUUID))] = true
	}
	out := map[string]PanelEntry{}
	if len(want) == 0 {
		return out, nil
	}
	err := c.panel.EachUser(ctx, func(p PanelPage) error {
		for _, e := range p.Users {
			if ref := strings.ToLower(e.Ref); want[ref] {
				out[ref] = e
			}
		}
		return nil
	})
	return out, c.panelErr("import.bot", err)
}

// botRun это один прогон переезда. done копит итог порций, которые записаны (при пробном прогоне всех).
type botRun struct {
	c     *Core
	plan  botPlan
	panel map[string]PanelEntry
	src   string
	tx    Tx // транзакция пробного прогона: она одна на все порции, nil при записи
	done  BotImportReport
}

// run идёт по шагам: абоненты, потом связи «кто привёл» (пригласивший может идти в бэкапе позже), потом промокоды
// с использованиями. Пробный прогон делает всё в одной транзакции и откатывает её: связи и использования
// смотрят на абонентов из прошлых порций, а их без записи нет.
func (r *botRun) run(ctx context.Context, apply bool) error {
	r.done = BotImportReport{Reasons: map[string]int{}}
	if apply {
		return r.steps(ctx)
	}
	err := r.c.store.Tx(ctx, func(tx Tx) error {
		r.tx, r.done = tx, BotImportReport{Reasons: map[string]int{}}
		if err := r.steps(ctx); err != nil {
			return err
		}
		return errDryRun
	})
	r.tx = nil
	if errors.Is(err, errDryRun) {
		return nil
	}
	return err
}

func (r *botRun) steps(ctx context.Context) error {
	if err := portions(ctx, r, r.plan.users, r.user); err != nil {
		return err
	}
	if err := portions(ctx, r, r.plan.users, r.referral); err != nil {
		return err
	}
	return portions(ctx, r, r.plan.promos, r.promo)
}

// portions проходит записи порциями по importBatch.
func portions[T any](ctx context.Context, r *botRun, items []T, fn func(Tx, T, *BotImportReport, time.Time) error) error {
	for batch := range slices.Chunk(items, importBatch) {
		err := r.portion(ctx, func(tx Tx, rep *BotImportReport, now time.Time) error {
			for _, it := range batch {
				if err := fn(tx, it, rep, now); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// portion выполняет одну порцию: при записи своей транзакцией, итог порции идёт в done только после записи.
func (r *botRun) portion(ctx context.Context, fn func(tx Tx, rep *BotImportReport, now time.Time) error) error {
	if r.tx != nil {
		return fn(r.tx, &r.done, r.c.clock.Now())
	}
	var part BotImportReport
	err := r.c.store.Tx(ctx, func(tx Tx) error {
		part = BotImportReport{Reasons: map[string]int{}}
		return fn(tx, &part, r.c.clock.Now())
	})
	if err == nil {
		r.done.add(part)
	}
	return err
}

// key это ref отметки переезда записи бэкапа: «бот:исходный id» у абонента, «бот:promo:исходный id» у промокода.
func (r *botRun) key(ref int64, promo bool) string {
	if promo {
		return r.src + ":promo:" + itoa(ref)
	}
	return r.src + ":" + itoa(ref)
}

// mark ставит отметку переезда записи в той же транзакции, что и сам перенос.
func mark(tx Tx, kind, key string, now time.Time) error {
	_, err := tx.AddNotice(0, kind, key, now)
	return err
}

func (r *BotImportReport) skip(ref int64, promo bool, reason string) {
	r.Reasons[reason]++
	if len(r.Skipped) < importExamples {
		r.Skipped = append(r.Skipped, BotSkip{Ref: ref, Promo: promo, Reason: reason})
	}
}

func (r *BotImportReport) add(p BotImportReport) {
	r.Created += p.Created
	r.Filled += p.Filled
	r.Kept += p.Kept
	r.Balances += p.Balances
	r.BalanceSum += p.BalanceSum
	r.Subs += p.Subs
	r.Referrals += p.Referrals
	r.Promos += p.Promos
	r.PromosOff += p.PromosOff
	r.PromoUses += p.PromoUses
	r.Bans += p.Bans
	for reason, n := range p.Reasons {
		r.Reasons[reason] += n
	}
	for _, s := range p.Skipped {
		if len(r.Skipped) < importExamples {
			r.Skipped = append(r.Skipped, s)
		}
	}
}

func (r BotImportReport) skipped() int {
	n := 0
	for _, v := range r.Reasons {
		n += v
	}
	return n
}
