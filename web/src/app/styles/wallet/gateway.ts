// Знак способа оплаты в строке: Stars звездой, криптовалюта монетой, ручная касса листом, остальное картой.
import type { WIcon } from './icons'

const CRYPTO = new Set(['cryptobot', 'cryptomus', 'heleket'])

export function gatewayIcon(name: string): WIcon {
  if (name === 'stars') return 'star'
  if (CRYPTO.has(name)) return 'coin'
  if (name === 'manual') return 'doc'
  return 'card'
}
