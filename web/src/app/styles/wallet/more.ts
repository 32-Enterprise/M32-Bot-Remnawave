// Строки «Ещё» в виде «Кошелёк»: значок и цвет квадрата по разделу модели (model/sections.ts). Раздел без
// своего вида получает нейтральный значок, так новая строка модели не пропадёт.
import type { WIcon } from './icons'

export interface RowLook {
  icon: WIcon
  /** Цвет квадрата: токен вида. */
  color: string
}

const LOOKS: Record<string, RowLook> = {
  '/sub': { icon: 'shield', color: 'var(--w-sq-brand)' },
  '/history': { icon: 'history', color: 'var(--w-sq-green)' },
  '/promo': { icon: 'ticket', color: 'var(--w-sq-orange)' },
  '/gift': { icon: 'gift', color: 'var(--w-sq-red)' },
  '/ref': { icon: 'users', color: 'var(--w-sq-pink)' },
  '/link': { icon: 'key', color: 'var(--w-sq-gray)' },
}

export function rowLook(to: string): RowLook {
  return LOOKS[to] ?? { icon: 'chev', color: 'var(--w-sq-gray)' }
}
