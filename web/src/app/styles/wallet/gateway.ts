// Знак способа оплаты в строке: Stars звездой, криптовалюта монетой, ручная касса листом, остальное картой.
// Цвет квадрата из производных токенов вида.
import type { WIcon } from './icons'

const CRYPTO = new Set(['cryptobot', 'cryptomus', 'heleket'])

export function gatewayMark(name: string): { icon: WIcon; color: string } {
  if (name === 'stars') return { icon: 'star', color: 'var(--w-sq-orange)' }
  if (CRYPTO.has(name)) return { icon: 'coin', color: 'var(--w-sq-cyan)' }
  if (name === 'manual') return { icon: 'doc', color: 'var(--w-sq-gray)' }
  return { icon: 'card', color: 'var(--w-sq-brand)' }
}
