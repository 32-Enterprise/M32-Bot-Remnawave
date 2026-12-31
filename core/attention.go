package core

import (
	"context"
	"slices"
	"time"
)

// Сигналы блока «Нужно внимание» в порядке показа.
const (
	SignalPendingPays = "pending_payments" // платежи ждут ответа кассы дольше часа
	SignalWithdrawals = "withdrawals"      // заявки на вывод денег за друзей ждут решения
	SignalNoKeys      = "gateway_no_keys"  // касса включена, а ключей нет
	SignalRequests    = "requests"         // заявки ждут «Да» владельца
	SignalStuck       = "stuck_tasks"      // зависшие задачи очереди
	SignalNoChat      = "no_chat"          // группа уведомлений не привязана
	SignalNoSupport   = "no_support"       // поддержка включена, вопросы не уходят в группу, а контакта нет: абонент в тупике
	SignalNoMail      = "mail_no_smtp"     // почта включена, а адрес SMTP-сервера или отправителя пуст: вход по почте скрыт
	SignalMailFail    = "mail_failing"     // почта отказывает подряд: письма и коды входа не уходят
	SignalTrialSquads = "trial_no_squads"  // пробный включён, а сквады пробного не выбраны: пробный не выдаётся
	SignalMaintenance = "maintenance"      // включены техработы
	SignalSetup       = "setup"            // первая настройка не пройдена: сколько шагов осталось
)

// pendingAlertAfter это сколько платёж ждёт ответа кассы, прежде чем попасть в «Нужно внимание».
const pendingAlertAfter = time.Hour

// Signal это пункт «Нужно внимание»: что случилось, сколько и на каком экране админки это решается.
type Signal struct {
	Kind   string // Signal*
	Screen string // экран решения: раздел админки (payments, gateways, users, notifications, maintenance и другие)
	Target string // что открыть на экране: касса или вид заявки, пусто у остальных
	Title  string // название кассы, как его видят абоненты
	Count  int
	Amount int64     // сумма ждущих платежей или заявок на вывод, копейки
	Since  time.Time // самый старый ждущий платёж или заявка, первый отказ почты; нулевое время у остальных сигналов
	Users  []int64   // абоненты зависших задач, не больше 20
}

// stuckSignals это зависшие задачи пунктами «Нужно внимание» по тому, кто не отвечает (stuckGroup): у пункта вид
// в Target, число задач и до 20 абонентов с меньшими номерами.
func stuckSignals(st Stuck) []Signal {
	by := map[string]*Signal{}
	for _, k := range st.Kinds {
		g := stuckGroup(k.Kind)
		s := by[g]
		if s == nil {
			s = &Signal{Kind: SignalStuck, Screen: "users", Target: g}
			by[g] = s
		}
		s.Count += k.Tasks
		s.Users = append(s.Users, k.Users...)
	}
	var out []Signal
	for _, g := range stuckGroups {
		if s := by[g]; s != nil {
			slices.Sort(s.Users)
			s.Users = slices.Compact(s.Users)
			s.Users = s.Users[:min(len(s.Users), 20)]
			out = append(out, *s)
		}
	}
	return out
}

// requestScreens это экран, где делается действие заявки «Да». Вид заявки без экрана ведёт в журнал.
var requestScreens = map[string]string{
	"secret": "settings", "setting": "settings", "bot_token": "bot", "add_admin": "team", "remove_admin": "team",
	"import": "migrate", "import_bot": "migrate", "tariff_save": "tariffs", "text_set": "texts",
	"broadcast_start": "broadcasts", "maintenance_text": "maintenance",
}

// Attention собирает сигналы «Нужно внимание» из того, что ядро уже знает. Любой вошедший админ: сигнал
// считается, только если у админа есть право на экран решения (платежи stats, заявки на вывод grant, зависшие
// задачи users, остальное только владелец). Пустой список значит, что всё в порядке. Журнал не пишется: это чтение.
func (c *Core) Attention(ctx context.Context, actor Actor) ([]Signal, error) {
	a, err := c.readAs(ctx, actor, "", "attention.get")
	if err != nil {
		return nil, err
	}
	now := c.clock.Now()
	out := []Signal{}
	if allowed(a, PermStats) {
		p, err := c.store.PendingPays(ctx, now.Add(-pendingAlertAfter))
		if err != nil {
			return nil, err
		}
		if p.Count > 0 {
			out = append(out, Signal{Kind: SignalPendingPays, Screen: "payments", Count: p.Count, Amount: p.Amount, Since: p.Oldest})
		}
	}
	if allowed(a, PermGrant) {
		w, err := c.store.OpenWithdrawals(ctx)
		if err != nil {
			return nil, err
		}
		if w.Count > 0 {
			out = append(out, Signal{Kind: SignalWithdrawals, Screen: "withdrawals", Count: w.Count, Amount: w.Amount, Since: w.Oldest})
		}
	}
	if a.Owner {
		out = append(out, c.noKeys()...)
		reqs, err := c.store.WaitingRequests(ctx, now)
		if err != nil {
			return nil, err
		}
		if len(reqs) > 0 {
			screen, ok := requestScreens[reqs[0].Kind]
			if !ok {
				screen = "audit"
			}
			out = append(out, Signal{Kind: SignalRequests, Screen: screen, Target: reqs[0].Kind, Count: len(reqs), Since: reqs[0].CreatedAt})
		}
	}
	if allowed(a, PermUsers) {
		st, err := c.store.Stuck(ctx, now.Add(-stuckAfter))
		if err != nil {
			return nil, err
		}
		out = append(out, stuckSignals(st)...)
	}
	if !a.Owner {
		return out, nil
	}
	bound, err := c.store.ChatBound(ctx)
	if err != nil {
		return nil, err
	}
	if !bound {
		out = append(out, Signal{Kind: SignalNoChat, Screen: "notifications", Count: 1})
	}
	// Вопрос абонента не уходит в группу, а без контакта ему некуда написать самому.
	dead, err := c.supportDeadEnd(ctx)
	if err != nil {
		return nil, err
	}
	if dead {
		out = append(out, Signal{Kind: SignalNoSupport, Screen: "settings", Target: "support.contact", Count: 1})
	}
	if key := c.mailMissing(); key != "" {
		out = append(out, Signal{Kind: SignalNoMail, Screen: "settings", Target: key, Count: 1})
	} else if n, since, failing := c.mailFailing(); failing && c.emailEnabled() {
		out = append(out, Signal{Kind: SignalMailFail, Screen: "settings", Target: "mail.host", Count: n, Since: since})
	}
	if _, paid := c.PaidTrial(); (c.FreeTrialOn() || paid) && !c.trialReady() {
		out = append(out, Signal{Kind: SignalTrialSquads, Screen: "settings", Target: "trial.squads", Count: 1})
	}
	if c.cfg.Bool("maintenance.on") {
		out = append(out, Signal{Kind: SignalMaintenance, Screen: "maintenance", Count: 1})
	}
	left, err := c.setupLeft(ctx)
	if err != nil {
		return nil, err
	}
	if left > 0 {
		out = append(out, Signal{Kind: SignalSetup, Screen: "setup", Count: left})
	}
	return out, nil
}

// noKeys это сигналы касс, которые включены без ключей: абоненты их не видят, пока ключей нет.
func (c *Core) noKeys() []Signal {
	var out []Signal
	for _, g := range c.gateways {
		n := g.Name()
		if c.cfg.Bool(n+".enabled") && !g.Configured() {
			out = append(out, Signal{Kind: SignalNoKeys, Screen: "gateways", Target: n, Title: c.gatewayTitle(n), Count: 1})
		}
	}
	return out
}
