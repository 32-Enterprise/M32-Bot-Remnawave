package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// fakeGroup это Telegram для группы уведомлений: отвечает о группе, принимает пробные сообщения и создаёт темы.
type fakeGroup struct {
	info      core.GroupInfo
	infoErr   error
	gone      map[int64]bool // номера тем, которых в группе уже нет
	probeErr  error
	probes    []string // тема:номер каждого пробного сообщения
	created   []string
	createErr error // ответ на создание темы после failAfter удачных
	failAfter int
	next      int64
}

func (g *fakeGroup) GroupInfo(_ context.Context, chatID int64) (core.GroupInfo, error) {
	return g.info, g.infoErr
}

func (g *fakeGroup) ProbeTopic(_ context.Context, chatID, thread int64, topic string) error {
	if g.probeErr != nil {
		return g.probeErr
	}
	if g.gone[thread] {
		return core.ErrTopicGone
	}
	g.probes = append(g.probes, topic+":"+itoa(int(thread)))
	return nil
}

func (g *fakeGroup) CreateTopic(_ context.Context, chatID int64, topic string) (int64, error) {
	if g.createErr != nil && len(g.created) >= g.failAfter {
		return 0, g.createErr
	}
	g.next++
	g.created = append(g.created, topic)
	return 500 + g.next, nil
}

// chatEnv это ядро с Telegram для группы и привязанной группой -100 с темами платежей и пробных.
func chatEnv(t *testing.T, g core.GroupTelegram, bind bool) *env {
	t.Helper()
	e := newEnv(t)
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Group: g})
	if !bind {
		return e
	}
	ctx := context.Background()
	code, err := e.c.NewChatCode(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.BindChat(ctx, core.AsActor(owner), -100, code); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetChatTopics(ctx, map[string]int64{core.TopicPayments: 11, core.TopicTrials: 12}); err != nil {
		t.Fatal(err)
	}
	return e
}

func lastAction(e *env) core.AuditEntry {
	a := e.st.Audit()
	if len(a) == 0 {
		return core.AuditEntry{}
	}
	return a[len(a)-1]
}

func TestChatState(t *testing.T) {
	ctx := context.Background()
	rights := core.ChatRights{Status: "administrator", ManageTopics: true, DeleteMessages: true, PinMessages: true}
	g := &fakeGroup{info: core.GroupInfo{Title: "Админы", Forum: true, Rights: rights}}

	st, err := chatEnv(t, g, false).c.ChatState(ctx, core.AsActor(owner))
	if err != nil || st.Bound || len(st.Topics) != 0 {
		t.Fatalf("без группы: %+v %v", st, err)
	}

	e := chatEnv(t, g, true)
	st, err = e.c.ChatState(ctx, core.AsActor(owner))
	if err != nil || !st.Bound || st.ChatID != -100 || !st.Reachable || st.Title != "Админы" || !st.Forum || st.Rights != rights {
		t.Fatalf("группа: %+v %v", st, err)
	}
	if len(st.Topics) != len(core.Topics) {
		t.Fatalf("темы: %+v", st.Topics)
	}
	for i, tp := range st.Topics {
		want := map[string]int64{core.TopicPayments: 11, core.TopicTrials: 12}[tp.Topic]
		if tp.Topic != core.Topics[i] || tp.Thread != want {
			t.Errorf("тема %d: %+v", i, tp)
		}
	}

	// Бота убрали из группы: состояние из базы остаётся, Telegram о группе не ответил.
	g.infoErr = errors.New("Forbidden: bot was kicked")
	st, err = e.c.ChatState(ctx, core.AsActor(owner))
	if err != nil || !st.Bound || st.Reachable || st.Title != "" || len(st.Topics) != len(core.Topics) {
		t.Fatalf("бот не в группе: %+v %v", st, err)
	}

	// Без бота состояние тоже читается, только без ответа Telegram.
	st, err = chatEnv(t, nil, true).c.ChatState(ctx, core.AsActor(owner))
	if err != nil || !st.Bound || st.Reachable {
		t.Fatalf("без бота: %+v %v", st, err)
	}
}

func TestCheckChatTopic(t *testing.T) {
	ctx := context.Background()
	g := &fakeGroup{gone: map[int64]bool{}}
	e := chatEnv(t, g, true)
	a := core.AsActor(owner)

	cases := []struct {
		name  string
		topic string
		wait  time.Duration
		gone  bool
		want  bool
		err   error
	}{
		{"чужая тема", "nope", 0, false, false, core.ErrInvalid},
		{"доставлено", core.TopicPayments, 0, false, true, nil},
		{"чаще раза в 5 секунд", core.TopicPayments, time.Second, false, false, core.ErrTooManyTries},
		{"через 5 секунд снова можно", core.TopicTrials, 4 * time.Second, false, true, nil},
		{"тему удалили в Telegram", core.TopicPayments, 5 * time.Second, true, false, nil},
		{"тему ещё не создали", core.TopicErrors, 5 * time.Second, false, false, nil},
	}
	for _, tc := range cases {
		e.clock.Add(tc.wait)
		g.gone[11] = tc.gone
		got, err := e.c.CheckChatTopic(ctx, a, tc.topic)
		if !errors.Is(err, tc.err) || got != tc.want || (err == nil) != (tc.err == nil) {
			t.Errorf("%s: %v %v, ждали %v %v", tc.name, got, err, tc.want, tc.err)
		}
	}
	if want := []string{"payments:11", "trials:12"}; !slices.Equal(g.probes, want) {
		t.Errorf("пробные сообщения: %v, ждали %v", g.probes, want)
	}
	if last := lastAction(e); last.Action != "chat.check" || last.Target != core.TopicErrors || last.Details["result"] != "gone" {
		t.Errorf("журнал: %+v", last)
	}

	// Сбой Telegram уходит наверх понятной ошибкой E1008, а не выдаётся за «тема не найдена» или внутреннюю ошибку.
	e.clock.Add(5 * time.Second)
	g.probeErr = errors.New("Too Many Requests")
	if _, err := e.c.CheckChatTopic(ctx, a, core.TopicPayments); !errors.Is(err, core.ErrTelegramDown) {
		t.Errorf("сбой Telegram: %v", err)
	}

	// Группу не привязали или бота нет.
	e2 := chatEnv(t, g, false)
	if _, err := e2.c.CheckChatTopic(ctx, a, core.TopicPayments); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("без группы: %v", err)
	}
	e3 := chatEnv(t, nil, true)
	if _, err := e3.c.CheckChatTopic(ctx, a, core.TopicPayments); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("без бота: %v", err)
	}
}

func TestRecreateChatTopics(t *testing.T) {
	ctx := context.Background()
	a := core.AsActor(owner)
	if err := chatEnv(t, &fakeGroup{}, false).c.RecreateChatTopics(ctx, a); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("без группы: %v", err)
	}
	if err := chatEnv(t, nil, true).c.RecreateChatTopics(ctx, a); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("без бота: %v", err)
	}

	// В Telegram удалили только «Пробные» (12): живая «Платежи» (11) остаётся, создаются удалённая и несозданные,
	// дублей живых тем в группе нет.
	g := &fakeGroup{gone: map[int64]bool{12: true}}
	e := chatEnv(t, g, true)
	if err := e.c.RecreateChatTopics(ctx, a); err != nil {
		t.Fatal(err)
	}
	ch, _ := e.c.AdminChat(ctx)
	if want := core.Topics[1:]; !slices.Equal(g.created, want) || len(ch.Topics) != len(core.Topics) ||
		ch.Topics[core.TopicPayments] != 11 || ch.Topics[core.TopicTrials] != 501 {
		t.Fatalf("темы: %v %+v", g.created, ch.Topics)
	}
	if last := lastAction(e); last.Action != "chat.topics" || last.Details["created"] != itoa(len(core.Topics)-1) {
		t.Errorf("журнал: %+v", last)
	}

	// Telegram отказал на третьей создаваемой теме: две созданные запомнены, живые прежние, ошибка наверх.
	g = &fakeGroup{createErr: errors.New("not enough rights to manage topics"), failAfter: 2}
	e = chatEnv(t, g, true)
	if err := e.c.RecreateChatTopics(ctx, a); !errors.Is(err, core.ErrTelegramDown) {
		t.Fatalf("отказ Telegram: %v", err)
	}
	ch, _ = e.c.AdminChat(ctx)
	if ch.Topics[core.TopicPayments] != 11 || ch.Topics[core.TopicTrials] != 12 || ch.Topics[core.TopicNew] != 501 || len(ch.Topics) != 4 {
		t.Fatalf("темы после отказа: %+v", ch.Topics)
	}

	// Telegram не ответил на проверку живой темы: ничего не создаётся, ошибка наверх.
	g = &fakeGroup{probeErr: errors.New("timeout")}
	e = chatEnv(t, g, true)
	if err := e.c.RecreateChatTopics(ctx, a); !errors.Is(err, core.ErrTelegramDown) || len(g.created) != 0 {
		t.Fatalf("сбой проверки: %v, создано %v", err, g.created)
	}
}

func TestUnbindChat(t *testing.T) {
	ctx := context.Background()
	a := core.AsActor(owner)
	if err := chatEnv(t, nil, false).c.UnbindChat(ctx, a); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("без группы: %v", err)
	}
	e := chatEnv(t, nil, true)
	if err := e.c.UnbindChat(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.AdminChat(ctx); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("группа осталась: %v", err)
	}
	if last := lastAction(e); last.Action != "chat.unbind" || last.Target != "-100" {
		t.Errorf("журнал: %+v", last)
	}
	e.process(t)
	if n := len(e.notes.ToOwner); n == 0 || e.notes.ToOwner[n-1].Key != "admin.chat_unbound" || e.notes.ToOwner[n-1].Vars["chat"] != "-100" {
		t.Errorf("тревога владельцу: %+v", e.notes.ToOwner)
	}
	st, err := e.c.ChatState(ctx, a)
	if err != nil || st.Bound {
		t.Fatalf("после отвязки: %+v %v", st, err)
	}
}
