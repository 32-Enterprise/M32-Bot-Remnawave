import { parseRub, rub } from '../format'

// Деньги в админке: копейки с сервера, рубли на экране и в поле ввода.
export { parseRub, rub }

/** Значение для поля ввода: «199» или «199,50», без знака рубля и пробелов. */
export function rubField(kop: number | null): string {
  if (kop === null) return ''
  const sign = kop < 0 ? '-' : ''
  const abs = Math.abs(kop)
  const k = abs % 100
  return sign + String(Math.floor(abs / 100)) + (k ? ',' + String(k).padStart(2, '0') : '')
}
