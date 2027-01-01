package core

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"time"
)

// GroupTelegram это то, что ядру нужно от Telegram для группы уведомлений. Реализует бот.
type GroupTelegram interface {
	// GroupInfo спрашивает Telegram о группе (getChat) и о правах бота в ней (getChatMember).
	GroupInfo(ctx context.Context, chatID int64) (GroupInfo, error)
	// ProbeTopic шлёт в тему пробное сообщение. Темы в группе нет: ErrTopicGone.
	ProbeTopic(ctx context.Context, chatID, thread int64, topic string) error
	// CreateTopic создаёт тему ядра в группе и отдаёт её номер в Telegram.
	CreateTopic(ctx context.Context, chatID int64, topic string) (int64, error)
}

// ErrTopicGone отвечает GroupTelegram, когда темы с таким номером в группе нет: её удалили в Telegram.
// Админ видит не ошибку, а итог проверки «тема не найдена».
var ErrTopicGone = errors.New("тема не найдена в группе")

// ChatRights это права бота в группе: статус участника и права админа, которые нужны темам.
type ChatRights struct {
	Status         string // creator, administrator, member, restricted, left, kicked
	ManageTopics   bool
	DeleteMessages bool
	PinMessages    bool
}

// GroupInfo это то, что Telegram говорит о группе.
type GroupInfo struct {
	Title  string
	Forum  bool
	Rights ChatRights
}

// ChatTopic это тема ядра и её номер в Telegram. Thread 0: тему ещё не создали.
type ChatTopic struct {
	Topic  string
	Thread int64
}

// ChatState это группа уведомлений для админки: что записано в базе и что о ней говорит Telegram.
type ChatState struct {
	Bound   bool
	ChatID  int64
	BoundAt time.Time
	// Reachable значит, что Telegram ответил о группе. false: бота убрали, группы нет или Telegram недоступен.
	Reachable bool
	GroupInfo
	Topics []ChatTopic // в порядке Topics
}

// probeEvery это как часто один админ может слать пробное сообщение в тему.
const probeEvery = 5 * time.Second

// probeLimit помнит, когда админ последний раз проверял тему.
type probeLimit struct {
	mu   sync.Mutex
	last map[int64]time.Time
}

func (l *probeLimit) allow(tg int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.last == nil {
		l.last = map[int64]time.Time{}
	}
	if t, ok := l.last[tg]; ok && now.Sub(t) < probeEvery {
		return false
	}
	maps.DeleteFunc(l.last, func(_ int64, t time.Time) bool { return now.Sub(t) >= probeEvery })
	l.last[tg] = now
	return true
}

// errNoBot отвечает на действия с группой, когда бот не подключён к ядру.
var errNoBot = WithDetail(ErrInvalid, "бот не подключён")

// ChatState отдаёт группу уведомлений, её темы и права бота. Telegram не ответил: состояние из базы
// с Reachable false, это не ошибка, админка так и показывает.
func (c *Core) ChatState(ctx context.Context, actor Actor) (ChatState, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "chat.state"); err != nil {
		return ChatState{}, err
	}
	ch, err := c.AdminChat(ctx)
	if errors.Is(err, ErrNotFound) {
		return ChatState{}, nil
	}
	if err != nil {
		return ChatState{}, err
	}
	st := ChatState{Bound: true, ChatID: ch.ChatID, BoundAt: ch.BoundAt, Topics: make([]ChatTopic, 0, len(Topics))}
	for _, t := range Topics {
		st.Topics = append(st.Topics, ChatTopic{Topic: t, Thread: ch.Topics[t]})
	}
	if c.group == nil {
		return st, nil
	}
	info, err := c.group.GroupInfo(ctx, ch.ChatID)
	if err != nil {
		c.log.Warn("Telegram не ответил о группе уведомлений", "chat", ch.ChatID, "err", err)
		return st, nil
	}
	st.Reachable, st.GroupInfo = true, info
	return st, nil
}

// CheckChatTopic шлёт пробное сообщение в тему группы. true: доставлено, false: темы в группе нет
// (удалили в Telegram или ещё не создали), её можно пересоздать. Не чаще раза в 5 секунд на админа.
func (c *Core) CheckChatTopic(ctx context.Context, actor Actor, topic string) (bool, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "chat.check"); err != nil {
		return false, err
	}
	if !slices.Contains(Topics, topic) {
		return false, ErrInvalid
	}
	if c.group == nil {
		return false, errNoBot
	}
	ch, err := c.AdminChat(ctx)
	if err != nil {
		return false, err
	}
	if !c.probes.allow(actor.tg, c.clock.Now()) {
		return false, ErrTooManyTries
	}
	delivered := false
	if thread := ch.Topics[topic]; thread != 0 {
		err := c.group.ProbeTopic(ctx, ch.ChatID, thread, topic)
		if err != nil && !errors.Is(err, ErrTopicGone) {
			return false, c.telegramErr("пробное сообщение в тему не отправлено", err)
		}
		delivered = err == nil
	}
	result := "gone"
	if delivered {
		result = "ok"
	}
	err = c.asAdmin(ctx, actor, PermOwner, "chat.check", func(Tx, Admin, time.Time) (string, map[string]string, error) {
		return topic, map[string]string{"result": result}, nil
	})
	return delivered, err
}

// RecreateChatTopics создаёт заново темы, которых в группе нет: ещё не созданные и удалённые в Telegram (живую тему
// проверяет пробное сообщение), и запоминает их номера. Живые темы остаются, дублей в группе нет. Telegram отказал
// на середине: созданные темы запомнены, ошибка уходит наверх.
func (c *Core) RecreateChatTopics(ctx context.Context, actor Actor) error {
	if _, err := c.readAs(ctx, actor, PermOwner, "chat.topics"); err != nil {
		return err
	}
	if c.group == nil {
		return errNoBot
	}
	ch, err := c.AdminChat(ctx)
	if err != nil {
		return err
	}
	created := map[string]int64{}
	var failed error
	for _, t := range Topics {
		if thread := ch.Topics[t]; thread != 0 {
			err := c.group.ProbeTopic(ctx, ch.ChatID, thread, t)
			if err == nil {
				continue // тема живая
			}
			if !errors.Is(err, ErrTopicGone) {
				failed = c.telegramErr("тема группы не проверена", err)
				break
			}
		}
		id, err := c.group.CreateTopic(ctx, ch.ChatID, t)
		if err != nil {
			failed = c.telegramErr("тема группы не создана", err)
			break
		}
		created[t] = id
	}
	err = c.asAdmin(ctx, actor, PermOwner, "chat.topics", func(tx Tx, _ Admin, _ time.Time) (string, map[string]string, error) {
		cur, err := tx.AdminChat()
		if err != nil || cur.ChatID != ch.ChatID {
			return "", nil, ErrNotFound // группу отвязали или сменили, пока создавались темы
		}
		if cur.Topics == nil {
			cur.Topics = map[string]int64{}
		}
		maps.Copy(cur.Topics, created)
		return itoa(ch.ChatID), map[string]string{"created": itoa(int64(len(created)))}, tx.SaveAdminChat(cur)
	})
	return errors.Join(failed, err)
}

// UnbindChat отвязывает группу уведомлений. События в неё больше не идут, бот выйдет из неё на следующем сообщении.
// Владельцу в личку уходит тревога безопасности: без группы он не видит и тревог в теме «Безопасность», а отвязать
// её мог и тот, кто украл сессию админки.
func (c *Core) UnbindChat(ctx context.Context, actor Actor) error {
	return c.asAdmin(ctx, actor, PermOwner, "chat.unbind", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		ch, err := boundChat(tx)
		if err != nil {
			return "", nil, err
		}
		if err := tx.SaveAdminChat(AdminChat{}); err != nil {
			return "", nil, err
		}
		alert := AdminTask{Topic: TopicSecurity, Key: "admin.chat_unbound", Vars: map[string]string{"chat": itoa(ch.ChatID)}}
		return itoa(ch.ChatID), nil, enqueueOwner(tx, alert, now)
	})
}

// ChatLost отвязывает группу chatID, из которой убрали бота: Telegram прислал, что бот в ней больше не участник,
// или отказал в отправке туда. Это та же отвязка, что UnbindChat: события в группу не идут, вопрос абонента идёт
// путём без группы. В журнал она пишется без админа, владельцу в личку уходит сообщение, что группу надо привязать
// снова. Код привязки, который владелец уже взял, остаётся рабочим. Привязана другая группа или никакой: ничего
// не делает, поэтому повтор сигнала второго сообщения не даёт.
func (c *Core) ChatLost(ctx context.Context, chatID int64) error {
	err := c.tx(ctx, func(tx Tx) error {
		ch, err := boundChat(tx)
		if err == nil && ch.ChatID != chatID {
			err = ErrNotFound // привязана другая группа
		}
		if err != nil {
			return err
		}
		if err := tx.SaveAdminChat(AdminChat{CodeHash: ch.CodeHash}); err != nil {
			return err
		}
		now, chat := c.clock.Now(), itoa(ch.ChatID)
		if err := c.audit(ctx, tx, 0, "chat.unbind", chat, map[string]string{"reason": "bot_removed"}, now); err != nil {
			return err
		}
		return enqueueOwner(tx, AdminTask{Topic: TopicSecurity, Key: "admin.chat_lost", Vars: map[string]string{"chat": chat}}, now)
	})
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// boundChat отдаёт привязанную группу. Не привязана: ErrNotFound.
func boundChat(tx Tx) (AdminChat, error) {
	ch, err := tx.AdminChat()
	if err == nil && ch.ChatID == 0 {
		err = ErrNotFound
	}
	return ch, err
}

// telegramErr заменяет сбой Telegram понятной ошибкой E1008 «Telegram не ответил»: админ видит код и текст,
// а не «внутреннюю ошибку». Подробности уходят в журнал через фильтр секретов. Ошибка ядра проходит как есть.
func (c *Core) telegramErr(what string, err error) error {
	var ce *Error
	if err == nil || errors.As(err, &ce) {
		return err
	}
	c.log.Warn(what, "err", err)
	return ErrTelegramDown
}
