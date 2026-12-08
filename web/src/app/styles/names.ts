// Имена видов кабинета и как вид попадает на страницу. Вид выбирает владелец (app.style), сервер вшивает его
// метатегом worker-style; скрипт ставит data-style на корень до первой отрисовки, дальше вид не меняется.

export const STYLE_NAMES = ['card', 'wallet', 'aura'] as const
export type StyleName = (typeof STYLE_NAMES)[number]
export const DEFAULT_STYLE: StyleName = 'card'

/** Вид по имени. Неизвестное или пустое имя: вид по умолчанию. */
export function styleName(v: string | null | undefined): StyleName {
  return STYLE_NAMES.find((n) => n === v) ?? DEFAULT_STYLE
}

/** Вид из метатега worker-style страницы. */
export function pageStyle(doc: Document): StyleName {
  return styleName(doc.querySelector('meta[name="worker-style"]')?.getAttribute('content'))
}

/** Ставит вид на корень: по [data-style] вид красит общие части. */
export function applyStyle(root: HTMLElement, name: StyleName): void {
  root.dataset.style = name
}

/** Вид «Свой»: дизайн владельца во фрейме. Встроенным видом при нём служит вид по умолчанию. */
export const CUSTOM_STYLE = 'custom'

/** Свой дизайн страницы. origin это источник фрейма: 'null' у архива в песочнице, https://<хост> у своего хостинга. */
export interface DesignPage {
  source: 'archive' | 'url'
  url: string
  origin: string
}

const ARCHIVE_PAGE = /^\/design\/[0-9a-f]{64}\/index\.html$/

/** Свой дизайн из метатегов worker-design-source и worker-design-url при виде «Свой». Адрес не тот: null,
 * кабинет рисует встроенный вид. Свой хостинг на источнике самой страницы не принимается. */
export function pageDesign(doc: Document): DesignPage | null {
  const meta = (name: string) => doc.querySelector(`meta[name="${name}"]`)?.getAttribute('content') ?? ''
  if (meta('worker-style') !== CUSTOM_STYLE) return null
  const source = meta('worker-design-source')
  const url = meta('worker-design-url')
  if (source === 'archive') return ARCHIVE_PAGE.test(url) ? { source, url, origin: 'null' } : null
  if (source !== 'url') return null
  try {
    const u = new URL(url)
    const here = doc.defaultView?.location.origin
    return u.protocol === 'https:' && !u.username && !u.password && u.origin !== here ? { source, url: u.href, origin: u.origin } : null
  } catch {
    return null
  }
}
