package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
)

// noticeNoButton это уведомления абоненту, под которыми кнопки нет, с причиной. Остальные несут кнопку шага.
var noticeNoButton = map[string]string{
	"notify.gift_claimed":          "сообщает, что друг забрал подарок: делать ничего не нужно",
	"notify.gift_closed":           "подарок закрыт возвратом платежа: делать ничего не нужно",
	"notify.plan_closed":           "смена тарифа закрыта возвратом платежа: делать ничего не нужно",
	"notify.support_reply":         "ответ поддержки: отвечают сообщением в этот же чат",
	"notify.link_email":            "о привязке: шаг нужен, только если это были не вы, «напишите в поддержку» в тексте",
	"notify.link_tg":               "о привязке: шаг нужен, только если это были не вы, «напишите в поддержку» в тексте",
	"notify.unlink_tg":             "об отвязке: шаг нужен, только если это были не вы, «напишите в поддержку» в тексте",
	"notify.recurring_resubscribe": "шаг «оформите автоплатёж при оплате» в тексте, оплата начинается с выбора тарифа",
}

// У каждого уведомления абоненту есть кнопка следующего шага или причина, почему её нет.
func TestEveryNoticeHasNextStep(t *testing.T) {
	for _, d := range texts.Defs() {
		if !strings.HasPrefix(d.Key, "notify.") {
			continue
		}
		_, btn := userButton[d.Key]
		_, none := noticeNoButton[d.Key]
		switch {
		case btn && none:
			t.Errorf("%s: и кнопка, и причина без кнопки", d.Key)
		case !btn && !none:
			t.Errorf("%s: уведомление без кнопки следующего шага", d.Key)
		}
	}
}

// Восемь уведомлений из аудита ведут туда, где следующий шаг. Кнопка раздела меню несёт метку «n»: это действие,
// в режиме Mini App оно открывает раздел, а не экран «Открыть приложение».
func TestNoticeButtons(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	for _, c := range []struct {
		key  string
		vars map[string]string
		want string
	}{
		{"notify.after_trial_unavailable", map[string]string{"tariff": "Месяц"}, "[(success) Выбрать тариф → buy:n]"},
		{"notify.plan_dropped", map[string]string{"amount": "30000"}, "[(primary) Баланс → bal:n]"},
		{"notify.gift_refunded", map[string]string{"amount": "30000"}, "[(primary) Баланс → bal:n]"},
		{"notify.gift_plan_dropped", nil, "[(success) Купить или продлить → buy:n]"},
		{"notify.bought_queued", map[string]string{"days": "30", "from": "31.01.2026"}, "[(primary) Моя подписка → sub:n]"},
		{"notify.plan_started", map[string]string{"tariff": "Год", "until": "31.01.2027"}, "[(primary) Моя подписка → sub:n]"},
		{"notify.recurring_not_saved", nil, "[(success) Пополнить → tp]"},
		{"notify.recurring_off_admin", nil, "[(primary) Моя подписка → sub:n]"},
	} {
		if err := e.b.User(context.Background(), core.NotifyTask{UserID: u.ID, Key: c.key, Vars: c.vars}); err != nil {
			t.Fatal(err)
		}
		if got := render(e.api.take()); !strings.Contains(got, c.want) {
			t.Errorf("%s: нет кнопки %s:\n%s", c.key, c.want, got)
		}
	}
}
