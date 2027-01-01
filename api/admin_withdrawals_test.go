package api

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// withdrawal пишет открытую заявку абонента tg прямо в хранилище: админке не важно, откуда деньги.
func (e *adminEnv) withdrawal(tg, amount int64, details string) int64 {
	e.t.Helper()
	u, err := e.c.Register(contextBG, tg, fmt.Sprintf("user%d", tg), "ru")
	if err != nil {
		e.t.Fatal(err)
	}
	var id int64
	err = e.st.Tx(contextBG, func(tx core.Tx) error {
		id, err = tx.CreateWithdrawal(core.Withdrawal{UserID: u.ID, Amount: amount, Details: details, CreatedAt: e.clock.Now()})
		return err
	})
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

// Заявки на вывод в админке: список с маской реквизитов, карточка целиком, «Выплачено» и «Отказано» с причиной,
// счётчик открытых в меню. Без права grant закрыто.
func TestAdminWithdrawals(t *testing.T) {
	e := newAdminEnv(t)
	a := e.withdrawal(3001, 150000, "Карта 0000 0000 0000 1234")
	b := e.withdrawal(3002, 60000, "+7 000 000-00-00")
	rec := e.get(e.owner, "/api/admin/withdrawals")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "0000 0000 1234") {
		t.Fatalf("список: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_withdrawals_list", rec.Body.Bytes())
	if rec = e.get(e.owner, "/api/admin/withdrawals?status=lost"); rec.Code != 400 {
		t.Errorf("плохой статус: %d", rec.Code)
	}
	if rec = e.get(e.owner, "/api/admin/withdrawals?q=user3002"); rec.Code != 200 || strings.Contains(rec.Body.String(), "user3001") {
		t.Errorf("поиск: %d %s", rec.Code, rec.Body)
	}
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/withdrawals/%d", a))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"details":"Карта 0000 0000 0000 1234"`) {
		t.Fatalf("карточка: %d %s", rec.Code, rec.Body)
	}
	if rec = e.get(e.owner, "/api/admin/menu"); !strings.Contains(rec.Body.String(), `"open_withdrawals":2`) {
		t.Errorf("меню: %s", rec.Body)
	}
	stats := e.helper(50, core.PermStats)
	for _, path := range []string{"/api/admin/withdrawals", fmt.Sprintf("/api/admin/withdrawals/%d", a)} {
		if rec = e.get(stats, path); rec.Code != 403 {
			t.Errorf("помощник без grant %s: %d", path, rec.Code)
		}
	}
	reject := fmt.Sprintf("/api/admin/withdrawals/%d/reject", b)
	if rec = e.post(e.owner, reject, `{"reason":"  "}`); rec.Code != 400 || errCode(t, rec) != core.ErrWithdrawNoReason.Code {
		t.Errorf("отказ без причины: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, reject, `{"reason":"Номер телефона без банка"}`); rec.Code != 200 {
		t.Fatalf("отказ: %d %s", rec.Code, rec.Body)
	}
	paid := fmt.Sprintf("/api/admin/withdrawals/%d/paid", a)
	if rec = e.post(e.owner, paid, `{}`); rec.Code != 200 {
		t.Fatalf("выплата: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, paid, `{}`); rec.Code != 409 || errCode(t, rec) != core.ErrWithdrawDecided.Code {
		t.Errorf("вторая выплата: %d %s", rec.Code, rec.Body)
	}
	if rec = e.get(e.owner, "/api/admin/withdrawals?status=open"); !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Errorf("открытые после решений: %s", rec.Body)
	}
}

// «Взять в выплату»: карточка показывает, когда заявку взяли, повтор не меняет время, решённую взять нельзя.
func TestAdminWithdrawalTake(t *testing.T) {
	e := newAdminEnv(t)
	id := e.withdrawal(3001, 150000, "Карта 0000 0000 0000 1234")
	path := fmt.Sprintf("/api/admin/withdrawals/%d", id)
	var c AdminWithdrawalCard
	decode(t, e.get(e.owner, path), &c)
	if c.Item.TakenAt != nil {
		t.Fatalf("не взятая заявка: %+v", c.Item)
	}
	if rec := e.post(e.owner, path+"/take", `{}`); rec.Code != 200 {
		t.Fatalf("взять в выплату: %d %s", rec.Code, rec.Body)
	}
	decode(t, e.get(e.owner, path), &c)
	if c.Item.Status != "open" || c.Item.TakenAt == nil || !c.Item.TakenAt.Equal(e.clock.Now().Truncate(time.Second)) {
		t.Fatalf("взятая заявка: %+v", c.Item)
	}
	taken := *c.Item.TakenAt
	e.clock.Add(time.Minute)
	if rec := e.post(e.owner, path+"/take", `{}`); rec.Code != 200 {
		t.Fatalf("второе взятие: %d %s", rec.Code, rec.Body)
	}
	decode(t, e.get(e.owner, path), &c)
	if !c.Item.TakenAt.Equal(taken) {
		t.Fatalf("второе взятие сдвинуло время: %v, было %v", c.Item.TakenAt, taken)
	}
	if rec := e.post(e.owner, path+"/paid", `{}`); rec.Code != 200 {
		t.Fatalf("выплата: %d %s", rec.Code, rec.Body)
	}
	if rec := e.post(e.owner, path+"/take", `{}`); rec.Code != 409 || errCode(t, rec) != core.ErrWithdrawDecided.Code {
		t.Errorf("взять выплаченную: %d %s", rec.Code, rec.Body)
	}
}

// Карточка заявки показывает бонусы на удержании (ref.withdraw_hold_days, по умолчанию 14 дней): сколько станет
// доступно к выводу позже и когда. Без них владелец видел бы «можно вывести ещё 0» и не знал, что деньги будут.
func TestAdminWithdrawalHeld(t *testing.T) {
	e := newAdminEnv(t)
	id := e.withdrawal(3001, 10000, "Карта 0000 0000 0000 1234")
	err := e.st.Tx(contextBG, func(tx core.Tx) error {
		u, err := tx.UserByTg(3001)
		if err != nil {
			return err
		}
		_, err = tx.AddLedger(core.LedgerEntry{UserID: u.ID, Amount: 50000, Reason: core.ReasonReferral,
			RefType: core.RefRefBuy, RefID: 1, CreatedAt: e.clock.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	var c AdminWithdrawalCard
	decode(t, e.get(e.owner, fmt.Sprintf("/api/admin/withdrawals/%d", id)), &c)
	want := e.clock.Now().Add(14 * 24 * time.Hour)
	if c.Available != 0 || c.Later != 40000 || c.LaterAt == nil || !c.LaterAt.Equal(want) {
		t.Fatalf("карточка: можно вывести %d, позже %d с %v, ждали 40000 с %v", c.Available, c.Later, c.LaterAt, want)
	}
}
