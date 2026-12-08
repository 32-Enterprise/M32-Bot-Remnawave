// Значок устройства в списке «Кошелька» по платформе и модели: телефон Apple в цвете бренда, Android и
// телевизоры зелёным, компьютеры серым.
import type { DeviceView } from '../../../lib/types.gen'
import type { WIcon } from './icons'

export interface DeviceMark {
  icon: WIcon
  /** Цвет квадрата: токен вида. */
  color: string
}

export function deviceMark(d: Pick<DeviceView, 'platform' | 'model'>): DeviceMark {
  const s = `${d.platform} ${d.model}`
  if (/\btv\b|television|телевизор/i.test(s)) return { icon: 'tv', color: 'var(--w-sq-green)' }
  if (/ios|iphone|ipad/i.test(s)) return { icon: 'iphone', color: 'var(--w-sq-brand)' }
  if (/android/i.test(s)) return { icon: 'android', color: 'var(--w-sq-green)' }
  if (/mac|windows|linux|desktop/i.test(s)) return { icon: 'laptop', color: 'var(--w-sq-gray)' }
  return { icon: 'phone', color: 'var(--w-sq-gray)' }
}
