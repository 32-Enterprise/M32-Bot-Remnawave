package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Действие помощника, которое ждёт «Да» владельца, после «Да» проверяет право автора заново: помощника лишили
// права или отключили между запросом и «Да», действие не выполняется. Без этого то же действие выполняется.
func TestApprovedActionRechecksRight(t *testing.T) {
	cases := []struct {
		name    string
		perm    core.Perm
		request func(ctx context.Context, f *permFix, a core.Actor) (int64, error)
		done    func(ctx context.Context, f *permFix) bool
	}{
		{"правка тарифа", core.PermTariffs, func(ctx context.Context, f *permFix, a core.Actor) (int64, error) {
			tr := f.tariff
			tr.Periods = []core.Period{{Days: 30, Price: 200}}
			res, err := f.c.SaveTariffAs(ctx, a, tr)
			return res.ConfirmID, err
		}, func(ctx context.Context, f *permFix) bool {
			tr, err := f.c.Tariff(ctx, f.tariff.ID)
			return err == nil && tr.Periods[0].Price == 200
		}},
		{"запуск рассылки", core.PermBroadcast, func(ctx context.Context, f *permFix, a core.Actor) (int64, error) {
			return idOf(f.c.StartBroadcast(ctx, a, f.bc))
		}, func(ctx context.Context, f *permFix) bool {
			b, err := f.c.BroadcastByID(ctx, core.AsActor(owner), f.bc)
			return err == nil && b.Status != core.BcDraft
		}},
		{"внешнее действие", core.PermStats, func(ctx context.Context, f *permFix, a core.Actor) (int64, error) {
			return idOf(f.c.RequestAction(ctx, a, "export", map[string]string{"what": "users"}))
		}, func(_ context.Context, f *permFix) bool { return f.exported > 0 }},
	}
	const tg = 50
	for _, c := range cases {
		for _, lose := range []string{"", "лишили права", "отключили"} {
			t.Run(c.name+" "+lose, func(t *testing.T) {
				ctx := context.Background()
				f := newPermFix(t)
				f.ownerYes(t)(f.c.RequestAddHelper(ctx, core.AsActor(owner), tg, []core.Perm{c.perm, core.PermUsers}, helpPw))
				id, err := c.request(ctx, f, core.AsActor(tg))
				if err != nil || id == 0 {
					t.Fatalf("заявка помощника: %d %v", id, err)
				}
				switch lose {
				case "лишили права":
					f.ownerYes(t)(f.c.RequestAddHelper(ctx, core.AsActor(owner), tg, []core.Perm{core.PermUsers}, helpPw))
				case "отключили":
					f.ownerYes(t)(f.c.RequestRemoveHelper(ctx, core.AsActor(owner), tg))
				}
				err = f.c.AnswerConfirm(ctx, id, owner, true)
				done := c.done(ctx, f)
				if lose == "" {
					if err != nil || !done {
						t.Fatalf("право на месте: действие не выполнено: %v", err)
					}
					return
				}
				if !refused(err) || done {
					t.Fatalf("действие выполнено без права: %v, выполнено %v", err, done)
				}
			})
		}
	}
}

// ownerYes подтверждает владельцем заявку, которую вернул вызов: f.ownerYes(t)(f.c.RequestAddHelper(...)).
func (f *permFix) ownerYes(t *testing.T) func(core.Pending, error) {
	return func(p core.Pending, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if err := f.c.AnswerConfirm(context.Background(), p.ID, owner, true); err != nil {
			t.Fatal(err)
		}
	}
}

// idOf отдаёт номер заявки из ответа функции, которая её создала.
func idOf(p core.Pending, err error) (int64, error) { return p.ID, err }

// Повторное добавление помощника с другими правами меняет права, а дата добавления остаётся прежней, как в SQLite.
func TestHelperReaddedKeepsCreatedAt(t *testing.T) {
	ctx := context.Background()
	f := newPermFix(t)
	f.ownerYes(t)(f.c.RequestAddHelper(ctx, core.AsActor(owner), 50, []core.Perm{core.PermStats}, helpPw))
	added := f.clock.Now()
	f.clock.Add(24 * time.Hour)
	f.ownerYes(t)(f.c.RequestAddHelper(ctx, core.AsActor(owner), 50, []core.Perm{core.PermUsers}, helpPw))
	team, err := f.c.Team(ctx, core.AsActor(owner))
	if err != nil || len(team) != 2 {
		t.Fatalf("команда: %d %v", len(team), err)
	}
	if h := team[1]; !h.CreatedAt.Equal(added) || len(h.Perms) != 1 || h.Perms[0] != core.PermUsers {
		t.Fatalf("помощник после повторного добавления: права %v, дата %v, добавлен %v", h.Perms, h.CreatedAt, added)
	}
}

// Повторное добавление помощника (так владелец меняет ему пароль и права) закрывает его открытые сессии: старая
// вкладка с прежним меню требует входа, а новый пароль открывает сессию с новыми правами.
func TestReAddHelperClosesSessions(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	e.addHelper(t, core.PermUsers, core.PermPromo)
	old := e.login(t, helper, helpPw)
	if _, _, _, err := e.c.SessionAdmin(ctx, old, core.LoginInfo{IP: info}); err != nil {
		t.Fatal(err)
	}
	const newPw = "helper-password-2"
	id, err := e.c.RequestAddHelper(ctx, core.AsActor(owner), helper, []core.Perm{core.PermUsers}, newPw)
	if err != nil {
		t.Fatal(err)
	}
	e.approve(t, id.ID)
	if _, _, _, err := e.c.SessionAdmin(ctx, old, core.LoginInfo{IP: info}); !errors.Is(err, core.ErrSessionGone) {
		t.Fatalf("сессия, открытая до смены пароля и прав: %v", err)
	}
	if list, err := e.c.Sessions(ctx, core.AsActor(owner)); err != nil || len(list) != 0 {
		t.Fatalf("открытые сессии после смены: %+v %v", list, err)
	}
	fresh := e.login(t, helper, newPw)
	if _, a, _, err := e.c.SessionAdmin(ctx, fresh, core.LoginInfo{IP: info}); err != nil || !slices.Equal(a.Perms, []core.Perm{core.PermUsers}) {
		t.Fatalf("вход с новым паролем: права %v, %v", a.Perms, err)
	}
}
