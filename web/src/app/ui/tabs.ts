// Вкладки нижней панели: куда ведут, подпись, значок и раздел, без которого вкладки нет.
import type { Router } from '../../lib/router'
import type { IconName } from './icons'

export interface Tab {
  to: string
  key: string
  icon: IconName
  feature: string
}

export const TABS: Tab[] = [
  { to: '/', key: 'app.tab_home', icon: 'home', feature: '' },
  { to: '/buy', key: 'app.tab_tariffs', icon: 'tag', feature: '' },
  { to: '/devices', key: 'app.tab_devices', icon: 'device', feature: 'devices' },
  { to: '/more', key: 'app.tab_more', icon: 'more', feature: '' },
]

/** Вкладки, которые видит абонент: выключенный владельцем раздел пропадает и с панели. */
export function visibleTabs(features: string[]): Tab[] {
  return TABS.filter((t) => t.feature === '' || features.includes(t.feature))
}

/** К какой вкладке относится экран: подключение к главной, покупка и оплата к тарифам, остальное к «Ещё». */
export function tabOf(path: string): string {
  const head = '/' + (path.split('/')[1] ?? '')
  if (head === '/' || head === '/connect') return '/'
  if (head === '/buy' || head === '/trial' || head === '/pay') return '/buy'
  if (head === '/devices') return '/devices'
  return '/more'
}

/** Переход по вкладке. С главной шаг вперёд, чтобы «Назад» вернул на неё; между вкладками замена шага,
 * чтобы история не копила прыжки по панели. */
export function goTab(router: Router, current: string, to: string): void {
  if (current === to) return
  if (current === '/') router.go(to)
  else router.replace(to)
}
