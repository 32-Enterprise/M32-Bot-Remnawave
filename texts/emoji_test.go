package texts

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// emojiWord это одна строка словаря: эмодзи, его единственный смысл и ключи, где он стоит.
// Ключ в списке это точное имя или образец с * (path.Match).
type emojiWord struct {
	meaning string
	keys    []string
}

// emojiDict это словарь эмодзи для текстов абонента (раздел 2 отчёта, правило 7): один смысл, один эмодзи,
// и один эмодзи не стоит в двух смыслах. Новый эмодзи в тексте сначала попадает сюда.
var emojiDict = map[string]emojiWord{
	"✅": {"готово или согласие", []string{"status.active", "status.value.active", "btn.gift_pay", "buy.done", "buy.queued", "pay.status.paid", "notify.bought*", "notify.plan_started", "notify.recurring_on", "notify.recurring_ok", "notify.after_trial", "trial.paid_done", "bot.web_login_ok", "bot.link_ok", "btn.pay_balance", "btn.legal_accept", "btn.agree_pay", "btn.autopay_confirm"}},
	"⚠": {"проблема с деньгами или продлением", []string{"notify.autorenew_fail", "notify.recurring_*", "notify.gift_closed", "notify.after_trial_unavailable"}},
	"⛔": {"подписка закончилась", []string{"status.expired", "status.value.expired", "notify.expired", "notify.expired_grace"}},
	"⏳": {"ждём: оплату, оформление или продление после окончания", []string{"pay.status.pending", "sub.pending", "notify.grace_started", "status.grace", "status.value.grace"}},
	"⌛": {"счёт истёк", []string{"pay.status.expired", "notify.pay_expired"}},
	"⏰": {"напоминание о сроке", []string{"notify.remind", "notify.grace_remind"}},
	"🎁": {"подарок", []string{"gift.*", "btn.gift", "btn.gift_mine", "notify.gift_claimed", "sub.next_gift"}},
	"🆓": {"пробный период", []string{"status.trial", "status.value.trial", "btn.trial", "btn.trial_free", "trial.done", "trial.choose", "trial.paid_confirm", "trial.paid_need"}},
	"💰": {"баланс", []string{"btn.balance", "balance.show", "notify.topup"}},
	"💳": {"пополнить или оплатить", []string{"btn.topup", "btn.topup_missing", "btn.pay", "btn.device_buy", "btn.trial_pay", "btn.trial_paid"}},
	"📱": {"моя подписка", []string{"btn.sub"}},
	"💻": {"устройства", []string{"btn.devices"}},
	"🚀": {"подключить", []string{"btn.connect"}},
	"🔄": {"продлить", []string{"btn.extend"}},
	"🔃": {"проверить или обновить", []string{"btn.check", "btn.check_pay", "btn.retry", "btn.refresh"}},
	"📋": {"скопировать", []string{"btn.copy", "btn.copy_ref"}},
	"🔁": {"автопродление и автоплатёж", []string{"btn.autorenew", "auto.screen*", "notify.autorenew_ok", "notify.recurring_off_admin", "btn.gw_autopay", "btn.autopay", "recurring.*"}},
	"⭐": {"звёзды Telegram", []string{"btn.stars_sub", "btn.subscribe", "stars.sub_ready", "recurring.screen_stars"}},
	"👥": {"друзья и бонус за друга", []string{"btn.ref", "notify.ref_bonus"}},
	"💬": {"поддержка", []string{"btn.support", "support.sent", "help.text", "support.screen_*"}},
	"🛠": {"техработы", []string{"bot.maintenance"}},
	"🔐": {"вход", []string{"bot.web_login"}},
	"🔒": {"политика конфиденциальности", []string{"btn.legal_privacy"}},
	"📄": {"оферта", []string{"btn.legal_offer"}},
	"🔗": {"ссылка или привязка", []string{"bot.link", "btn.gift_show", "notify.unlink_tg", "notify.link_email", "notify.link_tg"}},
	"🚫": {"отклонено", []string{"bot.web_login_locked", "bot.web_login_no", "bot.link_no"}},
	"❌": {"не получилось", []string{"pay.status.failed"}},
	"🗑": {"удалить", []string{"btn.dev_del"}},
	"✖": {"отменить", []string{"btn.cancel_plan", "btn.cancel_plan_ok", "btn.autopay_off"}},
	"↩": {"деньги вернулись", []string{"pay.status.refunded", "notify.refunded", "notify.gift_refunded", "btn.gift_back", "gift.returned"}},
	"♻": {"перевыпустить ссылку", []string{"btn.revoke", "revoke.done"}},
	"✏": {"ввести своё", []string{"btn.own_amount", "devices.rename_ask", "btn.dev_rename"}},
	"➕": {"добавить", []string{"btn.add", "connect.title", "btn.buy_traffic", "btn.buy_device"}},
	"⬅": {"листать назад", []string{"btn.dev_prev"}},
	"➡": {"листать дальше", []string{"btn.dev_next"}},
	"⬇": {"скачать", []string{"btn.store"}},
	"📲": {"открыть кабинет", []string{"btn.app", "btn.open_app"}},
	"🌐": {"язык", []string{"btn.lang"}},
	"🎟": {"промокод", []string{"btn.promo"}},
	"🎉": {"бонус начислен", []string{"promo.money", "promo.days"}},
	"🛒": {"купить", []string{"btn.buy", "btn.choose_tariff"}},
	"📢": {"канал", []string{"btn.channel"}},
	"⏭": {"следующий тариф", []string{"sub.next"}},
	"📉": {"трафик закончился", []string{"notify.traffic_limited"}},
	"🔎": {"платёж на проверке", []string{"notify.pay_review"}},
}

// emojis отдаёт эмодзи текста по порядку, без вариационного селектора U+FE0F.
func emojis(s string) []string {
	rs := []rune(s)
	var out []string
	for i, r := range rs {
		if r == 0xFE0F || r == 0x200D {
			continue
		}
		next := i+1 < len(rs) && rs[i+1] == 0xFE0F
		if r >= 0x1F000 && r <= 0x1FAFF || r >= 0x2600 && r <= 0x27BF || r >= 0x2300 && r <= 0x23FF ||
			r >= 0x2B00 && r <= 0x2BFF || next {
			out = append(out, string(r))
		}
	}
	return out
}

func TestEmojiDictionary(t *testing.T) {
	meanings := map[string]string{}
	for e, w := range emojiDict {
		if prev, ok := meanings[w.meaning]; ok {
			t.Errorf("смысл «%s» у двух эмодзи: %s и %s", w.meaning, prev, e)
		}
		meanings[w.meaning] = e
	}
	for _, d := range defs {
		if !forSubscriber(d.Key) {
			continue
		}
		ru, en := emojis(d.Default), emojis(d.En)
		if !slices.Equal(ru, en) {
			t.Errorf("%s: эмодзи Ru %v и En %v различаются", d.Key, ru, en)
		}
		for _, e := range ru {
			w, ok := emojiDict[e]
			if !ok {
				t.Errorf("%s: эмодзи %s нет в словаре", d.Key, e)
				continue
			}
			if !matchKey(w.keys, d.Key) {
				t.Errorf("%s: эмодзи %s значит «%s», у этого ключа его быть не должно", d.Key, e, w.meaning)
			}
		}
	}
}

func matchKey(patterns []string, key string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, key); ok || p == key {
			return true
		}
	}
	return false
}

// Словарь не держит ключей, которых нет: иначе он молча разойдётся с текстами.
func TestEmojiDictionaryKeysExist(t *testing.T) {
	for e, w := range emojiDict {
		for _, p := range w.keys {
			found := false
			for _, d := range defs {
				found = found || matchKey([]string{p}, d.Key) && strings.Contains(d.Default, e)
			}
			if !found {
				t.Errorf("%s: в словаре %s, но ни один такой текст его не носит", e, p)
			}
		}
	}
}
