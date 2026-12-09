package main

import (
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/settings"
)

// Какие настройки требуют «Да» владельца: всё, что касса настраивает сама, кроме названия и порядка,
// и денежные настройки бота. Проверка идёт по всем кассам, которые подключены к процессу.
func TestMoneySettingsNeedYes(t *testing.T) {
	reg := settings.Registry()
	gateways := map[string]bool{}
	for _, d := range reg {
		if name, ok := strings.CutSuffix(d.Key, ".enabled"); ok && d.Group == "pay."+name {
			gateways[name] = true
		}
	}
	if len(gateways) < 20 {
		t.Fatalf("касс в реестре %d: пакеты касс не подключены к тесту", len(gateways))
	}
	for _, d := range reg {
		name, _, _ := strings.Cut(d.Key, ".")
		if !gateways[name] {
			continue
		}
		want := !strings.HasSuffix(d.Key, ".title") && !strings.HasSuffix(d.Key, ".sort")
		if d.Secret {
			want = true
		}
		if got := settings.NeedsConfirm(d.Key); got != want {
			t.Errorf("%s: «Да» требуется %v, ждали %v", d.Key, got, want)
		}
	}
	for _, key := range []string{"manual.details", "stars.rate", "ref.first_percent", "ref.first_fixed", "ref.each_percent",
		"ref.welcome_bonus", "ref.min_paid", "ref.days", "ref.reward", "addons.traffic", "addons.device_month", "yookassa.return_url", "wata.return_url",
		"platega.return_url", "yoomoney.return_url", "yookassa.secret_key", "panel.webhook_secret", "admin.allow_ips"} {
		if !settings.NeedsConfirm(key) {
			t.Errorf("%s меняется без «Да»", key)
		}
	}
	for _, key := range []string{"trial.days", "maintenance.on", "connect.apps", "manual.title", "stars.sort", "summary.hour", "notify.payments"} {
		if settings.NeedsConfirm(key) {
			t.Errorf("%s требует «Да» без нужды", key)
		}
	}
}

// Настройки почты: адрес сервера, порт, защита, логин, отправитель и пароль меняются только через «Да»,
// включение, имя отправителя и пределы безобидны. Проверки значений подключены вместе с пакетом mail.
func TestMailSettings(t *testing.T) {
	for _, key := range []string{"mail.host", "mail.port", "mail.security", "mail.user", "mail.from", "mail.password", "mail.per_minute", "mail.fail_per_hour", "mail.block_disposable", "mail.block_domains"} {
		if !settings.NeedsConfirm(key) {
			t.Errorf("%s меняется без «Да»", key)
		}
	}
	for _, key := range []string{"mail.enabled", "mail.from_name", "trial.email"} {
		if settings.NeedsConfirm(key) {
			t.Errorf("%s требует «Да» без нужды", key)
		}
	}
	cfg := coretest.NewConfig(t)
	bad := map[string][]string{
		"mail.host":      {"smtp.example.com:587", "https://smtp.example.com", "smtp example.com"},
		"mail.port":      {"0", "70000", "почта", "587.5"},
		"mail.security":  {"ssl", "", "STARTTLS "},
		"mail.from":      {"no-reply", "a@b", "x y@example.com", "Имя <a@example.com>"},
		"mail.from_name": {"имя\r\nBcc: x@y.cc", "<b>"},
	}
	for key, vals := range bad {
		for _, v := range vals {
			if err := cfg.Set(key, v); err == nil {
				t.Errorf("%s=%q принято", key, v)
			}
		}
	}
	good := map[string]string{"mail.host": "smtp.example.com", "mail.port": "465", "mail.security": "tls", "mail.from": "no-reply@example.com", "mail.from_name": "Мой VPN"}
	for key, v := range good {
		if err := cfg.Set(key, v); err != nil {
			t.Errorf("%s=%q отклонено: %v", key, v, err)
		}
	}
}
