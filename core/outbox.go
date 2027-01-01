package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Task это задача из очереди.
type Task struct {
	ID        int64
	Kind      string
	Payload   []byte
	Attempts  int
	CreatedAt time.Time
}

// stuckAfter это срок, после которого о зависшей задаче узнаёт админ.
const stuckAfter = time.Hour

// doneTasksKeep это сколько хранятся выполненные задачи: дальше они не нужны никому, а база и бэкапы росли бы с ними.
const doneTasksKeep = 30 * 24 * time.Hour

// backoff это пауза перед следующей попыткой: 5 с, 30 с, 2 мин, 10 мин, дальше каждые 30 мин.
func backoff(attempts int) time.Duration {
	steps := []time.Duration{5 * time.Second, 30 * time.Second, 2 * time.Minute, 10 * time.Minute}
	if attempts >= 1 && attempts <= len(steps) {
		return steps[attempts-1]
	}
	return 30 * time.Minute
}

// slowFail это отказ, после которого адресат задачи считается зависшим до конца прохода. Отказ сразу (панель ответила
// ошибкой, соединение отвергнуто) очередь не держит. Зависший адресат держит её на тайм-аут клиента (панель 15 с,
// почта 30 с) на каждой своей задаче, и подтверждение входа за полусотней таких задач пришло бы после своих 2 минут.
const slowFail = 5 * time.Second

// target это внешняя система, к которой идёт задача: панель, Telegram или почта. Неизвестный вид сам по себе.
func target(kind string) string {
	switch kind {
	case KindPanelSync, KindPanelOp, KindConnectCheck:
		return "panel"
	case KindNotifyUser, KindNotifyAdmin, KindNotifyOwner, KindNotifyConfirm, KindStarsCancel:
		return "telegram"
	}
	return kind
}

// stuckGroups это порядок видов зависших задач для админа в «Нужно внимание» и в тревоге: панель, письма,
// уведомления в Telegram, отмены автоплатежей звёздами, остальное.
var stuckGroups = []string{"panel", "mail", "telegram", "stars", "other"}

// stuckGroup это вид зависшей задачи для админа, по тому, кто не отвечает: панель, почтовый сервер, Telegram
// для уведомлений, Telegram для отмены автоплатежа звёздами или другое.
func stuckGroup(kind string) string {
	switch kind {
	case KindMail:
		return "mail"
	case KindStarsCancel:
		return "stars"
	}
	if t := target(kind); t == "panel" || t == "telegram" {
		return t
	}
	return "other"
}

// ProcessDue выполняет задачи, время которых пришло: массовую синхронизацию (enqueueBulkSync) после всех остальных.
// Упавшая задача откладывается по backoff от момента отказа: отказ панели по тайм-ауту длится секунды, и пауза
// от начала прохода к его концу уже прошла бы.
// Адресат отказал после slowFail: остальные его задачи в этом проходе не зовутся, а откладываются как упавшие
// с той же ошибкой. Так проход держит не дольше одного тайм-аута на адресата, а задачи других адресатов идут.
// Telegram попросил подождать (*RetryAfter): задача откладывается на названный им срок вместо backoff, ждёт
// только она. Зовёт его один воркер: сразу после изменений (сигнал Kick) и раз в секунду.
// Возвращает, сколько задач выполнено.
func (c *Core) ProcessDue(ctx context.Context) (int, error) {
	now := c.clock.Now()
	tasks, err := c.store.DueTasks(ctx, now, 50)
	if err != nil {
		return 0, err
	}
	done := 0
	hung := map[string]error{} // зависший в этом проходе адресат и его ошибка
	for _, t := range tasks {
		to := target(t.Kind)
		terr, skip := hung[to]
		if !skip {
			start := c.clock.Now()
			if terr = c.runTask(ctx, t); terr == nil {
				if err := c.store.TaskDone(ctx, t.ID, now); err != nil {
					return done, err
				}
				done++
				continue
			}
			if c.clock.Now().Sub(start) >= slowFail {
				hung[to] = terr
			}
		}
		attempts := t.Attempts + 1
		next := c.clock.Now().Add(backoff(attempts))
		var wait *RetryAfter
		if errors.As(terr, &wait) {
			next = c.clock.Now().Add(time.Duration(max(wait.Seconds, 1)) * time.Second)
		}
		if ferr := c.store.TaskFailed(ctx, t.ID, attempts, next, c.shortErr(terr)); ferr != nil {
			return done, ferr
		}
	}
	return done, c.alertStuck(ctx, now)
}

func (c *Core) runTask(ctx context.Context, t Task) error {
	switch t.Kind {
	case KindPanelSync:
		return runPanelSync(ctx, c, t.Payload, t.Attempts)
	case KindNotifyUser:
		var n NotifyTask
		if err := json.Unmarshal(t.Payload, &n); err != nil {
			return err
		}
		u, ok, err := c.recipient(ctx, n.UserID)
		if err != nil || !ok {
			return err
		}
		n.UserID = u.ID
		return c.notifier.User(ctx, n)
	case KindPanelOp:
		return runPanelOpTask(ctx, c, t.Payload)
	case KindMail:
		return c.runMail(ctx, t)
	case KindStarsCancel:
		return c.runStarCancel(ctx, t.Payload)
	case KindConnectCheck:
		return c.runConnectCheck(ctx, t.Payload)
	case KindNotifyConfirm:
		var n ConfirmTask
		if err := json.Unmarshal(t.Payload, &n); err != nil {
			return err
		}
		return c.notifier.Confirm(ctx, n)
	case KindNotifyAdmin, KindNotifyOwner:
		var n AdminTask
		if err := json.Unmarshal(t.Payload, &n); err != nil {
			return err
		}
		if t.Kind == KindNotifyOwner {
			n, err := c.gateHello(n)
			if err != nil {
				return err
			}
			return c.notifier.Owner(ctx, n)
		}
		return c.notifier.Admin(ctx, n)
	}
	return fmt.Errorf("неизвестный вид задачи %q", t.Kind)
}

// recipient отдаёт абонента, которому теперь идёт уведомление для id: его самого, а влитый аккаунт получает свои
// уведомления через аккаунт, в который его влили. ok false: абонента нет и его никуда не вливали, слать некому,
// задача выполнена.
func (c *Core) recipient(ctx context.Context, id int64) (User, bool, error) {
	u, err := c.store.User(ctx, id)
	if errors.Is(err, ErrNotFound) {
		var into int64
		if into, err = c.store.AbsorbedInto(ctx, id); err == nil {
			u, err = c.store.User(ctx, into)
		}
	}
	if errors.Is(err, ErrNotFound) {
		return User{}, false, nil
	}
	return u, err == nil, err
}

// alertStuck один раз сообщает админу о задачах, которые не проходят дольше часа: отдельным сообщением по каждому
// виду (stuckGroup), чтобы тревога называла того, кто не отвечает.
func (c *Core) alertStuck(ctx context.Context, now time.Time) error {
	stuck, err := c.store.StuckTasks(ctx, now.Add(-stuckAfter))
	if err != nil || len(stuck) == 0 {
		return err
	}
	count := map[string]map[string]int{}
	ids := make([]int64, 0, len(stuck))
	for _, t := range stuck {
		g := stuckGroup(t.Kind)
		if count[g] == nil {
			count[g] = map[string]int{}
		}
		count[g][t.Kind]++
		ids = append(ids, t.ID)
	}
	return c.tx(ctx, func(tx Tx) error {
		for _, g := range stuckGroups {
			if count[g] == nil {
				continue
			}
			total, kinds := 0, make([]string, 0, len(count[g]))
			for k, n := range count[g] {
				total += n
				kinds = append(kinds, k+" x"+strconv.Itoa(n))
			}
			sort.Strings(kinds)
			task := AdminTask{Topic: TopicErrors, Key: stuckAlertKey(g),
				Vars: map[string]string{"count": strconv.Itoa(total), "kinds": strings.Join(kinds, ", ")}}
			if err := enqueueAdmin(tx, task, now); err != nil {
				return err
			}
		}
		return tx.MarkAlerted(ids)
	})
}

// stuckAlertKey это текст тревоги о зависших задачах вида g: у панели admin.tasks_stuck, у остальных с видом в конце.
func stuckAlertKey(g string) string {
	if g == "panel" {
		return "admin.tasks_stuck"
	}
	return "admin.tasks_stuck_" + g
}

// shortErr это подсказка админу об ошибке, которая ложится в базу: текст, очищенный фильтром секретов, и не длиннее
// 300 байт. Без фильтра текст чужой ошибки в базу не идёт, только код: в нём мог оказаться секрет.
func (c *Core) shortErr(err error) string {
	if c.filter == nil {
		return errCode(err)
	}
	s := c.filter.String(err.Error())
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}

// errCode это код ошибки ядра. У ошибки без кода (сеть, база, чужой пакет) код внутренней ошибки.
func errCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ErrInternal.Code
}

// errNoNotifier значит, что уведомлять пока некому: бот не подключён.
var errNoNotifier = errors.New("уведомления не подключены")

type noNotifier struct{}

func (noNotifier) User(context.Context, NotifyTask) error     { return errNoNotifier }
func (noNotifier) Admin(context.Context, AdminTask) error     { return errNoNotifier }
func (noNotifier) Owner(context.Context, AdminTask) error     { return errNoNotifier }
func (noNotifier) Confirm(context.Context, ConfirmTask) error { return errNoNotifier }

// ReportError кладёт событие в тему «Ошибки». Бот так сообщает о том, чего быть не должно.
func (c *Core) ReportError(ctx context.Context, key string, vars map[string]string) error {
	return c.tx(ctx, func(tx Tx) error {
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: key, Vars: vars}, c.clock.Now())
	})
}
