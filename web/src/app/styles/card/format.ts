// Подписи вида «Карта»: дата днём и месяцем, время, срок в месяцах, буква бренда, чем подключено устройство,
// выделенная часть текста, значок способа оплаты.
import type { Translate } from '../../../lib/texts'
import type { DeviceView } from '../../../lib/types.gen'
import { deviceTitle } from '../../model/devices.svelte'
import type { CardIcon } from './icons'

/** «30 декабря» по языку абонента. */
export function dayMonth(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'long' }).format(new Date(iso))
}

/** «8 дек.» для узкой колонки дат. */
export function shortDay(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'short' }).format(new Date(iso))
}

/** «12:22» по языку абонента. */
export function timeOf(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { hour: '2-digit', minute: '2-digit' }).format(new Date(iso))
}

/** Срок целыми месяцами (30 дней, а год 12 месяцев); null, если в месяцы не делится. */
export function months(days: number): number | null {
  if (days === 365 || days === 366) return 12
  return days % 30 === 0 ? days / 30 : null
}

/** Срок словами: целые месяцы «3 месяца», иначе дни. */
export function termText(t: Translate, days: number): string {
  const m = months(days)
  return m ? t('app.card_months', { n: m }) : t('app.buy_days', { days })
}

/** Знак бренда на карте: первая буква названия. */
export function monogram(name: string): string {
  return [...name.trim()][0]?.toUpperCase() ?? ''
}

/** Чем и на чём подключено устройство фразой: «Happ на iOS». Платформу из названия не повторяем, нет одного,
 * остаётся другое. */
export function deviceVia(d: DeviceView, t: Translate): string {
  const platform = d.platform !== deviceTitle(d) ? d.platform : ''
  if (d.app && platform) return t('app.card_device_via', { app: d.app, platform })
  return d.app || platform
}

/** Текст вокруг подстановки: перевод с меткой вместо значения режется на до и после, чтобы значение выделить. */
export const MARK = '\u0001'
export function around(text: string): [string, string] {
  const i = text.indexOf(MARK)
  return i < 0 ? [text, ''] : [text.slice(0, i), text.slice(i + MARK.length)]
}

/** Значок способа оплаты по имени кассы. */
export function gatewayIcon(name: string): CardIcon {
  const n = name.toLowerCase()
  if (n.includes('star')) return 'star'
  if (/crypt|ton|usdt|heleket/.test(n)) return 'coin'
  if (n === 'manual') return 'wallet'
  return 'card'
}
