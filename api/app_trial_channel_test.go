package api

import "testing"

// channelRefusal это отказ «подпишитесь на канал» со ссылкой на канал.
type channelRefusal struct {
	Code    string `json:"code"`
	Channel *struct {
		URL string `json:"url"`
	} `json:"channel"`
}

// Отказ «подпишитесь на канал» несёт ссылку на канал: Mini App и кабинет показывают её рядом с отказом, как бот.
func TestTrialChannelRefusalHasLink(t *testing.T) {
	e := newAppEnv(t)
	e.setCfg(map[string]string{"trial.enabled": "true", "trial.channel": "@news"})
	e.channels.member = false
	tok := e.login(21)

	rec := e.as(tok, "POST", "/api/app/trial", "{}")
	var bad channelRefusal
	decode(t, rec, &bad)
	if rec.Code != 409 || bad.Code != "E3011" || bad.Channel == nil || bad.Channel.URL != "https://t.me/news" {
		t.Fatalf("не подписан: %d %s", rec.Code, rec.Body)
	}
	golden(t, "trial_channel", rec.Body.Bytes())

	e.setCfg(map[string]string{"trial.channel_url": "https://t.me/+invite"})
	bad = channelRefusal{}
	decode(t, e.as(tok, "POST", "/api/app/trial", "{}"), &bad)
	if bad.Channel == nil || bad.Channel.URL != "https://t.me/+invite" {
		t.Fatalf("ссылка из trial.channel_url не дошла: %+v", bad.Channel)
	}

	e.channels.member = true
	if rec := e.as(tok, "POST", "/api/app/trial", "{}"); rec.Code != 200 {
		t.Fatalf("подписан: %d %s", rec.Code, rec.Body)
	}
}

// Абонент без Telegram при заданном trial.channel кнопки пробного не видит: подписку на канал проверяют по Telegram.
func TestEmailUserTrialClosedByChannel(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	e.setCfg(map[string]string{"trial.enabled": "true", "trial.email": "true", "trial.channel": "@news"})
	cookie := emailSession(t, e, "mail@example.com")
	me := func() MeResponse {
		t.Helper()
		var out MeResponse
		decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &out)
		return out
	}
	if me().TrialAvailable {
		t.Fatal("канал задан, а абоненту без Telegram пробный предложен")
	}
	var bad channelRefusal
	decode(t, e.req("POST", "/api/app/trial", "{}", "Cookie", cookie, "X-Worker", "1"), &bad)
	if bad.Code != "E3004" {
		t.Fatalf("пробный абоненту без Telegram при канале: ждали E3004, получили %+v", bad)
	}

	// Режим both: платный пробный остаётся, пробного без оплаты в предложении нет.
	e.setCfg(map[string]string{"trial.mode": "both", "trial.price": "1000", "trial.paid_days": "3"})
	if m := me(); !m.TrialAvailable || m.PaidTrial == nil || m.PaidTrial.FreeToo {
		t.Fatalf("режим both без Telegram: пробный %v, платный %+v", m.TrialAvailable, m.PaidTrial)
	}

	e.setCfg(map[string]string{"trial.channel": ""})
	if m := me(); !m.TrialAvailable || !m.PaidTrial.FreeToo {
		t.Fatalf("канала нет: пробный %v, платный %+v", m.TrialAvailable, m.PaidTrial)
	}
}
