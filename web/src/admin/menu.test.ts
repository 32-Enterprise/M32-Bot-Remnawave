import { describe, expect, it } from 'vitest'
import type { AdminMe } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { LEGACY, SETTINGS, SETUP, can, items, menuFor, place, route, routable, visible, type Route } from './menu'

const owner = golden<AdminMe>('admin_me_owner')
const helper = golden<AdminMe>('admin_me_helper')
const titles = (me: AdminMe) => menuFor(me).map((s) => [s.title, s.items.map((i) => i.title)])

describe('меню по задачам', () => {
  it('шесть разделов в порядке спеки, «Настройки» отдельно внизу', () => {
    expect(titles(owner)).toEqual([
      ['Сводка', ['Сводка']],
      ['Деньги', ['Платежи', 'Выводы', 'Кассы']],
      ['Абоненты', ['Абоненты']],
      ['Продажи и акции', ['Тарифы', 'Промокоды', 'Кампании', 'Рассылки']],
      ['Бот и оформление', ['Бренд', 'Профиль бота', 'Меню и кнопки', 'Тексты']],
      ['Система', ['Уведомления', 'Команда', 'Журнал', 'Техработы', 'Перенос']],
    ])
    expect(visible(owner).at(-1)).toBe(SETTINGS)
  })

  it('помощник с правом абонентов видит только Абонентов', () => {
    expect(helper.perms).toEqual(['users', 'support'])
    expect(titles(helper)).toEqual([['Абоненты', ['Абоненты']]])
    expect(visible(helper).map((i) => i.id)).toEqual(['users'])
  })

  it('право owner не открывает разделы владельца, пустой раздел не показывается', () => {
    const me: AdminMe = { ...helper, perms: ['users', 'grant', 'ban', 'promo', 'tariffs', 'broadcast', 'stats', 'support', 'owner'] }
    expect(titles(me)).toEqual([
      ['Сводка', ['Сводка']],
      ['Деньги', ['Платежи', 'Выводы']],
      ['Абоненты', ['Абоненты']],
      ['Продажи и акции', ['Тарифы', 'Промокоды', 'Кампании', 'Рассылки']],
    ])
  })

  it('«Бренд» вместо «Mini App» и «Цвет бренда»: только владельцу, с состоянием Mini App', () => {
    expect(items.find((i) => i.id === 'brand')).toEqual({ id: 'brand', path: 'look/brand', title: 'Бренд', perm: 'owner', state: 'miniapp' })
    expect(items.filter((i) => ['miniapp', 'palette'].includes(i.id) || ['Mini App', 'Цвет бренда'].includes(i.title))).toEqual([])
  })

  it('каждый экран меню есть в таблице экранов и наоборот', async () => {
    const { screens } = await import('./screens')
    expect(Object.keys(screens).sort()).toEqual(routable.map((i) => i.id).sort())
    expect(new Set(items.map((i) => i.path)).size).toBe(items.length)
    expect(new Set(items.map((i) => i.title)).size).toBe(items.length)
  })

  it('право на кнопку: владельцу всё, помощнику только свои, owner только владельцу', () => {
    expect([can(helper, 'support'), can(helper, 'grant'), can(helper, 'owner')]).toEqual([true, false, false])
    expect([can(owner, 'grant'), can(owner, 'owner')]).toEqual([true, true])
  })
})

describe('адреса', () => {
  const open = (r: Route) => ('item' in r ? `${r.item.id}|${r.arg}` : 'redirect' in r ? `-> ${r.redirect}` : 'none')

  it('закладки на палитру, Mini App и старый адрес look/miniapp открывают «Бренд»', () => {
    for (const hash of ['#/palette', '#/miniapp', '#/look/miniapp']) {
      const r = route(hash, owner)
      expect(r, hash).toEqual({ redirect: '#/look/brand' })
      const to = route((r as { redirect: string }).redirect, owner)
      expect('item' in to && to.item.title, hash).toBe('Бренд')
    }
    expect([place('miniapp'), place('palette')]).toEqual(['#/look/brand', '#/look/brand'])
  })

  it('каждый прежний адрес ведёт на тот же экран на новом месте', () => {
    const old = ['overview', 'users', 'payments', 'tariffs', 'promos', 'campaigns', 'broadcasts', 'design', 'texts']
    for (const id of [...old, 'gateways', 'notifications', 'team', 'audit', 'maintenance', 'migrate', 'settings']) {
      let r = route('#/' + id, owner)
      if ('redirect' in r) r = route(r.redirect, owner)
      expect('item' in r && r.item.id, id).toBe(id)
    }
    // Кроме экранов меню: «Бот» и экраны, собранные в «Бренд».
    expect(Object.keys(LEGACY).filter((k) => !items.some((i) => i.id === k))).toEqual(['bot', 'miniapp', 'palette', 'look/miniapp'])
  })

  it('экрана «Бот» нет: его адрес ведёт к опасным действиям «Настроек»', () => {
    expect(items.some((i) => i.id === 'bot')).toBe(false)
    expect(open(route('#/bot', owner))).toBe('-> #/settings/danger')
    expect(open(route('#/settings/danger', owner))).toBe('settings|danger')
  })

  it('остаток прежнего адреса переносится, новый адрес открывается как есть', () => {
    expect(open(route('#/payments/pending', owner))).toBe('-> #/money/payments/pending')
    expect(open(route('#/money/payments/pending', owner))).toBe('payments|pending')
    expect(open(route('#/users/7', owner))).toBe('users|7')
    expect(open(route('#/look/brand', owner))).toBe('brand|')
    expect(open(route('#/settings', owner))).toBe('settings|')
  })

  it('адрес раздела ведёт на его первый экран по правам, пустой и чужой на первый экран админа', () => {
    expect(open(route('#/money', owner))).toBe('-> #/money/payments')
    expect(open(route('#/system', owner))).toBe('-> #/system/notifications')
    expect(open(route('', owner))).toBe('-> #/overview')
    expect(open(route('#/nope/1', owner))).toBe('-> #/overview')
    expect(open(route('#/money/gateways', helper))).toBe('-> #/users')
    expect(open(route('#/', { ...helper, perms: [] }))).toBe('none')
  })

  it('первая настройка открывается по адресу только владельцу, в меню её нет', () => {
    expect(open(route('#/setup', owner))).toBe('setup|')
    expect(open(route('#/setup', helper))).toBe('-> #/users')
    expect(place('setup')).toBe('#/setup')
    expect(items).not.toContain(SETUP)
    expect(menuFor(owner).flatMap((s) => s.items)).not.toContain(SETUP)
    expect(visible(owner)).not.toContain(SETUP)
  })

  it('экран сигнала ядра по старому имени', () => {
    expect(place('payments', 'pending')).toBe('#/money/payments/pending')
    expect(place('gateways', 'pally')).toBe('#/money/gateways/pally')
    expect(place('notifications')).toBe('#/system/notifications')
    expect(place('users', '7')).toBe('#/users/7')
  })
})
