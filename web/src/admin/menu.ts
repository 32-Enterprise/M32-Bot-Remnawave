import type { AdminMe } from '../lib/types.gen'

// Раздел меню и право, которое его открывает. 'owner' только владельцу. Сайт лишь прячет разделы:
// каждый адрес всё равно проверяет сервер.
export interface Section {
  id: string
  title: string
  perm: string
}

// Цвет значка группы в боковом меню: один из токенов палитры.
export type GroupTone = 'accent' | 'ok' | 'warn' | 'link' | 'hint'

export interface MenuGroup {
  title: string // подпись группы в меню, у первой группы пустая
  tone: GroupTone
  items: Section[]
}

// Группы бокового меню, порядок из design.md («Вид админки»).
const GROUPS: MenuGroup[] = [
  { title: '', tone: 'accent', items: [{ id: 'overview', title: 'Сводка', perm: 'stats' }] },
  {
    title: 'Абоненты',
    tone: 'accent',
    items: [
      { id: 'users', title: 'Абоненты', perm: 'users' },
      { id: 'payments', title: 'Платежи', perm: 'stats' },
    ],
  },
  {
    title: 'Продажи',
    tone: 'ok',
    items: [
      { id: 'tariffs', title: 'Тарифы', perm: 'tariffs' },
      { id: 'promos', title: 'Промокоды', perm: 'promo' },
      { id: 'campaigns', title: 'Кампании', perm: 'stats' },
      { id: 'broadcasts', title: 'Рассылки', perm: 'broadcast' },
    ],
  },
  {
    title: 'Бот и вид',
    tone: 'link',
    items: [
      { id: 'bot', title: 'Бот', perm: 'owner' },
      { id: 'miniapp', title: 'Mini App', perm: 'owner' },
      { id: 'design', title: 'Оформление', perm: 'owner' },
      { id: 'palette', title: 'Палитра', perm: 'owner' },
      { id: 'texts', title: 'Тексты', perm: 'owner' },
    ],
  },
  { title: 'Оплата', tone: 'warn', items: [{ id: 'gateways', title: 'Кассы', perm: 'owner' }] },
  {
    title: 'Система',
    tone: 'hint',
    items: [
      { id: 'notifications', title: 'Уведомления', perm: 'owner' },
      { id: 'team', title: 'Команда', perm: 'owner' },
      { id: 'audit', title: 'Журнал', perm: 'owner' },
      { id: 'maintenance', title: 'Техработы', perm: 'owner' },
      { id: 'migrate', title: 'Перенос', perm: 'owner' },
      { id: 'settings', title: 'Настройки', perm: 'owner' },
    ],
  },
]

export const sections: Section[] = GROUPS.flatMap((g) => g.items)

/** Есть ли у админа право: владельцу можно всё, 'owner' только владельцу. Сайт лишь прячет кнопки, проверяет сервер. */
export function can(me: AdminMe, perm: string): boolean {
  return me.owner || (perm !== 'owner' && me.perms.includes(perm))
}

function allowed(me: AdminMe, s: Section): boolean {
  return can(me, s.perm)
}

export function visible(me: AdminMe): Section[] {
  return sections.filter((s) => allowed(me, s))
}

/** Группы меню с разделами, которые видит админ. Группа без видимых разделов не показывается. */
export function menuGroups(me: AdminMe): MenuGroup[] {
  return GROUPS.map((g) => ({ ...g, items: g.items.filter((s) => allowed(me, s)) })).filter((g) => g.items.length > 0)
}

/** Подпись группы раздела для шапки страницы. */
export function groupOf(id: string): string {
  return GROUPS.find((g) => g.items.some((s) => s.id === id))?.title ?? ''
}
