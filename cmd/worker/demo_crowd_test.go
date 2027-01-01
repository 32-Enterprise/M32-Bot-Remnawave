//go:build demo

package main

import (
	"math"
	"math/rand"
	"strconv"
	"time"
)

// Толпа витрины: пара сотен абонентов с покупками и продлениями за два с половиной месяца, чтобы графики, списки и
// доли касс выглядели как у живого магазина. Числа случайные, но от одного зерна: у каждого запуска одни и те же.

const (
	demoCrowd     = 230
	demoCrowdDays = 75
	demoCrowdFrom = 5000 // первый Telegram ID толпы
)

var (
	crowdNames = []string{"andrey", "anya", "boris", "vlad", "galina", "gleb", "dasha", "egor", "zhenya", "zoya", "igor", "inna", "kostya", "ksusha",
		"lev", "lida", "mark", "misha", "nadya", "oleg", "petr", "rita", "ruslan", "sasha", "slava", "sonya", "stas", "tanya", "ulyana", "yura"}
	crowdTails = []string{"", "_v", "_n", "88", "_msk", "01", "_pro", "77", "_art", "2k"}
	// Доля касс, тарифов и часов дня: повтор строки это её вес.
	crowdGateways = []string{"yookassa", "yookassa", "yookassa", "yookassa", "platega", "platega", "stars", "stars", "cryptomus", "yoomoney"}
	crowdTariffs  = []struct{ tariff, days int }{{0, 30}, {0, 30}, {0, 30}, {0, 30}, {0, 30}, {1, 30}, {1, 30}, {0, 90}, {1, 90}, {2, 30}}
	crowdHours    = []int{8, 9, 10, 11, 12, 12, 13, 14, 15, 16, 17, 18, 18, 19, 19, 20, 20, 21, 21, 22, 22, 23, 0}
)

// crowd раскладывает историю толпы: приходят всё чаще, половина начинает с пробного, большинство купивших продлевает.
func (sd *seeder) crowd() {
	rnd := rand.New(rand.NewSource(32))
	for i := range demoCrowd {
		tg := int64(demoCrowdFrom + i)
		// Корень сдвигает приход к сегодняшнему дню: магазин растёт.
		reg := sd.crowdTime(rnd, demoCrowdDays*(1-math.Sqrt(rnd.Float64())))
		name := crowdNames[i%len(crowdNames)] + crowdTails[(i/len(crowdNames)+i)%len(crowdTails)]
		if i >= len(crowdNames)*len(crowdTails)/2 {
			name += strconv.Itoa(i % 10)
		}
		plan := crowdTariffs[rnd.Intn(len(crowdTariffs))]
		gw := crowdGateways[rnd.Intn(len(crowdGateways))]
		sd.when(reg, "толпа: регистрация", func() error {
			u, err := sd.c.Register(sd.ctx, tg, name, "ru")
			sd.users[tg] = u
			return err
		})
		first := reg.Add(time.Duration(5+rnd.Intn(50)) * time.Minute)
		if rnd.Float64() < 0.5 {
			sd.when(reg.Add(2*time.Minute), "толпа: пробный", func() error { _, err := sd.c.Trial(sd.ctx, sd.user(tg)); return err })
			if rnd.Float64() > 0.45 {
				continue
			}
			first = reg.Add(time.Duration(50+rnd.Intn(30)) * time.Hour)
		} else if rnd.Float64() > 0.7 {
			continue
		}
		for at := first; at.Before(sd.now); at = at.Add(time.Duration(plan.days*24-rnd.Intn(20)) * time.Hour) {
			sd.when(at, "толпа: покупка", func() error { return sd.buy(tg, gw, plan.tariff, plan.days) })
			if rnd.Float64() > 0.8 {
				break
			}
		}
	}
}

// crowdTime это момент daysAgo дней назад в живой час дня, но не позже сейчас.
func (sd *seeder) crowdTime(rnd *rand.Rand, daysAgo float64) time.Time {
	d := sd.now.AddDate(0, 0, -int(daysAgo))
	at := time.Date(d.Year(), d.Month(), d.Day(), crowdHours[rnd.Intn(len(crowdHours))], rnd.Intn(60), 0, 0, d.Location())
	if at.After(sd.now) {
		at = at.AddDate(0, 0, -1)
	}
	return at
}

func (sd *seeder) when(at time.Time, what string, do func() error) {
	sd.steps = append(sd.steps, demoStep{at: at, what: what, do: do})
}
