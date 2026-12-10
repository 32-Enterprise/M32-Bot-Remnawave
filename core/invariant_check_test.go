package core_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/32-Enterprise/worker/core"
)

var reasons = []core.Reason{core.ReasonTopup, core.ReasonBuy, core.ReasonPromo, core.ReasonReferral, core.ReasonAdmin, core.ReasonRefund, core.ReasonImport, core.ReasonWithdraw, core.ReasonRefBack}

// check проверяет инварианты денег после шага. nil: всё сходится.
func (w *world) check() error {
	sums, admin, topups, err := w.checkLedger()
	if err != nil {
		return err
	}
	for _, u := range w.users {
		if err := w.checkUser(u.ID, sums[u.ID], admin[u.ID]); err != nil {
			return err
		}
	}
	if err := w.checkPayments(topups); err != nil {
		return err
	}
	return w.checkTasks(w.lastTask)
}

// checkLedger проходит всю историю денег: у каждой строки есть причина и ссылка (у ручной правки админ
// и комментарий), пара «тип и номер» ссылки двигает деньги один раз. Отдаёт суммы по абонентам, число ручных
// правок и сколько раз зачислен каждый платёж.
func (w *world) checkLedger() (sums map[int64]int64, admin map[int64]int, topups map[int64]int, err error) {
	sums, admin, topups = map[int64]int64{}, map[int64]int{}, map[int64]int{}
	refs := map[string]bool{}
	for _, e := range w.st.AllLedger() {
		sums[e.UserID] += e.Amount
		switch {
		case !slices.Contains(reasons, e.Reason):
			return nil, nil, nil, fmt.Errorf("абонент %d: строка истории %d без причины: %q", e.UserID, e.ID, e.Reason)
		case e.Reason == core.ReasonAdmin && (e.AdminID == 0 || e.Comment == ""):
			return nil, nil, nil, fmt.Errorf("абонент %d: ручная правка %d без админа или комментария", e.UserID, e.ID)
		case e.Reason != core.ReasonAdmin && e.RefType == "":
			return nil, nil, nil, fmt.Errorf("абонент %d: строка истории %d (%s) без ссылки", e.UserID, e.ID, e.Reason)
		}
		if e.Reason == core.ReasonAdmin {
			admin[e.UserID]++
		}
		if e.RefID != 0 {
			k := fmt.Sprintf("%s|%d", e.RefType, e.RefID)
			if refs[k] {
				return nil, nil, nil, fmt.Errorf("ссылка %s двинула деньги второй раз (строка %d)", k, e.ID)
			}
			refs[k] = true
		}
		if e.RefType == "payment" {
			topups[e.RefID]++
		}
	}
	return sums, admin, topups, nil
}

// checkUser: баланс равен сумме истории и не меньше нуля, ручных правок в истории столько, сколько прошло
// ключей повтора, срок подписки не уменьшился.
func (w *world) checkUser(uid, sum int64, admin int) error {
	u, err := w.st.User(w.ctx, uid)
	if err != nil {
		return err
	}
	switch {
	case sum != u.Balance:
		return fmt.Errorf("абонент %d: баланс %d, сумма истории %d", uid, u.Balance, sum)
	case u.Balance < 0:
		return fmt.Errorf("абонент %d: баланс %d меньше нуля", uid, u.Balance)
	case admin != w.adjusts[uid]:
		return fmt.Errorf("абонент %d: ручных правок в истории %d, прошло по ключам %d", uid, admin, w.adjusts[uid])
	}
	return w.checkExpiry(uid)
}

// checkExpiry: срок подписки не уменьшается и подписка не пропадает, кроме возврата.
func (w *world) checkExpiry(uid int64) error {
	sub, err := w.st.SubByUser(w.ctx, uid)
	if errors.Is(err, core.ErrNotFound) {
		if _, had := w.expires[uid]; had {
			return fmt.Errorf("абонент %d: подписка пропала", uid)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if was, ok := w.expires[uid]; ok && sub.ExpiresAt.Before(was) && !w.shrink[uid] {
		return fmt.Errorf("абонент %d: срок подписки уменьшился с %s до %s", uid, was.Format(dateFmt), sub.ExpiresAt.Format(dateFmt))
	}
	w.expires[uid] = sub.ExpiresAt
	return nil
}

const dateFmt = "2006-01-02 15:04"

// checkPayments: оплаченный платёж зачислен ровно один раз, неоплаченный ни разу, один номер кассы
// оплачен у одного платежа.
func (w *world) checkPayments(topups map[int64]int) error {
	ext := map[string]int64{}
	for _, p := range w.st.AllPayments() {
		paid := !p.PaidAt.IsZero()
		switch n := topups[p.ID]; {
		case paid && n != 1:
			return fmt.Errorf("платёж %d оплачен, зачислен %d раз", p.ID, n)
		case !paid && n != 0:
			return fmt.Errorf("платёж %d не оплачен (%s), зачислен %d раз", p.ID, p.Status, n)
		}
		if !paid {
			continue
		}
		k := p.Gateway + "|" + p.ExternalID
		if other, ok := ext[k]; ok {
			return fmt.Errorf("номер кассы %s оплачен у платежей %d и %d", k, other, p.ID)
		}
		ext[k] = p.ID
	}
	return nil
}

// checkTasks: каждая задача очереди новее after относится к существующему абоненту и подписке.
func (w *world) checkTasks(after int64) error {
	for _, task := range w.st.Tasks() {
		if task.ID <= after {
			continue
		}
		w.lastTask = max(w.lastTask, task.ID)
		var ref struct {
			UserID int64 `json:"user_id"`
			SubID  int64 `json:"sub_id"`
		}
		if err := json.Unmarshal(task.Payload, &ref); err != nil {
			return fmt.Errorf("задача %d %s: %w", task.ID, task.Kind, err)
		}
		if ref.UserID != 0 {
			if _, err := w.st.User(w.ctx, ref.UserID); err != nil {
				return fmt.Errorf("задача %d %s: абонент %d: %w", task.ID, task.Kind, ref.UserID, err)
			}
		}
		if ref.SubID != 0 {
			err := w.st.Tx(w.ctx, func(tx core.Tx) error {
				sub, err := tx.Sub(ref.SubID)
				if err == nil {
					_, err = tx.User(sub.UserID)
				}
				return err
			})
			if err != nil {
				return fmt.Errorf("задача %d %s: подписка %d: %w", task.ID, task.Kind, ref.SubID, err)
			}
		}
	}
	return nil
}
