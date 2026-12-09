package core_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Кто сколько привёл: пригласившие по числу пришедших, сколько из них купили, сколько денег и дней начислено.
// Бонус, который пригласивший сам получил как приглашённый, в его начисленное не входит. Владелец сменил режим
// с денег на дни: начисленное до смены остаётся в списке.
func TestRefLeaders(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for k, v := range map[string]string{"ref.days": "7", "ref.welcome_bonus": "1000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.topup(t, 15000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	reg := func(tg int64, name, code string) core.User {
		t.Helper()
		u, err := e.c.RegisterRef(ctx, tg, name, "ru", code)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	var friends []core.User
	for i := range 5 {
		friends = append(friends, reg(int64(2000+i), "", e.user.RefCode))
	}
	buy := func(f core.User) {
		t.Helper()
		e.pay(t, f.ID, 15000)
		if _, err := e.c.Buy(ctx, f.ID, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
	}
	buy(friends[0])
	// Анна пришла от Ивана, заплатила и получила бонус приглашённого, сама привела одного.
	anna := reg(3001, "anna", e.user.RefCode)
	e.pay(t, anna.ID, 15000)
	reg(3002, "", anna.RefCode)
	if err := e.cfg.Set("ref.reward", "days"); err != nil {
		t.Fatal(err)
	}
	buy(friends[1])
	list, err := e.c.RefLeaders(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	want := []core.RefLeader{
		{UserID: e.user.ID, TgID: 1001, Username: "ivan", Invited: 6, Bought: 2, Earned: 1500, Days: 7},
		{UserID: anna.ID, TgID: 3001, Username: "anna", Invited: 1},
	}
	if !reflect.DeepEqual(list, want) {
		t.Fatalf("список\n%+v\nждали\n%+v", list, want)
	}
}

// Список до 100 строк, первыми те, у кого больше пришло; при равенстве раньше заведённый.
func TestRefLeadersLimit(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	code := func(u core.User, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return u.RefCode
	}
	for i := range int64(101) {
		code(e.c.RegisterRef(ctx, 5000+i, "", "ru", code(e.c.Register(ctx, 4000+i, "", "ru"))))
	}
	code(e.c.RegisterRef(ctx, 6000, "", "ru", e.user.RefCode))
	code(e.c.RegisterRef(ctx, 6001, "", "ru", e.user.RefCode))
	list, err := e.c.RefLeaders(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 100 || list[0].UserID != e.user.ID || list[0].Invited != 2 || list[1].TgID != 4000 || list[99].TgID != 4098 {
		t.Fatalf("строк %d, первые %+v %+v, последняя %+v", len(list), list[0], list[1], list[len(list)-1])
	}
}
