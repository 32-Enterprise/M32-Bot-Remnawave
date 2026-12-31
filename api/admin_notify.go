package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminTopic это тема админ-группы. Locked значит, что выключателя нет (тема «Безопасность»).
// Thread это номер темы в Telegram, 0: тему ещё не создали.
type AdminTopic struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Enabled bool   `json:"enabled"`
	Locked  bool   `json:"locked"`
	Thread  int64  `json:"thread"`
}

// AdminGroupRights это права бота в группе: статус участника и права админа, которые нужны темам.
type AdminGroupRights struct {
	Status         string `json:"status"`
	ManageTopics   bool   `json:"manage_topics"`
	DeleteMessages bool   `json:"delete_messages"`
	PinMessages    bool   `json:"pin_messages"`
}

// AdminGroup это привязанная группа. Reachable false: Telegram не ответил о группе (бота убрали или сбой),
// тогда название, темы форума и права неизвестны.
type AdminGroup struct {
	ID        int64            `json:"id"`
	Title     string           `json:"title"`
	Forum     bool             `json:"forum"`
	Reachable bool             `json:"reachable"`
	BoundAt   time.Time        `json:"bound_at"`
	Rights    AdminGroupRights `json:"rights"`
}

// AdminNotify это раздел уведомлений: привязанная группа, её темы и какие из них включены.
type AdminNotify struct {
	Bound  bool         `json:"bound"`
	Group  *AdminGroup  `json:"group"`
	Topics []AdminTopic `json:"topics"`
}

// AdminChatCode это одноразовый код привязки группы и ссылка подключения в один клик. Link пустая, пока бот
// не узнал своё имя: тогда остаётся /bind <код>.
type AdminChatCode struct {
	Code string `json:"code"`
	Link string `json:"link"`
}

// AdminTopicCheckReq это «Проверить» тему: бот шлёт в неё пробное сообщение.
type AdminTopicCheckReq struct {
	Topic string `json:"topic"`
}

// AdminTopicCheck это итог проверки темы. Delivered false: темы в группе нет, её можно пересоздать.
type AdminTopicCheck struct {
	Topic     string `json:"topic"`
	Delivered bool   `json:"delivered"`
}

// groupRights это права админа, которые ссылка startgroup просит для бота: темы, удаление и закреп.
// Telegram ждёт их в параметре admin через «+» (core.telegram.org/api/links, «Bot links»).
const groupRights = "manage_topics+delete_messages+pin_messages"

func (a *adminAPI) notifyGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	return a.notifyState(r, ad)
}

// notifyState собирает раздел: состояние группы от ядра и выключатели тем из настроек notify.*.
func (a *adminAPI) notifyState(r *http.Request, ad adminCtx) (AdminNotify, error) {
	list, err := a.d.Core.SettingList(r.Context(), ad.Actor)
	if err != nil {
		return AdminNotify{}, err
	}
	on := map[string]bool{}
	for _, s := range list {
		if t, ok := strings.CutPrefix(s.Key, "notify."); ok {
			on[t] = s.Value == "true"
		}
	}
	st, err := a.d.Core.ChatState(r.Context(), ad.Actor)
	if err != nil {
		return AdminNotify{}, err
	}
	threads := map[string]int64{}
	for _, t := range st.Topics {
		threads[t.Topic] = t.Thread
	}
	out := AdminNotify{Bound: st.Bound, Topics: make([]AdminTopic, 0, len(core.Topics))}
	if st.Bound {
		rt := st.Rights
		out.Group = &AdminGroup{ID: st.ChatID, Title: st.Title, Forum: st.Forum, Reachable: st.Reachable, BoundAt: st.BoundAt,
			Rights: AdminGroupRights{Status: rt.Status, ManageTopics: rt.ManageTopics, DeleteMessages: rt.DeleteMessages, PinMessages: rt.PinMessages}}
	}
	for _, id := range core.Topics {
		locked := id == core.TopicSecurity
		out.Topics = append(out.Topics, AdminTopic{ID: id, Title: a.s.deps.Text("topic."+id, "", nil), Enabled: locked || on[id], Locked: locked,
			Thread: threads[id]})
	}
	return out, nil
}

func (a *adminAPI) notifyCode(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	code, err := a.d.Core.NewChatCode(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminChatCode{Code: code}
	if name := a.botName(); name != "" {
		out.Link = "https://t.me/" + name + "?startgroup=" + code + "&admin=" + groupRights
	}
	return out, nil
}

func (a *adminAPI) notifyCheck(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminTopicCheckReq
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	ok, err := a.d.Core.CheckChatTopic(r.Context(), ad.Actor, in.Topic)
	if err != nil {
		return nil, err
	}
	return AdminTopicCheck{Topic: in.Topic, Delivered: ok}, nil
}

func (a *adminAPI) notifyTopics(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	if err := a.d.Core.RecreateChatTopics(r.Context(), ad.Actor); err != nil {
		return nil, err
	}
	return a.notifyState(r, ad)
}

func (a *adminAPI) notifyUnbind(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	if err := a.d.Core.UnbindChat(r.Context(), ad.Actor); err != nil {
		return nil, err
	}
	return a.notifyState(r, ad)
}

// botName это имя бота без @ для ссылок t.me. Пусто, пока Telegram не ответил или бот не подключён.
func (a *adminAPI) botName() string {
	if a.d.Bot == nil {
		return ""
	}
	return a.d.Bot()
}
