package coretest

import (
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Inspect это хранилище ядра вместе с тем, что тесты ядра читают и правят мимо ядра. Его реализуют фейк Store
// и обвязка над SQLite (core/env_test.go поверх store.Inspector): одни и те же тесты идут на обоих хранилищах.
type Inspect interface {
	core.Store
	// Audit отдаёт журнал действий админов в порядке записи.
	Audit() []core.AuditEntry
	// Tasks отдаёт все задачи очереди, и выполненные тоже, в порядке появления.
	Tasks() []core.Task
	// DropTasks очищает очередь.
	DropTasks()
	// Pending считает невыполненные задачи вида kind.
	Pending(kind string) int
	// Payment отдаёт платёж; нет такого: пустой платёж.
	Payment(id int64) core.Payment
	// AllPayments отдаёт все платежи по порядку номеров.
	AllPayments() []core.Payment
	// AllLedger отдаёт всю историю денег всех абонентов в порядке записи.
	AllLedger() []core.LedgerEntry
	// SetUser подменяет абонента в обход ядра, баланс тоже.
	SetUser(u core.User)
	// SetSub подменяет подписку в обход сценариев ядра.
	SetSub(sub core.Subscription)
	// CampaignOf отдаёт кампанию, за которой закреплён абонент (0, если ни за какой).
	CampaignOf(userID int64) int64
	// Connected отдаёт запомненное первое подключение абонента: нулевое время, если его нет.
	Connected(userID int64) time.Time
	// StoredSetting и StoredText отдают строку настройки и правку текста, записанные транзакцией ядра.
	StoredSetting(key string) (string, bool)
	StoredText(key, lang string) (string, bool)
	// AccountLinks отдаёт журнал связываний аккаунтов.
	AccountLinks() []core.AccountLink
	// DeleteTariff удаляет тариф, как админ руками в базе.
	DeleteTariff(id int64)
	// Fingerprint это состояние строкой без журнала действий, отметок уведомлений и тревог админам.
	Fingerprint() string
}

var _ Inspect = (*Store)(nil)
