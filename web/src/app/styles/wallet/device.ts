// Знак устройства в списке «Кошелька» по платформе и модели.
import type { DeviceView } from '../../../lib/types.gen'
import type { WIcon } from './icons'

export function deviceIcon(d: Pick<DeviceView, 'platform' | 'model'>): WIcon {
  const s = `${d.platform} ${d.model}`
  if (/\btv\b|television|телевизор/i.test(s)) return 'tv'
  if (/ios|iphone|ipad/i.test(s)) return 'iphone'
  if (/android/i.test(s)) return 'android'
  if (/mac|windows|linux|desktop/i.test(s)) return 'laptop'
  return 'phone'
}
