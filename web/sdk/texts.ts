// Тексты Worker по умолчанию, которые нужны SDK без кабинета: отказ подключения на языке браузера и ошибки
// режима примера. Те же, что отдаёт сервер (texts/*.go): texts.test.ts сверяет их с /api/app/texts.
export const SDK_TEXTS: { ru: Record<string, string>; en: Record<string, string> } = {
  ru: {
    'err.bridge_no_host': 'Приложение не ответило. Закройте его, откройте снова и попробуйте ещё раз',
    'err.bridge_offline': 'Нет связи с сервером. Проверьте интернет и попробуйте снова',
  },
  en: {
    'err.bridge_no_host': "The app didn't answer. Close it, open it again and try once more",
  },
}

/** Язык браузера: русский или английский. */
export function browserLang(win: Window): 'ru' | 'en' {
  return /^ru\b/i.test(win.navigator?.language ?? '') ? 'ru' : 'en'
}
