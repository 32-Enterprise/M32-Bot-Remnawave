package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Работает только выбранный режим бонуса за друга (ref.reward). В режиме денег (умолчание, как раньше) пригласивший
// получает проценты и фиксированную сумму, приглашённый бонус за оплату, дней нет даже при заданном ref.days.
// В режиме дней пригласивший получает только дни: денежные ключи не начисляются, даже если заданы, а порог
// ref.min_paid не держит дни (хватает настоящей оплаты).
func TestReferralRewardModes(t *testing.T) {
	cases := []struct {
		name    string
		mode    string // ref.reward, пусто: умолчание
		minPaid string // ref.min_paid
		bonus   int64  // деньги пригласившему
		welcome int64  // деньги приглашённому
		days    int    // дни пригласившему
	}{
		{name: "умолчание деньги", minPaid: "0", bonus: 1000 + 1500, welcome: 500},
		{name: "деньги", mode: "money", minPaid: "0", bonus: 1000 + 1500, welcome: 500},
		{name: "деньги ниже порога", mode: "money", minPaid: "100000"},
		{name: "дни", mode: "days", minPaid: "0", days: 7},
		{name: "дни без порога денег", mode: "days", minPaid: "100000", days: 7},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			set := map[string]string{"ref.days": "7", "ref.first_percent": "10", "ref.first_fixed": "1000",
				"ref.welcome_bonus": "500", "ref.min_paid": c.minPaid}
			if c.mode != "" {
				set["ref.reward"] = c.mode
			}
			for k, v := range set {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			before := e.bought(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
			bal := balance(t, e.st, e.user.ID)
			friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
			e.pay(t, friend.ID, 15000)
			if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if got := balance(t, e.st, e.user.ID) - bal; got != c.bonus {
				t.Errorf("пригласившему %d, ждали %d", got, c.bonus)
			}
			if got := balance(t, e.st, friend.ID); got != c.welcome {
				t.Errorf("приглашённому %d, ждали %d", got, c.welcome)
			}
			sub, err := e.c.Sub(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if want := before.ExpiresAt.Add(time.Duration(c.days) * 24 * time.Hour); !sub.ExpiresAt.Equal(want) {
				t.Errorf("подписка пригласившего до %v, ждали %v", sub.ExpiresAt, want)
			}
		})
	}
}
