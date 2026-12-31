package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
	"github.com/32-Enterprise/worker/tg"
)

// adminCodes это ошибки админки и входа в неё: абонент их не видит (раздел 3 отчёта).
var adminCodes = map[string]bool{
	"E1051": true, "E1052": true, "E1053": true, "E1054": true, "E1055": true, "E1056": true, "E1057": true, "E1058": true, "E1059": true,
	"E1060": true, "E1061": true, "E1062": true, "E1063": true, "E1064": true, "E1065": true,
	"E2002": true, "E2003": true, "E2050": true, "E4005": true, "E4050": true, "E4051": true, "E3060": true, "E3061": true, "E5080": true,
	// Форма правки тарифа или промокода устарела: отвечает только админке.
	"E3062": true, "E5050": true,
	"E6001": true, "E6003": true, "E6004": true, "E6005": true, "E6006": true, "E6007": true, "E6009": true, "E6010": true,
	// Свой дизайн Mini App: настройки и архив правит владелец, превью смотрит он же.
	"E7050": true, "E7051": true, "E7052": true, "E7060": true, "E7061": true, "E7062": true, "E7063": true, "E7064": true,
	"E7007": true,
	// Первая настройка: скрывается и проверяется только на своём экране админки.
	"E1080": true,
}

// bridgeCodes это ошибки моста своего дизайна: абонент видит их в дизайне Mini App, бот их не отдаёт. Кнопки
// шага у них нет, шаг говорит сам текст.
var bridgeCodes = map[string]bool{
	"E7001": true, "E7002": true, "E7003": true, "E7004": true, "E7005": true, "E7006": true, "E7008": true, "E7009": true,
	"E7010": true,
}

func defOf(key string) texts.Def {
	for _, d := range texts.Defs() {
		if d.Key == key {
			return d
		}
	}
	return texts.Def{}
}

// У каждой ошибки, которую видит абонент, есть строка в таблице следующего шага, тексты Ru и En,
// и вместе с кодом она влезает во всплывающее окно Telegram (200 знаков).
func TestErrNextCoversEveryCode(t *testing.T) {
	for _, ce := range core.Errors() {
		if adminCodes[ce.Code] || bridgeCodes[ce.Code] {
			if _, ok := errNext[ce.Code]; ok {
				t.Errorf("%s: ошибка админки или моста в таблице бота", ce.Code)
			}
			continue
		}
		next, ok := errNext[ce.Code]
		if !ok {
			t.Errorf("%s (%s): нет следующего шага в errNext", ce.Code, ce.Key)
			continue
		}
		for _, n := range strings.Fields(next) {
			if _, ok := nextButtons[n]; !ok && n != nextOK && n != nextMenu && n != nextRetry {
				t.Errorf("%s: неизвестный шаг %q", ce.Code, n)
			}
		}
		d := defOf(ce.Key)
		for lang, s := range map[string]string{"ru": d.Default, "en": d.En} {
			code := defOf("bot.err_code").Default
			if lang == "en" {
				code = defOf("bot.err_code").En
			}
			if s == "" {
				t.Errorf("%s: нет текста %s на %s", ce.Code, ce.Key, lang)
			}
			if n := utf8.RuneCountInString(s + "\n" + strings.ReplaceAll(code, "{code}", ce.Code)); n > 200 {
				t.Errorf("%s: с кодом %d знаков, окно Telegram режет на 200", ce.Code, n)
			}
		}
	}
}

// failReq это нажатие кнопки абонентом, после которого ядро вернуло ошибку.
func failReq(t *testing.T, e *env, cb bool) *req {
	t.Helper()
	u := e.start(t)
	r := &req{user: u, from: tg.User{ID: userTg}, chatID: userTg, lang: "ru"}
	if cb {
		r.msgID, r.cbID, r.press = 5, "cb1", "tpg:fake:30000"
	}
	return r
}

// buttons отдаёт данные кнопок по рядам: «buy|m» значит два ряда.
func buttons(c call) string {
	if c.markup == nil {
		return ""
	}
	var rows []string
	for _, row := range c.markup.InlineKeyboard {
		var out []string
		for _, b := range row {
			out = append(out, b.CallbackData)
		}
		rows = append(rows, strings.Join(out, ","))
	}
	return strings.Join(rows, "|")
}

func TestFailShowsNextStep(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		cb      bool
		method  string // edit, send, answer
		alert   bool
		buttons string
		has     string
	}{
		{"нет подписки: купить", core.ErrNoSub, true, "edit", false, "buy|m", "Код E3010"},
		{"обёрнутая ошибка ядра", fmt.Errorf("покупка: %w", core.ErrNoSub), true, "edit", false, "buy|m", "Код E3010"},
		{"не хватает денег: пополнить", core.ErrNotEnoughMoney, true, "edit", false, "tp|m", "Код E2001"},
		{"смена тарифа уже ждёт: моя подписка", core.ErrPlanQueued, true, "edit", false, "sub|m", "Код E3012"},
		{"подписка оформляется: повторить то же нажатие", core.ErrPanelPending, true, "edit", false, "tpg:fake:30000|m", "Код E3007"},
		{"общая ошибка: код, повторить и поддержка", errors.New("база упала"), true, "edit", false, "tpg:fake:30000,help|m", "Код E1006"},
		{"общая ошибка на текст: без повтора", errors.New("база упала"), false, "send", false, "help|m", "Код E1006"},
		{"действия не нужно: окно", core.ErrUnlimited, true, "answer", true, "", "E3013"},
		{"действия не нужно на текст: сообщение с меню", core.ErrPromoUsed, false, "send", false, "m", "Код E5002"},
		{"кнопка устарела: меню с подсказкой", core.ErrNotFound, true, "edit", false, "", "Код E1001"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			r := failReq(t, e, c.cb)
			if err := e.b.fail(context.Background(), r, c.err); err != nil {
				t.Fatal(err)
			}
			calls := e.api.take()
			got := render(calls)
			if len(calls) == 0 || calls[0].method != c.method || calls[0].alert != c.alert {
				t.Fatalf("ждали %s (окно %v): %s", c.method, c.alert, got)
			}
			if !strings.Contains(calls[0].text, c.has) {
				t.Fatalf("нет %q: %s", c.has, got)
			}
			if c.buttons != "" && buttons(calls[0]) != c.buttons {
				t.Fatalf("кнопки %q, ждали %q: %s", buttons(calls[0]), c.buttons, got)
			}
			if c.cb && !c.alert && (len(calls) < 2 || calls[len(calls)-1].method != "answer") {
				t.Fatalf("нажатие осталось без ответа: %s", got)
			}
		})
	}
}

// Ошибка экраном сверяется с эталоном: текст, код мелко строкой ниже, кнопка шага и меню.
func TestFailScreensGolden(t *testing.T) {
	for name, err := range map[string]error{"error_no_sub": core.ErrNoSub, "error_internal": errors.New("x"), "error_stale": core.ErrNotFound} {
		e := newEnv(t)
		if err := e.b.fail(context.Background(), failReq(t, e, true), err); err != nil {
			t.Fatal(err)
		}
		golden(t, name, e.api.take())
	}
	e := newEnv(t)
	r := failReq(t, e, true)
	r.lang = "en"
	if err := e.b.fail(context.Background(), r, core.ErrNoSub); err != nil {
		t.Fatal(err)
	}
	golden(t, "error_no_sub_en", e.api.take())
}

// Сбой ядра при входе (база не ответила) не оставляет кнопку с часиками: абонент видит общую ошибку с кодом.
func TestEnterFailureShowsCode(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.db.Close()
	e.press(t, userTg, 5, "m")
	got := render(e.api.take())
	if !strings.Contains(got, "Код E1006") || !strings.Contains(got, "== answer") {
		t.Fatalf("сбой входа без ответа: %s", got)
	}
}

// Админ в группе видит ошибку окном: экранов абонента в группе нет.
func TestFailForStaffIsAlert(t *testing.T) {
	e := newEnv(t)
	r := &req{lang: "ru", cbID: "cb", staff: true}
	if err := e.b.fail(context.Background(), r, core.ErrNoSub); err != nil {
		t.Fatal(err)
	}
	calls := e.api.take()
	if len(calls) != 1 || calls[0].method != "answer" || !calls[0].alert || !strings.Contains(calls[0].text, "E3010") {
		t.Fatalf("ошибка админа: %s", render(calls))
	}
}

// noStepNeeded это ошибки, после которых абоненту делать нечего: текст только говорит, что случилось.
var noStepNeeded = map[string]string{
	"E1002": "доступа нет, просить его не у кого",
	"E3013": "тариф и так без лимита, докупать нечего",
	"E3014": "докупка выключена админом, вернётся сама",
	"E3015": "вместо текста бот показывает экран согласия",
	"E3070": "автоплатёж выключен админом",
	"E3072": "автоплатёж и так не подключён",
	"E3075": "для короткого срока автоплатежа нет, оплата обычная",
	"E4003": "поддержка проверит платёж и напишет сама",
	"E5002": "промокод уже активирован, бонус получен",
	"E5003": "срок промокода вышел",
	"E5004": "активации промокода закончились",
	"E5005": "промокод не для этого абонента",
	"E5074": "подарки выключены админом",
	"E5090": "вывод денег выключен владельцем",
	"E5075": "смена тарифа подарком включится сама",
	"E5076": "подарок включится сам, продлить или сменить тариф можно после него",
	"E5077": "подарок уже вернулся, деньги на балансе",
	"E5078": "подарок закрыт возвратом платежа, ссылка не работает",
	"E6052": "вход по почте выключен, вход через Telegram остаётся на экране",
	"E6055": "аккаунт уже этот, делать нечего",
	"E6056": "к аккаунту уже привязана другая почта, второй не бывает",
	"E7005": "абонент сам отменил действие в дизайне",
}

var (
	stepRu = []string{"выберите", "пополните", "попробуйте", "напишите", "откройте", "пришлите", "подождите", "оформите",
		"загляните", "подпишитесь", "проверьте", "подтвердите", "отметьте", "посмотрите", "попросите", "отправьте", "войдите",
		"закройте", "начните", "запросите", "укажите", "создайте", "сократите", "возьмите"}
	stepEn = []string{"choose", "top up", "try", "contact", "open", "send", "wait", "get one", "check", "confirm", "tick",
		"review", "ask", "sign in", "close", "start", "request", "use another", "create", "shorten", "join", "see it"}
)

func hasStep(s string, verbs []string) bool {
	s = strings.ToLower(s)
	for _, v := range verbs {
		if strings.Contains(s, v) {
			return true
		}
	}
	return false
}

// Текст ошибки абонента говорит, что делать: глагол шага в тексте Ru и En или кнопка шага в errNext.
// Без шага только ошибки из noStepNeeded, где делать нечего.
func TestErrTextsSayWhatToDo(t *testing.T) {
	for _, ce := range core.Errors() {
		if adminCodes[ce.Code] {
			continue
		}
		button := false
		for _, n := range strings.Fields(errNext[ce.Code]) {
			_, ok := nextButtons[n]
			button = button || ok || n == nextRetry
		}
		d := defOf(ce.Key)
		if _, ok := noStepNeeded[ce.Code]; ok {
			if hasStep(d.Default, stepRu) || button {
				t.Errorf("%s: шаг есть, уберите код из noStepNeeded", ce.Code)
			}
			continue
		}
		if !button && !hasStep(d.Default, stepRu) {
			t.Errorf("%s: в тексте %q нет шага и нет кнопки шага", ce.Code, d.Default)
		}
		if !button && !hasStep(d.En, stepEn) {
			t.Errorf("%s: в En %q нет шага и нет кнопки шага", ce.Code, d.En)
		}
	}
}
