package core_test

import (
	"context"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// permCase это функция админа: какие права ей нужны и как её вызвать от имени админа a.
// perms с core.PermOwner значит «только владелец», пустой perms значит «любой админ».
type permCase struct {
	perms []core.Perm
	// quiet это причина, по которой отказ не пишется в журнал. Пусто: отказ обязан дать запись denied:*.
	quiet string
	call  func(ctx context.Context, f *permFix, a core.Actor) error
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
	"AdminAdjustOnce": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return err2(f.c.AdminAdjustOnce(ctx, a, f.user.ID, 500, "тест", "0123456789abcdef0123456789abcdef"))
	}},
	"GrantDaysOnce": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return err2(f.c.GrantDaysOnce(ctx, a, f.user.ID, 5, "0123456789abcdef0123456789abcdee"))
	}},
	"ConfirmPayment": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.ConfirmPayment(ctx, a, f.payment)
	}},
	"AdminDisableRecurring": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.AdminDisableRecurring(ctx, a, f.user.ID)
	}},
	"AdminResetDevices": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.AdminResetDevices(ctx, a, f.user.ID)
	}},
	"AdminRevokeLink": {need(core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.AdminRevokeLink(ctx, a, f.user.ID)
	}},
	"RefundStars": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.RefundStars(ctx, a, f.payment)
	}},
	"Ban": {need(core.PermBan), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.Ban(ctx, a, f.user.ID, "тест")
	}},
	"Unban": {need(core.PermBan), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.Unban(ctx, a, f.user.ID, "тест")
	}},
	"SendToUser": {need(core.PermSupport), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SendToUser(ctx, a, f.user.ID, "Здравствуйте")
	}},
	"SupportUser": {need(core.PermSupport), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SupportUser(ctx, a, supportChat, supportMsg))
	}},
	"SupportReplied": {need(core.PermSupport), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SupportReplied(ctx, a, f.user.ID, "Здравствуйте")
	}},
	"AdminSearch": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.AdminSearch(ctx, a, "ivan"))
	}},
	"FindUsers": {need(core.PermUsers), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.FindUsers(ctx, a, "ivan", "", 0))
	}},
	"UserCard": {need(core.PermUsers), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.UserCard(ctx, a, f.user.ID))
	}},

	// Промокоды и кампании.
	"Promos": {need(core.PermPromo), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Promos(ctx, a, 0))
	}},
	"SavePromo": {need(core.PermPromo, core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SavePromo(ctx, a, core.Promo{Code: "AUTUMN", Kind: core.PromoDays, Value: 3, MaxUses: 1, Active: true}))
	}},
	"SetPromoActive": {need(core.PermPromo, core.PermGrant), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SetPromoActive(ctx, a, f.promo, true))
	}},
	"SaveCampaign": {need(core.PermPromo), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SaveCampaign(ctx, a, core.Campaign{Code: "video", Name: "Видео", Active: true}))
	}},
	"Campaigns": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Campaigns(ctx, a))
	}},
	"CampaignReport": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.CampaignReport(ctx, a, f.campaign, janDay(1), janDay(2)))
	}},
	"RefLeaders": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RefLeaders(ctx, a))
	}},

	// Тарифы.
	"SaveTariff": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		t := f.tariff
		t.Periods = []core.Period{{Days: 30, Price: 200}}
		return errOf(f.c.SaveTariff(ctx, a, t))
	}},
	"SaveTariffAs": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		t := f.tariff
		t.Periods = []core.Period{{Days: 30, Price: 200}}
		return errOf(f.c.SaveTariffAs(ctx, a, t))
	}},
	"AllTariffs": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.AllTariffs(ctx, a))
	}},
	"PanelSquads": {need(core.PermTariffs), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.PanelSquads(ctx, a))
	}},

	// Рассылки.
	"CreateBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.CreateBroadcast(ctx, a, core.Broadcast{Segment: core.SegAll, Text: "Новости"}))
	}},
	"BroadcastByID": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.BroadcastByID(ctx, a, f.bc))
	}},
	"Broadcasts": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Broadcasts(ctx, a, 0))
	}},
	"CountSegment": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.CountSegment(ctx, a, core.SegAll))
	}},
	"TestBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.TestBroadcast(ctx, a, f.bc)
	}},
	"StartBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.StartBroadcast(ctx, a, f.bc))
	}},
	"CancelBroadcast": {need(core.PermBroadcast), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.CancelBroadcast(ctx, a, f.bc)
	}},

	// Статистика и журнал.
	"Stats": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Stats(ctx, a, janDay(1), janDay(2)))
	}},
	"Overview": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Overview(ctx, a, core.PeriodMonth))
	}},
	"Payments": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Payments(ctx, a, core.PaymentFilter{}, 0))
	}},
	"RequestAction": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestAction(ctx, a, "export", map[string]string{"what": "users"}))
	}},
	"Audit": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Audit(ctx, a, core.AuditFilter{}, 0))
	}},

	// Сессии админки: свои видит и закрывает любой админ, чужую закрывает только владелец.
	"PendingConfirms": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.PendingConfirms(ctx, a))
	}},
	"MenuState": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.MenuState(ctx, a))
	}},
	"Attention": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Attention(ctx, a))
	}},
	"Sessions": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Sessions(ctx, a))
	}},
	"CloseSession": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.CloseSession(ctx, a, f.session)
	}},

	// Только владелец: команда, ключи, настройки, тексты, техработы, иконка, импорт, группа.
	"Admins": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Admins(ctx, a))
	}},
	"Team": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Team(ctx, a))
	}},
	"RequestAddHelper": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestAddHelper(ctx, a, 80, []core.Perm{core.PermStats}, "helper password 1"))
	}},
	"RequestRemoveHelper": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestRemoveHelper(ctx, a, 60))
	}},
	"RequestReadKey": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return err2(f.c.RequestReadKey(ctx, a, "Юг", "203.0.113.20"))
	}},
	"ReadKeys": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ReadKeys(ctx, a))
	}},
	"DisableReadKey": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.DisableReadKey(ctx, a, f.readKey)
	}},
	"RequestSecret": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestSecret(ctx, a, "yookassa.secret_key", "live_0123456789abcdef"))
	}},
	"RequestBotToken": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestBotToken(ctx, a, "123:good"))
	}},
	"GatewayStates": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.GatewayStates(ctx, a))
	}},
	"SettingList": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SettingList(ctx, a))
	}},
	"SetSetting": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SetSetting(ctx, a, "support.contact", "@help"))
	}},
	"SetSettings": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SetSettings(ctx, a, map[string]string{"support.contact": "@help", "feature.promo": "false"}))
	}},
	"SetAppMode": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SetAppMode(ctx, a, false)
	}},
	"CheckSettings": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.CheckSettings(ctx, a, map[string]string{"bot.menu": `[["sub","buy"]]`}))
	}},
	"PalettePreview": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		_, _, err := f.c.PalettePreview(ctx, a, "ocean", "")
		return err
	}},
	"ResetSetting": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ResetSetting(ctx, a, "manual.details"))
	}},
	"TextList": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.TextList(ctx, a))
	}},
	"ChangeText": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ChangeText(ctx, a, "trial.done", "ru", "Готово, ещё {days} дн."))
	}},
	"SetText": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SetText(ctx, a, "trial.done", "ru", "Готово, ещё {days} дн.")
	}},
	"ResetText": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.ResetText(ctx, a, "trial.done", "ru")
	}},
	"MaintenanceState": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.MaintenanceState(ctx, a))
	}},
	"AdminGateLink": {anyAdmin, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.AdminGateLink(ctx, a))
	}},
	"RotateAdminGate": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RotateAdminGate(ctx, a))
	}},
	"SetMaintenance": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.SetMaintenance(ctx, a, true, "Обновляем серверы"))
	}},
	"SetAppIcon": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SetAppIcon(ctx, a, f.icon)
	}},
	"ResetAppIcon": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.ResetAppIcon(ctx, a)
	}},
	"SetScreenPhoto": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.SetScreenPhoto(ctx, a, "menu", f.icon)
	}},
	"ResetScreenPhoto": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.ResetScreenPhoto(ctx, a, "menu")
	}},
	"ScreenPhotoFile": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ScreenPhotoFile(ctx, a, "menu"))
	}},
	"ScreenPhotos": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ScreenPhotos(ctx, a))
	}},
	"UploadDesign": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.UploadDesign(ctx, a, designZip("index.html", designPage, "a.css", "body{}")))
	}},
	"Designs": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Designs(ctx, a))
	}},
	"ActivateDesign": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.ActivateDesign(ctx, a, shaOf(f.design))
	}},
	"PreviewImport": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.PreviewImport(ctx, a))
	}},
	"RequestImport": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestImport(ctx, a))
	}},
	"ImportPanel": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ImportPanel(ctx, a, false))
	}},
	"ImportBot": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ImportBot(ctx, a, core.MigBundle{Source: core.MigBedolaga}, false))
	}},
	"PreviewBotImport": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.PreviewBotImport(ctx, a, core.MigBedolaga, strings.NewReader("{}")))
	}},
	"RequestBotImport": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.RequestBotImport(ctx, a, core.MigBedolaga, strings.NewReader("{}")))
	}},
	"NewChatCode": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.NewChatCode(ctx, a))
	}},
	"ChatState": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.ChatState(ctx, a))
	}},
	"CheckChatTopic": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.CheckChatTopic(ctx, a, core.TopicPayments))
	}},
	"RecreateChatTopics": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.RecreateChatTopics(ctx, a)
	}},
	"UnbindChat": {onlyOwner, "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return f.c.UnbindChat(ctx, a)
	}},
	// Проверка права на адрес API: тот же readAs, что у функций.
	"Require": {need(core.PermStats), "", func(ctx context.Context, f *permFix, a core.Actor) error {
		return errOf(f.c.Require(ctx, a, core.PermStats, "test"))
	}},
	"BindChat": {onlyOwner, "код привязки пишут в группе, куда может зайти кто угодно: чужие попытки не засоряют журнал и не будят владельца тревогой",
		func(ctx context.Context, f *permFix, a core.Actor) error {
			return f.c.BindChat(ctx, a, -100500, f.chatCode)
		}},
}
