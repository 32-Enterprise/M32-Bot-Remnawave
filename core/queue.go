package core

import (
	"encoding/json"
	"time"
)

// Виды задач в очереди (outbox).
const (
	// KindPanelSync приводит абонента в панели к состоянию подписки из базы.
	KindPanelSync = "panel.sync_user"
	// KindNotifyUser шлёт абоненту текст по ключу.
	KindNotifyUser = "notify.user"
	// KindNotifyAdmin шлёт событие в тему админ-чата.
	KindNotifyAdmin = "notify.admin"
	// KindNotifyOwner шлёт тревогу безопасности владельцу в личку. Это отдельная задача от темы группы:
	// если одна сторона недоступна, повтор не дублирует другую.
	KindNotifyOwner = "notify.owner"
)

// Темы админ-чата: по видам событий, не по абонентам.
const (
	TopicPayments = "payments"
	TopicTrials   = "trials"
	TopicNew      = "new"
	TopicSupport  = "support"
	TopicErrors   = "errors"
	TopicSecurity = "security"
	TopicSummary  = "summary"
)

// Topics это все темы в порядке, в котором бот создаёт их в группе.
var Topics = []string{TopicPayments, TopicTrials, TopicNew, TopicSupport, TopicErrors, TopicSecurity, TopicSummary}

// AdminTask это событие для админов: тема, ключ текста и подстановки.
type AdminTask struct {
	Topic string            `json:"topic"`
	Key   string            `json:"key"`
	Vars  map[string]string `json:"vars,omitempty"`
}

// PanelSyncTask это задача синхронизации: в ней только id подписки, состояние берётся из базы в момент выполнения.
type PanelSyncTask struct {
	SubID int64 `json:"sub_id"`
	// ResetTraffic просит до синхронизации обнулить счётчик трафика абонента в панели: мягкий доступ начинается
	// и кончается с чистым счётчиком, иначе его малый лимит съели бы гигабайты платного периода. Grace это конец
	// мягкого доступа (секунды), к которому относится сброс; Leave говорит, что сброс при выходе из него.
	// Trial говорит, что сброс при переходе с пробного на тариф: лимит тарифа начинается с нуля, а не
	// с израсходованного на пробном.
	// Если к моменту выполнения подписка уже в другом положении, сброс не делается.
	ResetTraffic bool  `json:"reset_traffic,omitempty"`
	Grace        int64 `json:"grace,omitempty"`
	Leave        bool  `json:"leave,omitempty"`
	Trial        bool  `json:"trial,omitempty"`
}

// NotifyTask это уведомление абоненту: ключ текста и подстановки. TgID это чат Telegram, куда писать вместо
// нынешнего Telegram абонента: у уведомлений о смене аккаунта это Telegram, который был у аккаунта при смене.
type NotifyTask struct {
	UserID int64             `json:"user_id"`
	Key    string            `json:"key"`
	Vars   map[string]string `json:"vars,omitempty"`
	TgID   int64             `json:"tg_id,omitempty"`
}

func enqueueSync(tx Tx, subID int64, now time.Time) error {
	return enqueueSyncTask(tx, PanelSyncTask{SubID: subID}, now)
}

// enqueueBulkSync ставит синхронизацию, которая идёт сразу многим подпискам (правка лимитов тарифа, пробного или
// мягкого доступа, сверка): она ждёт, пока пройдут покупки, продления, коды и подтверждения входа.
func enqueueBulkSync(tx Tx, subID int64, now time.Time) error {
	body, err := json.Marshal(PanelSyncTask{SubID: subID})
	if err != nil {
		return err
	}
	return tx.EnqueueBulk(KindPanelSync, body, now)
}

// enqueueSyncReset ставит синхронизацию со сбросом счётчика трафика для мягкого доступа, который кончается в grace.
func enqueueSyncReset(tx Tx, subID int64, grace time.Time, leave bool, now time.Time) error {
	return enqueueSyncTask(tx, PanelSyncTask{SubID: subID, ResetTraffic: true, Grace: grace.Unix(), Leave: leave}, now)
}

// enqueueSyncAfterTrial ставит синхронизацию со сбросом счётчика трафика после покупки тарифа на месте пробного.
func enqueueSyncAfterTrial(tx Tx, subID int64, now time.Time) error {
	return enqueueSyncTask(tx, PanelSyncTask{SubID: subID, ResetTraffic: true, Trial: true}, now)
}

func enqueueSyncTask(tx Tx, t PanelSyncTask, now time.Time) error {
	body, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindPanelSync, body, now)
	return err
}

func enqueueAdmin(tx Tx, n AdminTask, now time.Time) error {
	body, err := json.Marshal(n)
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindNotifyAdmin, body, now)
	return err
}

func enqueueOwner(tx Tx, n AdminTask, now time.Time) error {
	body, err := json.Marshal(n)
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindNotifyOwner, body, now)
	return err
}

// enqueueNotify ставит уведомление абоненту в Telegram и письмом, смотря где его можно достать. В Telegram не ставит
// абоненту без Telegram и тому, кто заблокировал бота: Telegram всё равно откажет, а очередь будет повторять задачу впустую.
// Письмо ставится тому, у кого нет Telegram, и тому, кто выбрал письма.
func enqueueNotify(tx Tx, n NotifyTask, now time.Time) error {
	u, err := tx.User(n.UserID)
	if err != nil {
		return err
	}
	if u.TgID != 0 && u.UnreachableAt.IsZero() {
		body, err := json.Marshal(n)
		if err != nil {
			return err
		}
		if _, err := tx.Enqueue(KindNotifyUser, body, now); err != nil {
			return err
		}
	}
	if !mailWanted(u, n.Key) {
		return nil
	}
	return enqueueMail(tx, MailTask{UserID: n.UserID, Key: n.Key, Vars: n.Vars}, now)
}
