// Подписи вида «Карта»: дата днём и месяцем, срок в месяцах, буква бренда, значок устройства, выделенная часть текста.
import type { CardIcon } from './icons'

/** «30 декабря» по языку абонента. */
export function dayMonth(iso: string, lang: string): string {
  return new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'long' }).format(new Date(iso))
}

/** Срок целыми месяцами (30 дней, а год 12 месяцев); null, если в месяцы не делится. */
export function months(days: number): number | null {
  if (days === 365 || days === 366) return 12
  return days % 30 === 0 ? days / 30 : null
}

/** Знак бренда на карте: первая буква названия. */
export function monogram(name: string): string {
  return [...name.trim()][0]?.toUpperCase() ?? ''
}

/** Значок устройства по платформе из панели. */
export function deviceIcon(platform: string): CardIcon {
  const p = platform.toLowerCase()
  if (/tv/.test(p)) return 'tv'
  if (/ios|iphone|ipad/.test(p)) return 'phone'
  if (/android/.test(p)) return 'android'
  if (/mac/.test(p)) return 'laptop'
  if (/win|linux|desktop/.test(p)) return 'monitor'
  return 'phone'
}

/** Текст вокруг подстановки: перевод с меткой вместо значения режется на до и после, чтобы значение выделить. */
export const MARK = '\u0001'
export function around(text: string): [string, string] {
  const i = text.indexOf(MARK)
  return i < 0 ? [text, ''] : [text.slice(0, i), text.slice(i + MARK.length)]
}
