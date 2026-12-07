import { describe, expect, it } from 'vitest'
import type { AdminMe } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { can, groupOf, menuGroups, sections, visible } from './menu'

describe('меню по правам', () => {
  it('помощник с правами users и support видит только Абонентов', () => {
    const helper = golden<AdminMe>('admin_me_helper')
    expect(helper.perms).toEqual(['users', 'support'])
    expect(visible(helper).map((s) => s.title)).toEqual(['Абоненты'])
    expect(menuGroups(helper).map((g) => g.items.map((s) => s.id))).toEqual([['users']])
  })

  it('владелец видит все разделы', () => {
    const owner = golden<AdminMe>('admin_me_owner')
    expect(visible(owner)).toHaveLength(19)
    expect(visible(owner).map((s) => s.id)).toEqual(sections.map((s) => s.id))
  })

  it('раздел только владельца не открывается правом', () => {
    const me: AdminMe = { ...golden<AdminMe>('admin_me_helper'), tg_id: 5, owner: false, perms: ['users', 'grant', 'ban', 'promo', 'tariffs', 'broadcast', 'stats', 'support', 'owner'] }
    const ids = visible(me).map((s) => s.id)
    for (const id of ['bot', 'miniapp', 'design', 'palette', 'texts', 'gateways', 'notifications', 'team', 'audit', 'maintenance', 'migrate', 'settings']) {
      expect(ids).not.toContain(id)
    }
    expect(ids).toEqual(['overview', 'users', 'payments', 'tariffs', 'promos', 'campaigns', 'broadcasts'])
  })

  it('каждый раздел меню имеет экран', async () => {
    const { screens } = await import('./screens')
    for (const s of sections) expect(screens[s.id], s.id).toBeDefined()
    expect(Object.keys(screens).sort()).toEqual(sections.map((s) => s.id).sort())
  })
})

describe('группы меню', () => {
  it('порядок и состав групп как в design.md', () => {
    const owner = golden<AdminMe>('admin_me_owner')
    expect(menuGroups(owner).map((g) => g.items.map((s) => s.title))).toEqual([
      ['Сводка'],
      ['Абоненты', 'Платежи'],
      ['Тарифы', 'Промокоды', 'Кампании', 'Рассылки'],
      ['Бот', 'Mini App', 'Оформление', 'Палитра', 'Тексты'],
      ['Кассы'],
      ['Уведомления', 'Команда', 'Журнал', 'Техработы', 'Перенос', 'Настройки'],
    ])
  })

  it('у каждой группы значок цветом из палитры, у групп разные цвета', () => {
    const groups = menuGroups(golden<AdminMe>('admin_me_owner'))
    for (const g of groups) expect(['accent', 'ok', 'warn', 'link', 'hint']).toContain(g.tone)
    const titled = groups.filter((g) => g.title)
    expect(new Set(titled.map((g) => g.tone)).size).toBe(titled.length)
  })

  it('пустая группа не показывается, у раздела есть группа для шапки', () => {
    const me: AdminMe = { ...golden<AdminMe>('admin_me_helper'), perms: ['stats'] }
    expect(menuGroups(me).map((g) => g.items.map((s) => s.id))).toEqual([['overview'], ['payments'], ['campaigns']])
    expect(groupOf('tariffs')).toBe('Продажи')
    expect(groupOf('nope')).toBe('')
  })

  it('у каждого раздела своё имя и подпись', () => {
    expect(new Set(sections.map((s) => s.id)).size).toBe(sections.length)
    expect(new Set(sections.map((s) => s.title)).size).toBe(sections.length)
  })

  it('право на кнопку: владельцу всё, помощнику только свои, owner только владельцу', () => {
    const helper = golden<AdminMe>('admin_me_helper')
    const owner = golden<AdminMe>('admin_me_owner')
    expect([can(helper, 'support'), can(helper, 'grant'), can(helper, 'owner')]).toEqual([true, false, false])
    expect([can(owner, 'grant'), can(owner, 'owner')]).toEqual([true, true])
  })
})
