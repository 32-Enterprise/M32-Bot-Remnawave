// Значок устройства по платформе из панели.
import type { AuraIcon } from '../ui/icons'

export function deviceIcon(platform: string): AuraIcon {
  const p = platform.toLowerCase()
  if (/ios|iphone|ipad/.test(p)) return 'phone'
  if (/android/.test(p)) return /tv/.test(p) ? 'tv' : 'android'
  if (/tv/.test(p)) return 'tv'
  if (/mac/.test(p)) return 'laptop'
  return 'desktop'
}
