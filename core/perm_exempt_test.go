package core_test

// Причины исключений из таблицы прав.
const (
	// Абонент действует от своего имени: номер абонента берёт бот из апдейта Telegram или API из сессии кабинета.
	whyUser = "функция абонента: действует над своим аккаунтом, номер абонента из сессии или апдейта"
	// Вход и регистрация: личность ещё только проверяется, прав у вызывающего нет.
	whyLogin = "вход или регистрация: личность проверяется паролем, кодом или подписью, прав ещё нет"
	// Кнопка в сообщении Telegram: нажать может только адресат сообщения, это и есть проверка.
	whyButton = "нажатие кнопки: подтверждение принимает только адресат сообщения, чужое нажатие ErrForbidden"
	// Воркер, планировщик и вебхуки: зовёт процесс, а не человек.
	whyJob = "служебная: зовут воркер, планировщик или вебхук кассы и панели, не человек"
	// Команды запуска и настройки процесса: зовёт cmd/worker при старте или из консоли сервера.
	whyStart = "служебная: зовёт cmd/worker при старте или консольная команда на сервере"
	// Чтение открытых данных и настроек без действия над чужим аккаунтом.
	whyRead = "чтение того, что видят все абоненты, или настройки процесса: ничего не меняет и тайн не отдаёт"
	// Вход, где ядро выдаёт Actor: личность уже проверена (Telegram, консоль сервера), права проверит функция админа.
	whyActor = "вход Actor: ядро выдаёт Actor по проверенной личности, права проверяют asAdmin и readAs в функции админа"
	// Входы для тестов ядра: рабочий код зовёт варианты с ключом повтора.
	whyTestOnly = "только в тестах (export_test.go): вход без ключа повтора, у каждого вызова новый ключ"
	// Поддержка: сообщение абонента копируется в группу админов с карточкой и связью «сообщение в группе ↔ абонент».
	whySupport = "служебная поддержки: зовёт бот на сообщение абонента, чтобы переслать его в группу админов; ответ абоненту (SupportUser) в таблице прав"
)

// permExempt это методы ядра, которые не функции админа, с причиной.
var permExempt = map[string]string{
	"AcceptLegal": whyUser, "Addons": whyUser, "ApplyPromo": whyUser, "DesignError": whyUser, "DesignFailed": whyUser,
	"BuyDeviceOnce": whyUser, "BuyGift": whyUser, "BuyOrRemember": whyUser,
	"BuyTrafficOnce": whyUser, "BuyTrial": whyUser, "CancelGift": whyUser,
	"CancelPlanOnce": whyUser, "CheckPayment": whyUser, "CheckStarsSub": whyUser, "ClaimGift": whyUser, "ConfirmConsent": whyUser,
	"AutopayGateways": whyUser, "ConsentProposal": whyUser, "ConsentTerms": whyUser, "Consents": whyUser, "CreatePayment": whyUser,
	"CreatePaymentFrom": whyUser, "CreateSavingPayment": whyUser, "DeleteDevice": whyUser, "Devices": whyUser,
	"DisableRecurring": whyUser, "GiftCode": whyUser, "GiftQuote": whyUser, "History": whyUser,
	"LinkEmailConfirm": whyUser, "LinkEmailStart": whyUser, "LinkTgStart": whyUser, "LiveConsent": whyUser,
	"LiveStarSubs": whyUser, "LogoutAll": whyUser, "MarkReachable": whyUser, "MarkUnreachable": whyUser,
	"MyGifts": whyUser, "MyPayment": whyUser, "PendingChoice": whyUser, "Quote": whyUser, "RefStats": whyUser, "RefMoney": whyUser, "RequestWithdraw": whyUser, "CancelWithdraw": whyUser, "UserWithdraw": whyUser,
	"RememberBuy": whyUser, "RenewOf": whyUser, "RenameDevice": whyUser, "ResetDevices": whyUser, "RevokeLink": whyUser,
	"SetAutoRenew": whyUser, "SetLang": whyUser, "SetMailSubscription": whyUser, "SetNotifyMail": whyUser,
	"SetScreen": whyUser, "Sub": whyUser, "TariffsFor": whyUser, "Trial": whyUser, "AutoTrial": whyUser, "UnlinkTelegram": whyUser, "Serving": whyUser,
	"Feature": whyRead, "Features": whyRead, "Need": whyRead, "ScreenPhotoFor": whyRead, "AppMode": whyRead, "MenuButtonApp": whyRead, "Palette": whyRead, "AppName": whyRead, "AppNameOf": whyRead, "EndingSoon": whyRead, "RefDays": whyRead, "RefReward": whyRead, "WithdrawOn": whyRead, "WithdrawMin": whyRead,
	"RefreshScreenPhoto": whyJob,
	"User":               whyUser, "UserByTg": whyUser, "TgUnlinkUntil": whyUser, "LegalNeeded": whyUser, "TrialOpen": whyUser, "FreeTrialFor": whyUser,
	"GatewaysFor": whyUser, "Unsubscribe": whyUser, "UnsubscribeLang": whyUser, "ParseUnsubToken": whyUser,

	"Register": whyLogin, "RegisterCampaign": whyLogin, "RegisterRef": whyLogin, "TgLogin": whyLogin,
	"EmailStart": whyLogin, "EmailVerify": whyLogin, "OpenSession": whyLogin, "SessionUser": whyLogin,
	"Logout": whyLogin, "LoginStart": whyLogin, "LoginPoll": whyLogin, "LoginFinish": whyLogin,
	"SessionAdmin": whyLogin, "WebLoginStart": whyLogin, "WebLoginOpen": whyLogin, "WebLoginPoll": whyLogin,
	"LinkTgOpen": whyLogin,
	// Ворота админки: кука или секрет из ссылки и есть проверка, прав у посетителя ещё нет.
	"AdminGateEnter": whyLogin, "AdminGatePass": whyLogin,

	"AnswerConfirm": whyButton, "AnswerConfirmRun": whyButton, "AnswerLogin": whyButton, "AnswerLoginCode": whyButton,
	"WebLoginAnswer": whyButton, "LinkTgConfirm": whyButton, "LinkTgCancel": whyButton,

	"AutoRenewDue": whyJob, "ChargeDue": whyJob, "CleanCabinet": whyJob, "CleanSupport": whyJob, "CleanBotImports": whyJob,
	"ExpireDue": whyJob, "ProcessDue": whyJob, "Reconcile": whyJob, "ReconcilePayments": whyJob,
	"RefundDueGifts": whyJob, "RemindDue": whyJob, "RunBroadcast": whyJob, "SendSummary": whyJob,
	"HandlePanelEvent": whyJob, "Credit": whyJob, "CreditOwn": whyJob, "ChargeRecurring": whyJob,
	"FindPending": whyJob, "ReportError": whyJob, "Kick": whyJob, "PaymentExternalID": whyJob,
	"PaymentSource": whyJob,
	"SyncSub":       "только в тестах (export_test.go): повтор синхронизации",
	"NotifyUser":    "только в тестах (export_test.go): уведомление абоненту по ключу, как его ставят сценарии ядра",

	"Buy": whyTestOnly, "BuyDevice": whyTestOnly, "BuyTraffic": whyTestOnly, "CancelPlan": whyTestOnly,
	"AdminAdjust": whyTestOnly, "GrantDays": whyTestOnly, "ConfirmManual": whyTestOnly,

	"AllowAllAdminIPs": whyStart, "SetOwnerPassword": whyStart, "OnApproved": whyStart, "Live": whyStart,
	"Settle":          "служебная: служба ждёт работу после «Да», которая идёт в фоне, перед закрытием базы",
	"EnsureAdminGate": whyStart, "AdminGateOff": whyStart, "SetBotTitle": whyStart,
	"SetChatTopics": "служебная: бот записывает темы, которые сам создал в уже привязанной группе",
	"ChatLost":      "служебная: бот передаёт, что Telegram убрал его из группы; отвязывается, только если привязана именно она",

	"AdminChat": whyRead, "AppIcon": whyRead, "AppIconURL": whyRead, "EmailOn": whyRead, "FreeTrialOn": whyRead, "Gateways": whyRead,
	"GiftTTLDays": whyRead, "Lang": whyRead, "LegalTerms": whyRead, "Location": whyRead, "DayEnd": whyRead, "DayOf": whyRead, "Maintenance": whyRead,
	"PaidTrial": whyRead, "RecurringGateways": whyRead, "RecurringOn": whyRead, "StarsFor30": whyRead,
	"Tariff": whyRead, "Tariffs": whyRead, "TopupPresets": whyRead, "ActiveDesign": whyRead, "SupportInChat": whyRead,
	"SupportLink": whyRead, "TrialShown": whyRead, "AppLinks": whyRead, "ConnectOther": whyRead,

	"StaffActor": whyActor, "GroupActor": whyActor, "ConsoleActor": whyActor, "ReadKeyActor": whyActor,
	// Ворота админки для ключа чтения: ключ и есть проверка, адрес и права проверяет ReadKeyActor.
	"ReadKeyPass": whyLogin,

	"SupportCard": whySupport, "LinkSupport": whySupport,

	"DesignFiles": "служебная раздачи /design/: файлы архива дизайна получает любой, кто знает sha архива, тайн в архиве нет",
}
