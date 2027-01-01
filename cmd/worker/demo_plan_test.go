//go:build demo

package main

import (
	"context"
	"image/color"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

// demoPerson это абонент витрины и его история. kind: paid (купил и продлевает), trialpaid (пробный, потом покупка),
// trial (на пробном сейчас), trialold (пробный кончился), expired (подписка кончилась), balance (только пополнил),
// banned (купил и заблокирован), none (ничего не делал). Первый абонент это Mini App «с подпиской»,
// последний «без подписки».
type demoPerson struct {
	tg          int64
	name, first string
	lang        string
	reg         float64 // дней назад
	kind        string
	tariff      int
	days        int
	gw          string
	camp        string // код кампании, по которой пришёл
}

var demoPeople = []demoPerson{
	{2001, "ivan", "Иван", "ru", 38, "paid", 1, 30, "yookassa", ""},
	{2002, "maria_k", "Мария", "ru", 36, "paid", 0, 30, "cryptomus", ""},
	{2003, "alex_dev", "Alex", "en", 27, "paid", 2, 30, "stars", ""},
	{2004, "olga.s", "Ольга", "ru", 26, "paid", 0, 90, "yookassa", ""},
	{2005, "dmitry88", "Дмитрий", "ru", 24, "paid", 1, 90, "manual", ""},
	{2006, "nastya", "Настя", "ru", 23, "trialpaid", 0, 30, "yookassa", ""},
	{2007, "sergey_p", "Сергей", "ru", 21, "paid", 0, 30, "yoomoney", ""},
	{2008, "katya_m", "Катя", "ru", 44, "expired", 0, 30, "yookassa", ""},
	{2009, "pavel", "Павел", "ru", 42, "expired", 1, 30, "cryptomus", ""},
	{2010, "anna_v", "Анна", "ru", 20, "trialold", 0, 0, "", ""},
	{2011, "nikita", "Никита", "ru", 19, "paid", 0, 30, "stars", ""},
	{2012, "julia_r", "Юлия", "ru", 18, "balance", 0, 0, "yookassa", ""},
	{2013, "roman_t", "Роман", "ru", 16, "trialpaid", 1, 90, "cryptomus", ""},
	{2014, "elena", "Елена", "ru", 14, "paid", 2, 30, "platega", ""},
	{2015, "maxim_z", "Максим", "ru", 12, "banned", 0, 30, "yookassa", ""},
	{2016, "vika", "Вика", "ru", 10, "trialold", 0, 0, "", "blogger"},
	{2017, "artem", "Артём", "ru", 8, "paid", 0, 30, "manual", "blogger"},
	{2018, "polina_l", "Полина", "ru", 7, "trialpaid", 0, 30, "yookassa", "tgads"},
	{2019, "denis", "Денис", "ru", 2, "trial", 0, 0, "", "tgads"},
	{2020, "sveta_k", "Света", "ru", 0.4, "trial", 0, 0, "", "tgads"},
	{2021, "kirill", "Кирилл", "en", 1, "trial", 0, 0, "", "tgads"},
	{2022, "darya", "Дарья", "ru", 0.6, "none", 0, 0, "", "tgads"},
	{2023, "egor_b", "Егор", "ru", 3, "balance", 0, 0, "stars", ""},
	{2024, "alina", "Алина", "ru", 5, "paid", 1, 30, "yookassa", ""},
	{2026, "lena_w", "Лена", "ru", 1.5, "paid", 0, 30, "yookassa", ""},
	{2025, "timur", "Тимур", "ru", 0.3, "none", 0, 0, "", ""},
}

// demoFriendOf это кто кого пригласил личной ссылкой: друг и пригласивший по Telegram ID. У Ивана (Mini App
// «с подпиской») бонусы за друзей старше удержания, которые можно вывести, и свежий, который станет доступен позже.
// Лена купила, пока за друзей давали дни: у Ивана есть и дни за друга.
var demoFriendOf = map[int64]int64{2003: 2002, 2004: 2001, 2005: 2001, 2011: 2001, 2024: 2001, 2026: 2001}

// plan раскладывает историю витрины по времени.
func (sd *seeder) plan() {
	sd.at(demoCrowdDays+2, "тарифы", sd.makeTariffs)
	sd.at(demoCrowdDays+2, "кампании", func() error {
		for _, c := range []core.Campaign{{Code: "tgads", Name: "Реклама в Telegram-каналах", PartnerPercent: 0, Active: true},
			{Code: "blogger", Name: "Обзор у блогера", PartnerPercent: 20, Active: true}} {
			if _, err := sd.c.SaveCampaign(sd.ctx, sd.owner, c); err != nil {
				return err
			}
		}
		return nil
	})
	sd.at(demoCrowdDays+2, "приглашения, пробный и поддержка", func() error {
		for _, kv := range [][2]string{{"ref.first_percent", "20"}, {"ref.withdraw", "true"}, {"ref.withdraw_min", "10000"},
			{"trial.squads", sqEU}, {"support.contact", "@example_demo_support"}} {
			if err := sd.setting(kv[0], kv[1]); err != nil {
				return err
			}
		}
		return nil
	})
	sd.at(30, "промокоды", sd.makePromos)
	sd.at(1.6, "приглашения днями", func() error { return sd.setting("ref.reward", "days") })
	sd.at(1.3, "приглашения деньгами", func() error { return sd.setting("ref.reward", "money") })
	sd.at(20, "помощники", func() error {
		if err := sd.confirm(sd.c.RequestAddHelper(sd.ctx, sd.owner, 3001, []core.Perm{core.PermUsers, core.PermStats, core.PermSupport}, "helper password one")); err != nil {
			return err
		}
		return sd.confirm(sd.c.RequestAddHelper(sd.ctx, sd.owner, 3002, []core.Perm{core.PermBroadcast, core.PermPromo}, "helper password two"))
	})
	for _, p := range sd.people {
		sd.person(p)
	}
	sd.crowd()
	sd.extraPayments()
	sd.withdrawals()
	sd.at(9, "рассылка", func() error {
		b, err := sd.c.CreateBroadcast(sd.ctx, sd.owner, core.Broadcast{Segment: core.SegAll,
			Text: "<b>Новые серверы в Нидерландах</b>\nСкорость выше, пинг ниже. Обновите подписку в приложении.", ButtonText: "Открыть кабинет",
			ButtonURL: "https://t.me/" + demoBotName})
		if err != nil {
			return err
		}
		return sd.confirm(sd.c.StartBroadcast(sd.ctx, sd.owner, b.ID))
	})
	sd.at(0.2, "черновик рассылки", func() error {
		_, err := sd.c.CreateBroadcast(sd.ctx, sd.owner, core.Broadcast{Segment: core.SegTrial,
			Text: "<b>Пробный период скоро кончится</b>\nПродлите со скидкой 20% по промокоду WINTER до конца недели."})
		return err
	})
}

// Сквады витрины: фейковая панель заводит их, как настоящая, тарифы на них ссылаются.
const sqEU, sqAsia, sqReserve = "9b1f0c2e-0000-4000-8000-000000000001", "9b1f0c2e-0000-4000-8000-000000000002", "9b1f0c2e-0000-4000-8000-000000000003"

// addDemoSquads заводит сквады витрины в фейковой панели: их видит выбор сквадов в тарифе.
func addDemoSquads(pn *paneltest.Panel) {
	pn.AddSquad(sqEU, "Европа")
	pn.AddSquad(sqAsia, "Азия")
	pn.AddSquad(sqReserve, "Резерв")
}

func (sd *seeder) makeTariffs() error {
	gb := int64(1) << 30
	for _, t := range []core.Tariff{
		{Name: "Базовый", Devices: 2, Squads: []string{sqEU}, Active: true, Sort: 1, Periods: []core.Period{{Days: 30, Price: 19900}, {Days: 90, Price: 54900}, {Days: 180, Price: 99900}}},
		{Name: "Семейный", Devices: 5, Squads: []string{sqEU, sqAsia}, Active: true, Sort: 2, Periods: []core.Period{{Days: 30, Price: 34900}, {Days: 90, Price: 94900}, {Days: 365, Price: 329000}}},
		{Name: "Про", Devices: 10, TrafficBytes: 500 * gb, Reset: "MONTH", Squads: []string{sqEU, sqAsia, sqReserve}, Active: true, Sort: 3, Periods: []core.Period{{Days: 30, Price: 59000}, {Days: 365, Price: 549000}}},
	} {
		saved, err := sd.c.SaveTariff(sd.ctx, sd.owner, t)
		if err != nil {
			return err
		}
		sd.tariffs = append(sd.tariffs, saved)
	}
	return nil
}

func (sd *seeder) makePromos() error {
	for _, p := range []core.Promo{
		{Code: "WELCOME100", Kind: core.PromoMoney, Value: 10000, MaxUses: 100, Active: true},
		{Code: "WINTER", Kind: core.PromoDays, Value: 7, TariffID: sd.tariffs[0].ID, MaxUses: 50, Active: true, ExpiresAt: sd.now.AddDate(0, 0, 20)},
		{Code: "FRIEND50", Kind: core.PromoMoney, Value: 5000, MaxUses: 200, NewOnly: true, Active: false},
	} {
		if _, err := sd.c.SavePromo(sd.ctx, sd.owner, p); err != nil {
			return err
		}
	}
	return nil
}

// person раскладывает историю одного абонента.
func (sd *seeder) person(p demoPerson) {
	name := "абонент " + p.name
	sd.at(p.reg, name+": регистрация", func() error {
		var u core.User
		var err error
		switch {
		case p.camp != "":
			u, err = sd.c.RegisterCampaign(sd.ctx, p.tg, p.name, p.lang, p.camp)
		case demoFriendOf[p.tg] != 0:
			u, err = sd.c.RegisterRef(sd.ctx, p.tg, p.name, p.lang, sd.users[demoFriendOf[p.tg]].RefCode)
		default:
			u, err = sd.c.Register(sd.ctx, p.tg, p.name, p.lang)
		}
		sd.users[p.tg] = u
		return err
	})
	after := func(days float64, what string, do func() error) { sd.at(p.reg-days, name+": "+what, do) }
	buy := func() error { return sd.buy(p.tg, p.gw, p.tariff, p.days) }
	trial := func() error { _, err := sd.c.Trial(sd.ctx, sd.user(p.tg)); return err }
	switch p.kind {
	case "paid", "banned":
		after(0.05, "покупка", buy)
		if p.days == 30 && p.reg > 30 {
			after(29.9, "продление", buy)
		}
	case "expired":
		after(0.1, "покупка", buy)
	case "trialpaid":
		after(0.02, "пробный", trial)
		after(3.2, "покупка", buy)
	case "trial", "trialold":
		after(0.02, "пробный", trial)
	case "balance":
		after(0.3, "пополнение", func() error { return sd.pay(p.tg, p.gw, 50000, core.PayPaid) })
	}
	if p.kind == "banned" {
		after(4, "бан", func() error {
			return sd.c.Ban(sd.ctx, sd.owner, sd.user(p.tg), "Перепродажа доступа")
		})
	}
}

// extraPayments это платежи сверх покупок: пополнения, сбои, ожидающие, истёкшие, возврат, промокоды и правки админа.
func (sd *seeder) extraPayments() {
	type extra struct {
		ago    float64
		tg     int64
		gw     string
		amount int64
		status core.PayStatus
	}
	for _, e := range []extra{
		{25.5, 2004, "yookassa", 30000, core.PayPaid}, {22, 2002, "cryptomus", 10000, core.PayPaid},
		{18.5, 2005, "manual", 100000, core.PayPaid}, {15, 2007, "yoomoney", 20000, core.PayPaid},
		{12.3, 2003, "stars", 25000, core.PayPaid}, {9.1, 2011, "stars", 15000, core.PayPaid},
		{6.4, 2014, "platega", 60000, core.PayPaid}, {5, 2002, "cryptomus", 15000, core.PayPaid}, {4.2, 2001, "yookassa", 50000, core.PayPaid},
		{2.5, 2006, "yookassa", 20000, core.PayPaid}, {1.2, 2013, "cryptomus", 35000, core.PayPaid},
		{0.7, 2018, "yookassa", 19900, core.PayPaid}, {0.45, 2001, "yookassa", 50000, core.PayPaid},
		{0.3, 2007, "stars", 19900, core.PayPaid}, {0.15, 2003, "cryptomus", 34900, core.PayPaid}, {0.1, 2014, "platega", 59000, core.PayPaid},
		{11.8, 2012, "yookassa", 20000, core.PayRefunded},
		{17, 2010, "yookassa", 19900, core.PayFailed}, {8, 2016, "cryptomus", 34900, core.PayFailed},
		{0.8, 2021, "platega", 19900, core.PayFailed},
		{14, 2010, "yookassa", 19900, core.PayPending}, {6, 2016, "yoomoney", 19900, core.PayPending},
		{1.5, 2019, "cryptomus", 54900, core.PayPending}, {0.2, 2020, "yookassa", 19900, core.PayPending},
		{0.08, 2022, "yookassa", 19900, core.PayPending}, {0.04, 2019, "stars", 19900, core.PayPending},
	} {
		sd.at(e.ago, "платёж "+string(e.status), func() error { return sd.pay(e.tg, e.gw, e.amount, e.status) })
	}
	for _, x := range []struct {
		ago  float64
		tg   int64
		code string
	}{{9.5, 2010, "WELCOME100"}, {7.5, 2016, "WELCOME100"}, {0.3, 2020, "WELCOME100"}, {0.5, 2022, "WELCOME100"},
		{20, 2002, "WINTER"}, {10, 2011, "WINTER"}} {
		sd.at(x.ago, "промокод "+x.code, func() error { _, err := sd.c.ApplyPromo(sd.ctx, sd.user(x.tg), x.code); return err })
	}
	sd.at(3, "дни от админа", func() error {
		_, _, err := sd.c.GrantDaysOnce(sd.ctx, sd.owner, sd.user(2014), 7, sd.nextKey("days"))
		return err
	})
	sd.at(2, "баланс от админа", func() error {
		_, _, err := sd.c.AdminAdjustOnce(sd.ctx, sd.owner, sd.user(2023), 10000, "Компенсация за простой сервера", sd.nextKey("adjust"))
		return err
	})
}

// withdrawals это заявки на вывод денег за друзей: у Ивана выплаченная и отклонённая, у Марии открытая. Реквизиты
// выдуманные.
func (sd *seeder) withdrawals() {
	var paid, rejected int64
	request := func(tg, amount int64, details string, id *int64) func() error {
		return func() error {
			w, err := sd.c.RequestWithdraw(sd.ctx, sd.user(tg), amount, details, sd.nextKey("withdraw"))
			if id != nil {
				*id = w.ID
			}
			return err
		}
	}
	sd.at(11, "заявка на вывод", request(2001, 10000, "Карта 2200 0000 0000 4417", &paid))
	sd.at(10, "вывод выплачен", func() error { _, err := sd.c.PayWithdraw(sd.ctx, sd.owner, paid); return err })
	sd.at(3, "заявка на вывод", request(2001, 20000, "Карта 2200 0000 0000 9051", &rejected))
	sd.at(2.5, "вывод отклонён", func() error {
		_, err := sd.c.RejectWithdraw(sd.ctx, sd.owner, rejected, "Банк не принимает переводы на эту карту, укажите другую")
		return err
	})
	sd.at(0.5, "заявка на вывод", request(2002, 11000, "Карта 2200 0000 0000 3268", nil))
}

// look задаёт вид: название, палитру, цвета кнопок и фото экрана. Через ядро процесса, сейчас: фото
// загружает бот через фейковый Telegram. Своей иконки у витрины нет: иконка по умолчанию рисуется палитрой
// бренда, и снимки на любой палитре показывают её, а не картинку одного цвета.
func (sd *seeder) look(ctx context.Context, a *app) {
	owner := a.core.ConsoleActor()
	for _, kv := range [][2]string{{"app.name", "Север VPN"}, {"brand.palette", "ocean"},
		{"bot.buttons", `{"btn.buy":{"style":"success"},"btn.sub":{"style":"primary"}}`},
		{"manual.details", "Перевод на карту 2200 0000 0000 0000, в комментарии номер платежа"}, {"manual.enabled", "true"},
		{"stars.enabled", "true"}} {
		res, err := a.core.SetSetting(ctx, owner, kv[0], kv[1])
		if err == nil && res.Pending {
			err = a.core.AnswerConfirm(ctx, res.ConfirmID, demoOwner, true)
		}
		if err != nil {
			sd.skip("настройка " + kv[0] + ": " + err.Error())
		}
	}
	photo := demoBanner(1280, 640, color.RGBA{0x2f, 0x86, 0x6f, 255}, color.RGBA{0x07, 0x33, 0x29, 255})
	for _, screen := range []string{core.ScreenDefault, "menu"} {
		if err := a.core.SetScreenPhoto(ctx, owner, screen, photo); err != nil {
			sd.skip("фото экрана " + screen + ": " + err.Error())
		}
	}
}
