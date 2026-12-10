import type { IconName } from './icons'

// Значок пункта меню по экрану (id из menu.ts). Меню плоское: у каждого экрана свой значок.
const NAV_ICONS: Record<string, IconName> = {
  overview: 'pulse',
  payments: 'rub',
  withdrawals: 'out',
  gateways: 'card',
  users: 'users',
  tariffs: 'tag',
  promos: 'ticket',
  campaigns: 'link',
  broadcasts: 'send',
  miniapp: 'phone',
  profile: 'idcard',
  design: 'layout',
  palette: 'drop',
  texts: 'doc',
  notifications: 'bell',
  team: 'shield',
  audit: 'list',
  maintenance: 'wrench',
  migrate: 'move',
  settings: 'sliders',
}

/** Значок экрана; у неизвестного экрана нейтральный список. */
export function navIcon(id: string): IconName {
  return NAV_ICONS[id] ?? 'list'
}
