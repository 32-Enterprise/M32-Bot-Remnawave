import type { AdminSetting } from '../lib/types.gen'
import { settingView, type SettingView } from './configView'

// Экраны, у которых свои настройки (settings.Screen*): в «Настройках» таких ключей нет, есть ссылка на экран.
export const SCREENS: Record<string, { title: string; href: string }> = {
  bot: { title: 'Бот', href: '#/bot' },
  miniapp: { title: 'Mini App', href: '#/miniapp' },
  design: { title: 'Оформление', href: '#/design' },
  brand: { title: 'Палитра', href: '#/palette' },
  gateways: { title: 'Кассы', href: '#/gateways' },
  notify: { title: 'Уведомления', href: '#/notifications' },
  maintenance: { title: 'Техработы', href: '#/maintenance' },
}

// Подписи групп реестра в порядке показа. Группа без подписи показывается своим именем в конце.
const GROUPS: [string, string][] = [
  ['bot', 'Бот'],
  ['trial', 'Пробный период и промокоды'],
  ['pay', 'Оплата'],
  ['recurring', 'Автоплатёж'],
  ['grace', 'Мягкий доступ'],
  ['referral', 'Приглашения'],
  ['gifts', 'Подарки'],
  ['features', 'Разделы'],
  ['notify', 'Уведомления'],
  ['brand', 'Палитра'],
  ['texts', 'Тексты и язык'],
  ['legal', 'Документы'],
  ['mail', 'Почта'],
  ['panel', 'Панель'],
  ['http', 'Сеть и доступ'],
  ['backup', 'Бэкапы'],
  ['internal', 'Служебные'],
]
const groupTitles = new Map(GROUPS)
const groupOrder = new Map(GROUPS.map(([id], i) => [id, i]))

export function groupTitle(id: string): string {
  return groupTitles.get(id) ?? id
}

export interface SettingGroup {
  id: string
  title: string
  rows: SettingView[]
}

export interface Elsewhere {
  screen: string
  title: string
  href: string
  count: number // сколько ключей экрана подошло под поиск
  keys: string[] // ключи под поиском, пусто без поиска
}

function matches(s: AdminSetting, q: string): boolean {
  return !q || s.key.toLowerCase().includes(q) || s.desc.toLowerCase().includes(q)
}

/**
 * Экран «Настройки»: ключи без своего экрана группами с подписями, поиск по ключу и описанию.
 * Ключи своих экранов не показываются, вместо них ссылки «настраивается в разделе …».
 */
export function settingsScreen(items: AdminSetting[], query = ''): { groups: SettingGroup[]; elsewhere: Elsewhere[] } {
  const q = query.trim().toLowerCase()
  const groups = new Map<string, SettingGroup>()
  const other = new Map<string, Elsewhere>()
  for (const s of items) {
    if (!matches(s, q)) continue
    const screen = s.screen ? SCREENS[s.screen] : undefined
    if (screen) {
      const e = other.get(s.screen) ?? { screen: s.screen, ...screen, count: 0, keys: [] }
      e.count++
      if (q) e.keys.push(s.key)
      other.set(s.screen, e)
      continue
    }
    const g = groups.get(s.group) ?? { id: s.group, title: groupTitle(s.group), rows: [] }
    g.rows.push(settingView(s))
    groups.set(s.group, g)
  }
  const order = (id: string) => groupOrder.get(id) ?? GROUPS.length
  const screenOrder = Object.keys(SCREENS)
  return {
    groups: [...groups.values()].sort((a, b) => order(a.id) - order(b.id) || a.id.localeCompare(b.id)),
    elsewhere: [...other.values()].sort((a, b) => screenOrder.indexOf(a.screen) - screenOrder.indexOf(b.screen)),
  }
}
