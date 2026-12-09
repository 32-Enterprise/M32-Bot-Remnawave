// Адрес иконки сервиса. Сервер вшивает в ссылку icon страницы версию (core.AppIconURL), логотип берёт её оттуда:
// новая иконка или палитра дают новый адрес, и Telegram с браузером не показывают старую картинку из кэша.
const ICON = '/app/icon.png'
const VERSIONED = /^\/app\/icon\.png\?v=[A-Za-z0-9_-]{1,64}$/

export function iconSrc(doc: Document): string {
  const href = doc.querySelector('link[rel="icon"]')?.getAttribute('href') ?? ''
  return VERSIONED.test(href) ? href : ICON
}

/** Владелец загрузил свою иконку: у адреса версия, и она не иконки по умолчанию (core.DefaultIconVersion
 * начинается с default-). Без версии неизвестно, считаем иконкой по умолчанию. */
export function customIcon(doc: Document): boolean {
  const src = iconSrc(doc)
  return src !== ICON && !src.startsWith(`${ICON}?v=default-`)
}
