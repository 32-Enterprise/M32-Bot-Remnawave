package core_test

import (
	"context"
	"testing"
	"time"
)

// Почтовый аккаунт купил подписку с привязанным Telegram, потом привязку отменили, и этим Telegram зашли в бота заново.
// Почтовый аккаунт остаётся со своим пользователем панели u<Telegram ID> и своей ссылкой, а новый аккаунт по этому
// имени его не берёт: заводит своего. Так и когда панель во время отмены не отвечала.
func TestUnlinkedTelegramGetsOwnPanelUser(t *testing.T) {
	for _, down := range []bool{false, true} {
		name := "панель отвечает"
		if down {
			name = "панель не отвечала"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEmailEnv(t)
			e.linkTg(t, e.u.ID, 777)
			e.bought2(t)
			mine, err := e.c.Sub(ctx, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			before, ok := e.panel.User("u777")
			if !ok || before.Ref != mine.PanelUUID {
				t.Fatalf("в панели под u777 %+v (%v), у подписки %q", before, ok, mine.PanelUUID)
			}
			e.panel.SetDown(down)
			if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			n, err := e.c.Register(ctx, 777, "x", "ru")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Trial(ctx, n.ID); err != nil {
				t.Fatal(err)
			}
			e.panel.SetDown(false)
			e.process(t) // панель не отвечала: повтор синхронизации почтового аккаунта ещё не подошёл
			theirs, err := e.c.Sub(ctx, n.ID)
			if err != nil || theirs.PanelUUID == "" || theirs.PanelUUID == mine.PanelUUID || theirs.SubURL == mine.SubURL {
				t.Fatalf("подписка нового аккаунта %q %s, почтового %q %s (%v)", theirs.PanelUUID, theirs.SubURL, mine.PanelUUID, mine.SubURL, err)
			}
			e.clock.Add(time.Minute)
			e.process(t)
			if after, _ := e.panel.User("u777"); after.Ref != mine.PanelUUID || !after.ExpireAt.Equal(before.ExpireAt) || after.TgID != 0 {
				t.Fatalf("пользователь почтового аккаунта в панели: %+v, был %+v", after, before)
			}
			if s, _ := e.c.Sub(ctx, e.u.ID); s.PanelUUID != mine.PanelUUID || s.SubURL != mine.SubURL {
				t.Fatalf("почтовый аккаунт ушёл на %q %s, был на %q %s", s.PanelUUID, s.SubURL, mine.PanelUUID, mine.SubURL)
			}
			if diff, err := e.c.Reconcile(ctx); err != nil || diff != 0 {
				t.Fatalf("сверка: расхождений %d (%v)", diff, err)
			}
			if again, _ := e.c.Sub(ctx, n.ID); again.PanelUUID != theirs.PanelUUID {
				t.Fatalf("подписка нового аккаунта ушла на %q", again.PanelUUID)
			}
		})
	}
}
