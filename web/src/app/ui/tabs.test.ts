import { afterEach, describe, expect, it, vi } from 'vitest'
import { fakeApp, flushSync, render } from '../../lib/testing/mountTexts'
import { golden } from '../../lib/testing/golden'
import type { MeResponse } from '../../lib/types.gen'
import Routes from '../Routes.svelte'
import { loadStyle, STYLE_NAMES } from '../styles'
import { TABS as auraTabs } from '../styles/aura/tabs'
import { TABS as cardTabs } from '../styles/card/tabs'
import { TABS as walletTabs } from '../styles/wallet/tabs'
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
    const tabs = cardTabs
    for (const path of ['/buy', '/buy/2/30', '/trial', '/pay/7']) expect(tabOf(path, tabs), path).toBe('/')
    expect(tabOf('/devices', tabs)).toBe('/devices')
    expect(tabOf('/history', tabs)).toBe('/more')
    expect(tabOf('/buy', walletTabs)).toBe('/buy')
  })

  it('раздел устройств выключен: вкладки нет', () => {
    expect(visibleTabs(['app']).map((t) => t.to)).toEqual(['/', '/buy', '/more'])
    expect(visibleTabs(['devices']).map((t) => t.to)).toEqual(['/', '/buy', '/devices', '/more'])
    expect(visibleTabs(['app'], auraTabs).map((t) => t.to)).toEqual(['/', '/more'])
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
    const r = render(Routes, { view: await loadStyle(style) }, dict, f.extra)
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
