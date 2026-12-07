// Вкладки нижней панели: куда ведут, подпись, значок и раздел, без которого вкладки нет.
import type { Router } from '../../lib/router'
import type { IconName } from './icons'

export interface Tab {
  to: string
  key: string
  icon: IconName
  feature: string
}

export const HOME_TAB: Tab = { to: '/', key: 'app.tab_home', icon: 'home', feature: '' }
export const TARIFFS_TAB: Tab = { to: '/buy', key: 'app.tab_tariffs', icon: 'tag', feature: '' }
export const DEVICES_TAB: Tab = { to: '/devices', key: 'app.tab_devices', icon: 'device', feature: 'devices' }
export const MORE_TAB: Tab = { to: '/more', key: 'app.tab_more', icon: 'more', feature: '' }

/** Все вкладки. Вид берёт из них свой набор (app/styles). */
export const TABS: Tab[] = [HOME_TAB, TARIFFS_TAB, DEVICES_TAB, MORE_TAB]

/** Вкладки вида, которые видит абонент: выключенный владельцем раздел пропадает и с панели. */
export function visibleTabs(features: string[], tabs: Tab[] = TABS): Tab[] {
  return tabs.filter((t) => t.feature === '' || features.includes(t.feature))
}

/** К какой вкладке относится экран: подключение к главной, покупка и оплата к тарифам, остальное к «Ещё».
 * Без вкладки тарифов в наборе вида покупка и оплата относятся к главной. */
export function tabOf(path: string, tabs: Tab[] = TABS): string {
  const head = '/' + (path.split('/')[1] ?? '')
  let tab = '/more'
  if (head === '/' || head === '/connect') tab = '/'
  else if (head === '/buy' || head === '/trial' || head === '/pay') tab = '/buy'
  else if (head === '/devices') tab = '/devices'
  return tabs.some((t) => t.to === tab) ? tab : '/'
}

/** Переход по вкладке. С главной шаг вперёд, чтобы «Назад» вернул на неё; между вкладками замена шага,
 * чтобы история не копила прыжки по панели. */
export function goTab(router: Router, current: string, to: string): void {
  if (current === to) return
  if (current === '/') router.go(to)
  else router.replace(to)
}
