package bot

import (
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Кнопка из старого сообщения или из версии бота до перезапуска не оставляет абонента в тупике: меню с подсказкой
// сверху или ошибка с кнопкой шага, и нажатие всегда получает ответ. Сообщение старше 48 часов не правится:
// тот же ответ приходит новым сообщением.
func TestStaleButtons(t *testing.T) {
	cases := []struct {
		name    string
		data    func(tr core.Tariff) string
		notice  string // начало текста
		buttons string // данные кнопки шага, «m» значит меню целиком под подсказкой
	}{
		{"неизвестное действие", func(core.Tariff) string { return "old:1" }, "Кнопка устарела", "m"},
		{"данные не разобрать", func(core.Tariff) string { return "bt:1:2:3:4:5:6" }, "Кнопка устарела", "m"},
		{"чужие знаки в данных", func(core.Tariff) string { return "bt:<1>" }, "Кнопка устарела", "m"},
		{"тарифа больше нет", func(core.Tariff) string { return "bt:999" }, "Этого уже нет", "m"},
		{"старая кнопка без аргументов", func(core.Tariff) string { return "bok" }, "Не получилось выполнить", "m"},
		{"срок тарифа убран", func(tr core.Tariff) string { return "bp:" + strconv.FormatInt(tr.ID, 10) + ":7" }, "Этого срока больше нет", "buy"},
	}
	for _, c := range cases {
		for _, old := range []bool{false, true} {
			t.Run(c.name+map[bool]string{false: "", true: ", сообщение старше 48 часов"}[old], func(t *testing.T) {
				e := newEnv(t)
				e.start(t)
				tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
				// Перезапуск: память бота пустая, база та же.
				e.b = New(Options{Core: e.c, Texts: e.tx, API: e.api, Config: e.cfg, Now: e.clock.Now, Name: "workerbot"})
				if old {
					e.api.editErr = &tg.Error{Code: 400, Description: "Bad Request: message can't be edited"}
				}
				e.press(t, userTg, 5, c.data(tr))
				calls := e.api.take()
				var shown call
				for _, cl := range calls {
					if cl.method == "send" || cl.method == "edit" && !old {
						shown = cl
					}
				}
				got := render(calls)
				menu := c.buttons == "m" && strings.Contains(shown.text, "## Главное меню") && strings.Contains(buttons(shown), "buy")
				step := c.buttons != "m" && strings.HasPrefix(buttons(shown), c.buttons+"|m")
				if !strings.HasPrefix(shown.text, c.notice) || !menu && !step {
					t.Fatalf("ждали %q и кнопку %q: %s", c.notice, c.buttons, got)
				}
				if calls[len(calls)-1].method != "answer" {
					t.Fatalf("нажатие без ответа: %s", got)
				}
			})
		}
	}
}

// Устаревшая или чужая ссылка входа на сайт и привязки: ошибка с кодом и кнопкой меню, не тупик.
func TestStaleStartLinks(t *testing.T) {
	for _, arg := range []string{"web_" + strings.Repeat("a", 40), "link_" + strings.Repeat("b", 40)} {
		e := newEnv(t)
		e.start(t)
		e.text(t, userTg, "/start "+arg)
		calls := e.api.take()
		if len(calls) == 0 || !strings.Contains(calls[len(calls)-1].text, "Код E") || !strings.HasSuffix(buttons(calls[len(calls)-1]), "m") {
			t.Fatalf("%s: %s", arg, render(calls))
		}
	}
}
