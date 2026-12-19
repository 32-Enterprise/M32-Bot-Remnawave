import type { AdminMe } from '../lib/types.gen'
import type { IconName } from './ui/icons'

// Меню админки по задачам владельца: шесть разделов, в разделе экраны, «Настройки» внизу отдельно.
// Сайт лишь прячет пункты без права: каждый адрес всё равно проверяет сервер.

/** Живое состояние пункта из /api/admin/menu: что показывать справа от названия. */
export type StateKey = 'pending' | 'withdrawals' | 'gateways' | 'active' | 'broadcast' | 'miniapp' | 'maintenance'

/** Экран в меню. id это ключ экрана в screens.ts, path это адрес без «#/». 'owner' только владельцу. */
export interface Item {
  id: string
  path: string
  title: string
  perm: string
  state?: StateKey
}

/** Раздел меню. У раздела из одного экрана его единственный пункт с тем же адресом, детей он не раскрывает. */
export interface Section {
  id: string
  title: string
  icon: IconName
  items: Item[]
  state?: StateKey // состояние на свёрнутом разделе
}

const item = (id: string, path: string, title: string, perm: string, state?: StateKey): Item => ({ id, path, title, perm, state })

const SECTIONS: Section[] = [
  { id: 'overview', title: 'Сводка', icon: 'pulse', items: [item('overview', 'overview', 'Сводка', 'stats')] },
  {
    id: 'money',
    title: 'Деньги',
    icon: 'rub',
    state: 'pending',
    items: [
      item('payments', 'money/payments', 'Платежи', 'stats', 'pending'),
      item('withdrawals', 'money/withdrawals', 'Выводы', 'grant', 'withdrawals'),
      item('gateways', 'money/gateways', 'Кассы', 'owner', 'gateways'),
    ],
  },
  { id: 'users', title: 'Абоненты', icon: 'users', items: [item('users', 'users', 'Абоненты', 'users', 'active')] },
  {
    id: 'sales',
    title: 'Продажи и акции',
    icon: 'tag',
    items: [
      item('tariffs', 'sales/tariffs', 'Тарифы', 'tariffs'),
      item('promos', 'sales/promos', 'Промокоды', 'promo'),
      item('campaigns', 'sales/campaigns', 'Кампании', 'stats'),
      item('broadcasts', 'sales/broadcasts', 'Рассылки', 'broadcast', 'broadcast'),
    ],
  },
  {
    id: 'look',
    title: 'Бот и оформление',
    icon: 'chat',
    items: [
      item('brand', 'look/brand', 'Бренд', 'owner', 'miniapp'),
      item('profile', 'look/profile', 'Профиль бота', 'owner'),
      item('design', 'look/design', 'Меню и кнопки', 'owner'),
      item('texts', 'look/texts', 'Тексты', 'owner'),
    ],
  },
  {
    id: 'system',
    title: 'Система',
    icon: 'server',
    items: [
      item('notifications', 'system/notifications', 'Уведомления', 'owner'),
      item('team', 'system/team', 'Команда', 'owner'),
      item('audit', 'system/audit', 'Журнал', 'owner'),
      item('maintenance', 'system/maintenance', 'Техработы', 'owner', 'maintenance'),
      item('migrate', 'system/migrate', 'Перенос', 'owner'),
    ],
  },
]

export const SETTINGS: Item = item('settings', 'settings', 'Настройки', 'owner')

/** Все экраны админки: разделы по порядку и «Настройки». */
export const items: Item[] = [...SECTIONS.flatMap((s) => s.items), SETTINGS]

/** Первая настройка: экран без пункта меню и без поиска. Его открывают плашка «Нужно внимание» и первый вход
 * владельца, по адресу #/setup. */
export const SETUP: Item = item('setup', 'setup', 'Первая настройка', 'owner')

/** Экраны, которые открываются по адресу: пункты меню и первая настройка. */
export const routable: Item[] = [...items, SETUP]

/** Прежние адреса #/<id> и экраны сигналов ядра: старое имя экрана и его новый адрес. Закладки и ссылки
 * из уведомлений бота открывают те же экраны на новых местах. Экрана «Бот» больше нет: поддержка и подключение
 * в «Настройках», токен и ссылка входа в их опасных действиях, туда и ведёт его адрес. «Mini App» и «Цвет
 * бренда» собраны в «Бренд»: туда ведут их имена и прежний адрес look/miniapp. */
export const LEGACY: Record<string, string> = {
  ...Object.fromEntries(items.map((i) => [i.id, i.path])),
  bot: 'settings/danger',
  miniapp: 'look/brand',
  palette: 'look/brand',
  'look/miniapp': 'look/brand',
}

/** Есть ли у админа право: владельцу можно всё, 'owner' только владельцу. Сайт лишь прячет кнопки, проверяет сервер. */
export function can(me: AdminMe, perm: string): boolean {
  return me.owner || (perm !== 'owner' && me.perms.includes(perm))
}

/** Разделы, которые видит админ: пункты без права убраны, раздел без пунктов не показывается. */
export function menuFor(me: AdminMe): Section[] {
  return SECTIONS.map((s) => ({ ...s, items: s.items.filter((i) => can(me, i.perm)) })).filter((s) => s.items.length > 0)
}

/** Экраны, которые видит админ, в порядке меню, «Настройки» последними. */
export function visible(me: AdminMe): Item[] {
  return items.filter((i) => can(me, i.perm))
}

/** Раздел из одного экрана с тем же адресом (Сводка, Абоненты): открывается сразу, детей не раскрывает. */
export function isSingle(s: Section): boolean {
  return s.items.length === 1 && s.items[0]!.path === s.id
}

/** Раздел пункта. У «Настроек» раздела нет. */
export function sectionOf(it: Item): Section | undefined {
  return SECTIONS.find((s) => s.items.some((x) => x.id === it.id))
}

/** Новый адрес экрана по старому имени или имени экрана сигнала, с остатком адреса: place('payments', 'pending'). */
export function place(id: string, arg = ''): string {
  const path = LEGACY[id] ?? id
  return '#/' + (arg ? `${path}/${arg}` : path)
}

/** Части адреса без «#/»: '#/money/payments/7' это ['money', 'payments', '7']. */
export function partsOf(hash: string): string[] {
  return hash.replace(/^#\/?/, '').split('?')[0]!.split('/').filter(Boolean)
}

export type Route = { item: Item; arg: string } | { redirect: string } | { none: true }

/** Что открыть по адресу. Старый адрес и адрес раздела переводятся на новое место (redirect, страница заменяет
 * адрес без нового шага истории); экран без права и неизвестный адрес ведут на первый экран админа. */
export function route(hash: string, me: AdminMe): Route {
  const parts = partsOf(hash)
  const allowed = visible(me)
  const first = allowed[0]
  const home: Route = first ? { redirect: '#/' + first.path } : { none: true }
  const head = parts[0]
  if (!head) return home
  const two = parts.slice(0, 2).join('/')
  const moved = LEGACY[two]
  if (two !== head && moved && moved !== two) return { redirect: place(two, parts.slice(2).join('/')) }
  const old = LEGACY[head]
  if (old && old !== head) return { redirect: place(head, parts.slice(1).join('/')) }
  const found = routable.find((i) => {
    const p = i.path.split('/')
    return p.every((x, n) => parts[n] === x)
  })
  if (found) {
    if (!can(me, found.perm)) return home
    return { item: found, arg: parts.slice(found.path.split('/').length).join('/') }
  }
  const section = SECTIONS.find((s) => s.id === head)
  const inSection = section?.items.find((i) => can(me, i.perm))
  return inSection ? { redirect: '#/' + inSection.path } : home
}
