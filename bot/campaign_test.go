package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestStartCampaignLink(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	camp, err := e.c.SaveCampaign(ctx, e.c.ConsoleActor(), core.Campaign{Code: "blog1", Name: "Блог", PartnerPercent: 20, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	e.text(t, userTg, "/start c_blog1")
	if got := render(e.api.take()); !strings.Contains(got, "## Главное меню") {
		t.Fatalf("вход по ссылке кампании: %s", got)
	}
	u, err := e.c.UserByTg(ctx, userTg)
	if err != nil {
		t.Fatal(err)
	}
	// Запуск считается, закрепление проверяет отчёт: абонент новый и из этой кампании.
	from := t0.AddDate(0, 0, -1)
	rep, err := e.c.CampaignReport(ctx, e.c.ConsoleActor(), camp.ID, from, from.AddDate(0, 0, 3))
	if err != nil || rep.Hits != 1 || rep.New != 1 {
		t.Fatalf("отчёт: %+v %v", rep, err)
	}
	// Повторный запуск по ссылке засчитывается, новым не становится.
	e.text(t, userTg, "/start c_blog1")
	e.api.take()
	rep, _ = e.c.CampaignReport(ctx, e.c.ConsoleActor(), camp.ID, from, from.AddDate(0, 0, 3))
	if rep.Hits != 2 || rep.New != 1 {
		t.Fatalf("после второго запуска: %+v", rep)
	}
	_ = u
	// Неизвестный код не мешает входу.
	e.text(t, friendTg, "/start c_unknown")
	if got := render(e.api.take()); !strings.Contains(got, "## Главное меню") {
		t.Fatalf("неизвестная кампания: %s", got)
	}
}

func TestStartCampaignArgParsing(t *testing.T) {
	for in, want := range map[string]string{"/start c_blog1": "blog1", "/start c_": "", "/start ref_abc": "", "/start": "", "/help c_x": "", "/start c_a b": ""} {
		if got := campaignFromStart(in); got != want {
			t.Errorf("%q: %q, ждали %q", in, got, want)
		}
	}
}
