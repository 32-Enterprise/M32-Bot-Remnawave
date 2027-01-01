package core

import (
	"slices"
	"sort"
)

// auditBase это действия, которые ядро пишет в журнал своим именем (asAdmin, ownerAction, audit).
// Новое действие добавляется сюда: тест ядра падает, если журнал получил действие не из списка.
var auditBase = []string{
	"admin.allow_all", "admin.gate.create", "admin.gate.off", "admin.gate.rotate", "app.icon_reset", "app.icon_set", "app.mode", "balance.adjust", "bot.photo_remove", "bot.photo_set", "bot.profile_set", "broadcast.cancel", "broadcast.create",
	"broadcast.start", "campaign.save", "chat.bind", "chat.check", "chat.code", "chat.topics", "chat.unbind", "design.activate", "design.photo_reset", "design.photo_set", "design.upload",
	"devices.reset", "devices.reset.request", "import.bot", "import.panel", "link.revoke", "link.revoke.request",
	"login", "maintenance.off", "maintenance.on", "maintenance.text", "owner.password", "payment.confirm",
	"payment.refund", "promo.save", "read_key.off", "recurring.disable", "secret.set", "session.close", "setting.set",
	"setup.check", "setup.hide", "sub.grant_days", "support.reply", "tariff.save", "text.reset", "text.set", "user.ban", "user.message", "user.unban", "withdraw.paid",
	"withdraw.reject", "withdraw.take",
}

// confirmKinds это виды заявок «Да», которые создаёт ядро. По ним пишутся request:<вид>, approve:<вид> и
// reject:<вид>. Вход (login) запрашивается и подтверждается своими записями, в журнал идёт только его «Нет».
var confirmKinds = []string{
	"add_admin", "add_read_key", "bot_token", "broadcast_start", "import", "import_bot", "maintenance_text", "remove_admin", "secret",
	"setting", "tariff_save", "text_set",
}

// AuditActions отдаёт по алфавиту все виды действий, которые ядро пишет в журнал: свои действия и request:,
// approve:, reject: для каждого вида заявки «Да». Отказы denied:<проверка> в список не входят: после
// префикса стоит имя проверки или адрес API, по нему админка подписывает отказ сама.
func AuditActions() []string {
	out := slices.Clone(auditBase)
	for _, k := range confirmKinds {
		out = append(out, "request:"+k, "approve:"+k, "reject:"+k)
	}
	out = append(out, "reject:login")
	sort.Strings(out)
	return out
}
