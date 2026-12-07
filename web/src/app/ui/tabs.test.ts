import { afterEach, describe, expect, it, vi } from 'vitest'
import { fakeApp, flushSync, render } from '../../lib/testing/mountTexts'
import { golden } from '../../lib/testing/golden'
import type { MeResponse } from '../../lib/types.gen'
import More from '../More.svelte'
import Routes from '../Routes.svelte'
import { STYLE_NAMES, styleOf } from '../styles'
import { goTab, tabOf, visibleTabs } from './tabs'

const dict = {
  'app.tab_home': 'Главная',
  'app.tab_tariffs': 'Тарифы',
  'app.tab_devices': 'Устройства',
  'app.tab_more': 'Ещё',
  'app.tile_support': 'Поддержка',
  'app.home_balance': 'Баланс',
  'app.money': '{amount} ₽',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

describe('вкладки', () => {
  it('экран относится к своей вкладке', () => {
    const cases: [string, string][] = [
      ['/', '/'],
      ['/connect', '/'],
      ['/buy', '/buy'],
      ['/buy/2/30', '/buy'],
      ['/trial', '/buy'],
      ['/pay/7', '/buy'],
      ['/devices', '/devices'],
      ['/more', '/more'],
      ['/sub', '/more'],
      ['/history', '/more'],
      ['/topup/500', '/more'],
    ]
    for (const [path, tab] of cases) expect(tabOf(path), path).toBe(tab)
  })

  it('без вкладки тарифов в виде покупка и оплата относятся к главной', () => {
    const tabs = styleOf('card').tabs
    for (const path of ['/buy', '/buy/2/30', '/trial', '/pay/7']) expect(tabOf(path, tabs), path).toBe('/')
    expect(tabOf('/devices', tabs)).toBe('/devices')
    expect(tabOf('/history', tabs)).toBe('/more')
    expect(tabOf('/buy', styleOf('wallet').tabs)).toBe('/buy')
  })

  it('раздел устройств выключен: вкладки нет', () => {
    expect(visibleTabs(['app']).map((t) => t.to)).toEqual(['/', '/buy', '/more'])
    expect(visibleTabs(['devices']).map((t) => t.to)).toEqual(['/', '/buy', '/devices', '/more'])
    expect(visibleTabs(['app'], styleOf('aura').tabs).map((t) => t.to)).toEqual(['/', '/more'])
  })

  it('с главной шаг вперёд, между вкладками замена шага, на свою вкладку ничего', () => {
    const router = { go: vi.fn(), replace: vi.fn() } as never as Parameters<typeof goTab>[0]
    goTab(router, '/', '/buy')
    expect(router.go).toHaveBeenCalledWith('/buy')
    goTab(router, '/buy', '/devices')
    expect(router.replace).toHaveBeenCalledWith('/devices')
    goTab(router, '/devices', '/devices')
    expect(router.go).toHaveBeenCalledTimes(1)
    expect(router.replace).toHaveBeenCalledTimes(1)
  })

  async function routes(style: (typeof STYLE_NAMES)[number]) {
    const f = fakeApp(golden<MeResponse>('me_with_sub'), {}, { style })
    await f.loader.reload()
    const r = render(Routes, {}, dict, f.extra)
    stop = r.unmount
    return r
  }
  const labels = (root: HTMLElement) => [...root.querySelectorAll('.tabbar button')].map((b) => b.textContent?.trim())

  it('панель под экраном: вкладки своего вида', async () => {
    const want = {
      card: ['Главная', 'Устройства', 'Ещё'],
      wallet: ['Главная', 'Тарифы', 'Устройства', 'Ещё'],
      aura: ['Главная', 'Устройства', 'Ещё'],
    }
    for (const style of STYLE_NAMES) {
      const r = await routes(style)
      expect(labels(r.root), style).toEqual(want[style])
      expect(r.root.querySelector('.home'), style).not.toBeNull()
      r.unmount()
      stop = undefined
    }
  })

  it('панель под экраном: активная вкладка отмечена, переход по нажатию', async () => {
    const r = await routes('wallet')
    const tabs = [...r.root.querySelectorAll('.tabbar button')]
    expect(r.root.querySelector('[aria-current=page]')?.textContent?.trim()).toBe('Главная')
    ;(tabs[3] as HTMLButtonElement).click()
    flushSync()
    expect(window.location.hash).toBe('#/more')
    await vi.waitFor(() => expect(r.root.querySelector('[aria-current=page]')?.textContent?.trim()).toBe('Ещё'))
  })
})

describe('«Ещё»', () => {
  async function show(me: MeResponse) {
    const f = fakeApp(me)
    await f.loader.reload()
    const r = render(More, {}, dict, f.extra)
    stop = r.unmount
    return r
  }
  const labels = (root: HTMLElement) => [...root.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '')

  it('все разделы и баланс, строка ведёт на свой экран', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    const b = labels(root)
    for (const key of ['app.tile_sub', 'app.tile_history', 'app.tile_promo', 'app.tile_gift', 'app.tile_ref', 'app.tile_link', 'Поддержка']) {
      expect(b).toContain(key)
    }
    expect(root.querySelector('.wallet')?.textContent).toContain('750 ₽')
    ;[...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === 'app.tile_promo')?.click()
    flushSync()
    expect(window.location.hash).toBe('#/promo')
  })

  it('выключенные разделы не видны', async () => {
    const { root } = await show({ ...golden<MeResponse>('me_with_sub'), features: ['app'] })
    const b = labels(root)
    for (const key of ['app.tile_history', 'app.tile_promo', 'app.tile_gift', 'app.tile_ref', 'Поддержка']) {
      expect(b).not.toContain(key)
    }
    expect(b).toContain('app.tile_sub')
    expect(b).toContain('app.tile_link')
    expect(root.querySelector('.wallet')).toBeNull()
  })
})
