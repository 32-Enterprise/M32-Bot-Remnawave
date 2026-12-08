// Тексты Worker по умолчанию, которые нужны SDK без кабинета: отказ подключения на языке браузера, а в режиме
// примера тексты для wd.t (ключи шаблона и документа) и ошибки примера. Те же, что отдаёт сервер (texts/*.go):
// texts.test.ts сверяет их с /api/app/texts и проверяет, что каждый ключ шаблона и документа здесь есть. Весь набор
// не берётся: он в несколько раз больше самого SDK.
export const SDK_TEXTS: { ru: Record<string, string>; en: Record<string, string> } = {
  ru: {
    'app.back': 'Назад',
    'app.buy_days': '{days|день|дня|дней}',
    'app.connect_title': 'Подключение',
    'app.devices_delete': 'Удалить',
    'app.devices_empty': 'Устройств пока нет. Они появятся, когда вы подключитесь.',
    'app.devices_title': 'Устройства',
    'app.home_balance': 'Баланс',
    'app.home_buy': 'Купить',
    'app.home_connect': 'Подключить',
    'app.home_copy': 'Скопировать',
    'app.home_ended': 'закончилась {date}',
    'app.home_link': 'Ссылка подписки',
    'app.home_renew': 'Продлить',
    'app.home_trial': 'Попробовать бесплатно',
    'app.home_until': 'до {date}',
    'app.pay_failed': 'Платёж не прошёл',
    'app.sub_title': 'Подписка',
    'app.tab_tariffs': 'Тарифы',
    'err.bridge_bad_params': 'Не получилось выполнить. Закройте приложение, откройте снова и попробуйте ещё раз',
    'err.bridge_no_host': 'Приложение не ответило. Закройте его, откройте снова и попробуйте ещё раз',
    'err.bridge_no_method': 'Это действие здесь недоступно. Откройте меню и выберите другое',
    'err.bridge_offline': 'Нет связи с сервером. Проверьте интернет и попробуйте снова',
    'err.bridge_preview': 'В превью действия не выполняются: это пример без настоящих покупок',
    'err.not_found': 'Этого уже нет. Откройте меню и выберите заново',
    'err.promo_not_found': 'Такого промокода нет. Проверьте написание и пришлите ещё раз',
  },
  en: {
    'err.bridge_no_host': "The app didn't answer. Close it, open it again and try once more",
  },
}

/** Язык браузера: русский или английский. */
export function browserLang(win: Window): 'ru' | 'en' {
  return /^ru\b/i.test(win.navigator?.language ?? '') ? 'ru' : 'en'
}
