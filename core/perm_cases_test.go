package core_test

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// permCase это функция админа: какие права ей нужны и как её вызвать от имени админа tg.
// perms с core.PermOwner значит «только владелец», пустой perms значит «любой админ».
type permCase struct {
	perms []core.Perm
	// quiet это причина, по которой отказ не пишется в журнал. Пусто: отказ обязан дать запись denied:*.
	quiet string
	call  func(ctx context.Context, f *permFix, tg int64) error
}

var (
	onlyOwner = []core.Perm{core.PermOwner}
	anyAdmin  []core.Perm
)

func need(p ...core.Perm) []core.Perm { return p }

func errOf[T any](_ T, err error) error { return err }

func err2[A, B any](_ A, _ B, err error) error { return err }

// permTable это все функции админа ядра.
var permTable = map[string]permCase{
	// Деньги, дни и действия над абонентом.
	"AdminAdjust": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.AdminAdjust(ctx, tg, f.user.ID, 500, "тест"))
	}},
	"AdminAdjustOnce": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return err2(f.c.AdminAdjustOnce(ctx, tg, f.user.ID, 500, "тест", "0123456789abcdef0123456789abcdef"))
	}},
	"GrantDays": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.GrantDays(ctx, tg, f.user.ID, 5))
	}},
	"GrantDaysOnce": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return err2(f.c.GrantDaysOnce(ctx, tg, f.user.ID, 5, "0123456789abcdef0123456789abcdee"))
	}},
	"ConfirmManual": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.ConfirmManual(ctx, tg, f.payment)
	}},
	"ConfirmPayment": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.ConfirmPayment(ctx, tg, f.payment)
	}},
	"AdminDisableRecurring": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.AdminDisableRecurring(ctx, tg, f.user.ID)
	}},
	"AdminResetDevices": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.AdminResetDevices(ctx, tg, f.user.ID)
	}},
	"AdminRevokeLink": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.AdminRevokeLink(ctx, tg, f.user.ID)
	}},
	"RefundStars": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.RefundStars(ctx, tg, f.payment)
	}},
	"Ban": {need(core.PermBan), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.Ban(ctx, tg, f.user.ID, "тест")
	}},
	"Unban": {need(core.PermBan), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.Unban(ctx, tg, f.user.ID, "тест")
	}},
	"SendToUser": {need(core.PermSupport), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.SendToUser(ctx, tg, f.user.ID, "Здравствуйте")
	}},
	"SupportUser": {need(core.PermSupport), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SupportUser(ctx, tg, supportChat, supportMsg))
	}},
	"FindUsers": {need(core.PermUsers), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.FindUsers(ctx, tg, "ivan", "", 0))
	}},
	"UserCard": {need(core.PermUsers), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.UserCard(ctx, tg, f.user.ID))
	}},

	// Промокоды и кампании.
	"Promos": {need(core.PermPromo), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Promos(ctx, tg, 0))
	}},
	"SavePromo": {need(core.PermPromo, core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SavePromo(ctx, tg, core.Promo{Code: "AUTUMN", Kind: core.PromoDays, Value: 3, MaxUses: 1, Active: true}))
	}},
	"SetPromoActive": {need(core.PermPromo, core.PermGrant), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SetPromoActive(ctx, tg, f.promo, true))
	}},
	"SaveCampaign": {need(core.PermPromo), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SaveCampaign(ctx, tg, core.Campaign{Code: "video", Name: "Видео", Active: true}))
	}},
	"Campaigns": {need(core.PermStats), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Campaigns(ctx, tg))
	}},
	"CampaignReport": {need(core.PermStats), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.CampaignReport(ctx, tg, f.campaign, janDay(1), janDay(2)))
	}},

	// Тарифы.
	"SaveTariff": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, tg int64) error {
		t := f.tariff
		t.Periods = []core.Period{{Days: 30, Price: 200}}
		return errOf(f.c.SaveTariff(ctx, tg, t))
	}},
	"SaveTariffAs": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, tg int64) error {
		t := f.tariff
		t.Periods = []core.Period{{Days: 30, Price: 200}}
		return errOf(f.c.SaveTariffAs(ctx, tg, t))
	}},
	"AllTariffs": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.AllTariffs(ctx, tg))
	}},
	"PanelSquads": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.PanelSquads(ctx, tg))
	}},

	// Рассылки.
	"CreateBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.CreateBroadcast(ctx, tg, core.Broadcast{Segment: core.SegAll, Text: "Новости"}))
	}},
	"BroadcastByID": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.BroadcastByID(ctx, tg, f.bc))
	}},
	"Broadcasts": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Broadcasts(ctx, tg, 0))
	}},
	"CountSegment": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.CountSegment(ctx, tg, core.SegAll))
	}},
	"TestBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.TestBroadcast(ctx, tg, f.bc)
	}},
	"StartBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.StartBroadcast(ctx, tg, f.bc))
	}},
	"CancelBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.CancelBroadcast(ctx, tg, f.bc)
	}},

	// Статистика и журнал.
	"Stats": {need(core.PermStats), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Stats(ctx, tg, janDay(1), janDay(2)))
	}},
	"Payments": {need(core.PermStats), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Payments(ctx, tg, core.PaymentFilter{}, 0))
	}},
	"RequestAction": {need(core.PermStats), "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestAction(ctx, tg, "export", map[string]string{"what": "users"}))
	}},
	"Audit": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Audit(ctx, tg, core.AuditFilter{}, 0))
	}},

	// Сессии админки: свои видит и закрывает любой админ, чужую закрывает только владелец.
	"Sessions": {anyAdmin, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Sessions(ctx, tg))
	}},
	"CloseSession": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.CloseSession(ctx, tg, f.session)
	}},

	// Только владелец: команда, ключи, настройки, тексты, техработы, иконка, импорт, группа.
	"Admins": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Admins(ctx, tg))
	}},
	"Team": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.Team(ctx, tg))
	}},
	"RequestAddHelper": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestAddHelper(ctx, tg, 80, []core.Perm{core.PermStats}, "helper password 1"))
	}},
	"RequestRemoveHelper": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestRemoveHelper(ctx, tg, 60))
	}},
	"RequestSecret": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestSecret(ctx, tg, "yookassa.secret_key", "live_0123456789abcdef"))
	}},
	"RequestBotToken": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestBotToken(ctx, tg, "123:good"))
	}},
	"GatewayStates": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.GatewayStates(ctx, tg))
	}},
	"SettingList": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SettingList(ctx, tg))
	}},
	"SetSetting": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SetSetting(ctx, tg, "support.contact", "@help"))
	}},
	"ResetSetting": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.ResetSetting(ctx, tg, "manual.details"))
	}},
	"TextList": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.TextList(ctx, tg))
	}},
	"ChangeText": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.ChangeText(ctx, tg, "trial.done", "ru", "Готово, ещё {days} дн."))
	}},
	"SetText": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.SetText(ctx, tg, "trial.done", "ru", "Готово, ещё {days} дн.")
	}},
	"ResetText": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.ResetText(ctx, tg, "trial.done", "ru")
	}},
	"MaintenanceState": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.MaintenanceState(ctx, tg))
	}},
	"SetMaintenance": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.SetMaintenance(ctx, tg, true, "Обновляем серверы"))
	}},
	"SetAppIcon": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.SetAppIcon(ctx, tg, f.icon)
	}},
	"ResetAppIcon": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return f.c.ResetAppIcon(ctx, tg)
	}},
	"PreviewImport": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.PreviewImport(ctx, tg))
	}},
	"RequestImport": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.RequestImport(ctx, tg))
	}},
	"ImportPanel": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.ImportPanel(ctx, tg, false))
	}},
	"NewChatCode": {onlyOwner, "", func(ctx context.Context, f *permFix, tg int64) error {
		return errOf(f.c.NewChatCode(ctx, tg))
	}},
	"BindChat": {onlyOwner, "код привязки пишут в группе, куда может зайти кто угодно: чужие попытки не засоряют журнал и не будят владельца тревогой",
		func(ctx context.Context, f *permFix, tg int64) error {
			return f.c.BindChat(ctx, -100500, tg, f.chatCode)
		}},
}
