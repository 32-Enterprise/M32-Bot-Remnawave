package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// adminRoute это строка таблицы прав: адрес, право на него и обработчик. Пустое право значит любого
// вошедшего админа, core.PermOwner только владельца. Все адреса админки кроме входа заведены здесь,
// поэтому проверка права не зависит от того, помнил ли о ней автор обработчика.
type adminRoute struct {
	Pattern string
	Perm    core.Perm
	H       adminHandler
}

// AdminRoute это строка таблицы прав без обработчика: её читают тесты.
type AdminRoute struct {
	Pattern string
	Perm    core.Perm
}

// routes это вся таблица. Новый адрес добавляется сюда с правом, иначе его нет.
func (a *adminAPI) routes() []adminRoute {
	return []adminRoute{
		{"GET /api/admin/me", "", a.me},
		{"POST /api/admin/logout", "", a.logout},
		{"GET /api/admin/confirms", "", a.confirmsList},
		{"GET /api/admin/menu", "", a.menuGet},
		{"GET /api/admin/attention", "", a.attentionGet},
		{"GET /api/admin/search", "", a.searchGet},

		{"GET /api/admin/users", core.PermUsers, a.usersList},
		{"GET /api/admin/users/{id}", core.PermUsers, a.userCard},
		{"POST /api/admin/users/{id}/balance", core.PermGrant, a.userBalance},
		{"POST /api/admin/users/{id}/days", core.PermGrant, a.userDays},
		{"POST /api/admin/users/{id}/ban", core.PermBan, a.userBan(true)},
		{"POST /api/admin/users/{id}/unban", core.PermBan, a.userBan(false)},
		{"POST /api/admin/users/{id}/recurring/off", core.PermGrant, a.userRecurringOff},
		{"POST /api/admin/users/{id}/message", core.PermSupport, a.userMessage},
		{"POST /api/admin/users/{id}/devices/reset", core.PermGrant, a.userDevicesReset},
		{"POST /api/admin/users/{id}/link/revoke", core.PermGrant, a.userLinkRevoke},

		{"GET /api/admin/stats", core.PermStats, a.statsGet},
		{"GET /api/admin/overview", core.PermStats, a.overviewGet},

		{"GET /api/admin/tariffs", core.PermTariffs, a.tariffsList},
		{"POST /api/admin/tariffs", core.PermTariffs, a.tariffSave},
		{"POST /api/admin/tariffs/{id}", core.PermTariffs, a.tariffSave},

		{"GET /api/admin/promos", core.PermPromo, a.promosList},
		{"POST /api/admin/promos", core.PermPromo, a.promoSave},
		{"POST /api/admin/promos/{id}", core.PermPromo, a.promoSave},
		{"POST /api/admin/promos/{id}/active", core.PermPromo, a.promoActive},

		{"GET /api/admin/campaigns", core.PermStats, a.campaignsList},
		{"POST /api/admin/campaigns", core.PermPromo, a.campaignSave},
		{"POST /api/admin/campaigns/{id}", core.PermPromo, a.campaignSave},
		{"GET /api/admin/campaigns/{id}/report", core.PermStats, a.campaignReport},
		{"GET /api/admin/referrals", core.PermStats, a.refLeaders},

		{"GET /api/admin/broadcasts", core.PermBroadcast, a.broadcastsList},
		{"GET /api/admin/broadcasts/segment", core.PermBroadcast, a.broadcastSegment},
		{"GET /api/admin/broadcasts/{id}", core.PermBroadcast, a.broadcastGet},
		{"POST /api/admin/broadcasts", core.PermBroadcast, a.broadcastCreate},
		{"POST /api/admin/broadcasts/{id}/test", core.PermBroadcast, a.broadcastTest},
		{"POST /api/admin/broadcasts/{id}/start", core.PermBroadcast, a.broadcastStart},
		{"POST /api/admin/broadcasts/{id}/cancel", core.PermBroadcast, a.broadcastCancel},

		{"GET /api/admin/texts", core.PermOwner, a.textsList},
		{"POST /api/admin/texts/set", core.PermOwner, a.textSet},
		{"POST /api/admin/texts/reset", core.PermOwner, a.textReset},
		{"GET /api/admin/settings", core.PermOwner, a.settingsList},
		{"POST /api/admin/settings/set", core.PermOwner, a.settingSet},
		{"POST /api/admin/settings/reset", core.PermOwner, a.settingReset},
		{"POST /api/admin/settings/set_many", core.PermOwner, a.settingsSetMany},
		{"GET /api/admin/gateways", core.PermOwner, a.gatewaysList},
		{"POST /api/admin/bot/token", core.PermOwner, a.botToken},
		{"POST /api/admin/miniapp/mode", core.PermOwner, a.miniAppMode},
		{"GET /api/admin/miniapp/designs", core.PermOwner, a.designsList},
		{"POST " + DesignUploadPath, core.PermOwner, a.designUpload},
		{"POST /api/admin/miniapp/designs/activate", core.PermOwner, a.designActivate},
		{"POST /api/admin/gate/rotate", core.PermOwner, a.gateRotate},
		{"GET /api/admin/palette", core.PermOwner, a.paletteGet},
		{"POST /api/admin/palette/preview", core.PermOwner, a.palettePreview},
		{"GET /api/admin/keys", core.PermOwner, a.keysList},
		{"POST /api/admin/keys", core.PermOwner, a.keyCreate},
		{"POST /api/admin/keys/{id}/off", core.PermOwner, a.keyOff},
		{"GET /api/admin/team", core.PermOwner, a.teamList},
		{"POST /api/admin/team/add", core.PermOwner, a.teamAdd},
		{"POST /api/admin/team/remove", core.PermOwner, a.teamRemove},
		{"GET /api/admin/sessions", core.PermOwner, a.sessionsList},
		{"POST /api/admin/sessions/close", core.PermOwner, a.sessionClose},
		{"GET /api/admin/audit", core.PermOwner, a.auditList},
		{"POST /api/admin/import/preview", core.PermOwner, a.importPreview},
		{"POST /api/admin/import/apply", core.PermOwner, a.importApply},
		{"POST /api/admin/migrate/preview", core.PermOwner, a.migratePreview},
		{"POST /api/admin/migrate/apply", core.PermOwner, a.migrateApply},
		{"GET /api/admin/maintenance", core.PermOwner, a.maintenanceGet},
		{"POST /api/admin/maintenance", core.PermOwner, a.maintenanceSet},
		{"GET /api/admin/app-icon", core.PermOwner, a.appIconGet},
		{"GET /api/admin/bot-profile", core.PermOwner, a.botProfileGet},
		{"POST /api/admin/bot-profile", core.PermOwner, a.botProfileSet},
		{"POST /api/admin/bot-profile/photo", core.PermOwner, a.botPhotoSet},
		{"POST /api/admin/bot-profile/photo/remove", core.PermOwner, a.botPhotoRemove},
		{"POST /api/admin/app-icon", core.PermOwner, a.appIconSet},
		{"POST /api/admin/app-icon/reset", core.PermOwner, a.appIconReset},
		{"GET /api/admin/design", core.PermOwner, a.designGet},
		{"POST /api/admin/design/photo", core.PermOwner, a.designPhotoSet},
		{"POST /api/admin/design/photo/reset", core.PermOwner, a.designPhotoReset},
		{"GET /api/admin/design/photo/{screen}", core.PermOwner, a.designPhotoFile},
		{"POST /api/admin/design/preview", core.PermOwner, a.designPreview},
		{"POST /api/admin/design/send", core.PermOwner, a.designSend},
		{"GET /api/admin/notifications", core.PermOwner, a.notifyGet},
		{"POST /api/admin/notifications/code", core.PermOwner, a.notifyCode},
		{"POST /api/admin/notifications/check", core.PermOwner, a.notifyCheck},
		{"POST /api/admin/notifications/topics", core.PermOwner, a.notifyTopics},
		{"POST /api/admin/notifications/unbind", core.PermOwner, a.notifyUnbind},
		{"GET /api/admin/setup", core.PermOwner, a.setupGet},
		{"POST /api/admin/setup/check", core.PermOwner, a.setupCheck},
		{"POST /api/admin/setup/hide", core.PermOwner, a.setupHide},

		{"GET /api/admin/payments", core.PermStats, a.paymentsList},
		{"POST /api/admin/payments/{id}/confirm", core.PermGrant, a.paymentConfirm},
		{"POST /api/admin/payments/{id}/refund", core.PermOwner, a.paymentRefund},
		{"GET /api/admin/withdrawals", core.PermGrant, a.withdrawalsList},
		{"GET /api/admin/withdrawals/{id}", core.PermGrant, a.withdrawalCard},
		{"POST /api/admin/withdrawals/{id}/take", core.PermGrant, a.withdrawalTake},
		{"POST /api/admin/withdrawals/{id}/paid", core.PermGrant, a.withdrawalPaid},
		{"POST /api/admin/withdrawals/{id}/reject", core.PermGrant, a.withdrawalReject},
	}
}

// AdminRoutes отдаёт таблицу прав адресов админки.
func AdminRoutes() []AdminRoute {
	var out []AdminRoute
	for _, rt := range (&adminAPI{}).routes() {
		out = append(out, AdminRoute{Pattern: rt.Pattern, Perm: rt.Perm})
	}
	return out
}

// guarded оборачивает обработчик: сессия, право из таблицы (ядро), потом сам обработчик. Ключу чтения открыт
// только GET: какие права у ключа, решает ядро, а изменяющий запрос до ядра не доходит вовсе.
func (a *adminAPI) guarded(rt adminRoute) Handler {
	return a.auth(func(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
		if ad.ReadKey && r.Method != http.MethodGet {
			return nil, core.ErrForbidden
		}
		if _, err := a.d.Core.Require(r.Context(), ad.Actor, rt.Perm, rt.Pattern); err != nil {
			return nil, err
		}
		return rt.H(w, r, ad)
	})
}
