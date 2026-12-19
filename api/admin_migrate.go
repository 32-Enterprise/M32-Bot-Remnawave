package api

import (
	"cmp"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// backupTimeout это сколько может идти запрос с файлом бэкапа или пробный прогон импорта: сотни мегабайт по медленной
// сети и чтение всей панели не укладываются в общие пределы сервера, поэтому только этим запросам они длиннее.
const backupTimeout = 30 * time.Minute

// AdminBotSkip это пропущенная запись бэкапа: абонент или промокод с исходным id в боте.
type AdminBotSkip struct {
	Ref    int64  `json:"ref"`
	Promo  bool   `json:"promo"`
	Reason string `json:"reason"`
}

// AdminBotWarning это запись бэкапа, прочитанная не полностью: таблица, исходный id и что не так.
type AdminBotWarning struct {
	Table  string `json:"table"`
	Ref    int64  `json:"ref"`
	Reason string `json:"reason"`
}

// AdminBotImportReport это отчёт переезда из чужого бота: сколько будет перенесено и что пропущено. Суммы в копейках.
type AdminBotImportReport struct {
	Source       string              `json:"source"`
	Created      int                 `json:"created"`  // новых абонентов
	Filled       int                 `json:"filled"`   // были у нас пустыми, дополнены
	Kept         int                 `json:"kept"`     // были у нас с деньгами или подпиской
	Balances     int                 `json:"balances"` // перенесено балансов
	BalanceSum   int64               `json:"balance_sum"`
	Subs         int                 `json:"subs"`
	Referrals    int                 `json:"referrals"`
	Promos       int                 `json:"promos"`
	PromosOff    int                 `json:"promos_off"` // из них выключены: без предела активаций
	PromoUses    int                 `json:"promo_uses"`
	Bans         int                 `json:"bans"`
	Reasons      []AdminImportReason `json:"reasons"`  // частые первыми
	Skipped      []AdminBotSkip      `json:"skipped"`  // первые из пропущенных, для примера
	Warnings     []AdminBotWarning   `json:"warnings"` // первые предупреждения разбора
	WarningCount int                 `json:"warning_count"`
}

// migratePreview это пробный прогон переезда по загруженному бэкапу. Бот в адресе: ?source=bedolaga или remnashop.
func (a *adminAPI) migratePreview(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	body, err := backupBody(w, r)
	if err != nil {
		return nil, err
	}
	rep, err := a.d.Core.PreviewBotImport(r.Context(), ad.Actor, core.MigSource(r.URL.Query().Get("source")), body)
	if err != nil {
		return nil, err
	}
	return botImportReport(rep), nil
}

// migrateApply сохраняет бэкап и просит владельца нажать «Да» в Telegram: переезд идёт только после него.
func (a *adminAPI) migrateApply(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	body, err := backupBody(w, r)
	if err != nil {
		return nil, err
	}
	return pendingResult(a.d.Core.RequestBotImport(r.Context(), ad.Actor, core.MigSource(r.URL.Query().Get("source")), body))
}

// backupBody это тело запроса с файлом бэкапа. Длина нужна заранее: файл больше предела отклоняется до чтения,
// а тело без длины не принимается.
func backupBody(w http.ResponseWriter, r *http.Request) (io.Reader, error) {
	switch {
	case r.ContentLength <= 0:
		return nil, core.ErrInvalid
	case r.ContentLength > core.MaxBotBackup:
		return nil, core.ErrBackupTooBig
	}
	if err := longRequest(w); err != nil {
		return nil, err
	}
	return http.MaxBytesReader(w, r.Body, core.MaxBotBackup), nil
}

// longRequest продлевает сроки чтения и записи этого запроса до backupTimeout.
func longRequest(w http.ResponseWriter) error {
	rc := http.NewResponseController(w)
	until := time.Now().Add(backupTimeout)
	for _, set := range []func(time.Time) error{rc.SetReadDeadline, rc.SetWriteDeadline} {
		// Без своего соединения (тестовый ответ) сроки не меняются: это не ошибка.
		if err := set(until); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
	}
	return nil
}

func botImportReport(rep core.BotImportReport) AdminBotImportReport {
	out := AdminBotImportReport{Source: string(rep.Source), Created: rep.Created, Filled: rep.Filled, Kept: rep.Kept,
		Balances: rep.Balances, BalanceSum: rep.BalanceSum, Subs: rep.Subs, Referrals: rep.Referrals, Promos: rep.Promos,
		PromosOff: rep.PromosOff, PromoUses: rep.PromoUses, Bans: rep.Bans, WarningCount: rep.WarningCount,
		Reasons: []AdminImportReason{}, Skipped: []AdminBotSkip{}, Warnings: []AdminBotWarning{}}
	for reason, n := range rep.Reasons {
		out.Reasons = append(out.Reasons, AdminImportReason{Reason: reason, Count: n})
	}
	// Частые причины первыми, при равенстве по алфавиту: отчёт не прыгает от запуска к запуску.
	slices.SortFunc(out.Reasons, func(x, y AdminImportReason) int {
		return cmp.Or(cmp.Compare(y.Count, x.Count), cmp.Compare(x.Reason, y.Reason))
	})
	for _, s := range rep.Skipped {
		out.Skipped = append(out.Skipped, AdminBotSkip{Ref: s.Ref, Promo: s.Promo, Reason: s.Reason})
	}
	for _, w := range rep.Warnings {
		out.Warnings = append(out.Warnings, AdminBotWarning{Table: w.Table, Ref: w.Ref, Reason: w.Reason})
	}
	return out
}
