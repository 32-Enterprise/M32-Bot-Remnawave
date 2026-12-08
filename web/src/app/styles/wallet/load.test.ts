import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse } from '../../../lib/types.gen'
import { loadStyle } from '..'
import { SCREEN } from '.'
import Buy from './Buy.svelte'
import { loadedScreens, loadScreens, pick } from './load'
import Pay from './Pay.svelte'
import Promo from './Promo.svelte'
import { OWN } from './routes'
import Topup from './Topup.svelte'
import Trial from './Trial.svelte'
import WalletScreen from './WalletScreen.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

describe('свои экраны «Кошелька»', () => {
  it('реестр ведёт каждый свой маршрут на проводник', async () => {
    const s = await loadStyle('wallet')
    for (const p of OWN) expect(p in s.screens ? s.screens[p as keyof typeof s.screens] : s.buy, p).toBe(SCREEN)
  })

  it('кусок сборки грузится один раз, экран по адресу с параметрами', async () => {
    const a = loadScreens()
    expect(loadScreens()).toBe(a)
    const screens = await a
    expect(loadedScreens()).toBe(screens)
    expect(pick(screens, '/buy/2/90')).toEqual({ screen: Buy, params: { tariff: '2', days: '90' } })
    expect(pick(screens, '/topup/50000')).toEqual({ screen: Topup, params: { amount: '50000' } })
    expect(pick(screens, '/pay/7')).toEqual({ screen: Pay, params: { id: '7' } })
    expect(pick(screens, '/promo')).toEqual({ screen: Promo, params: {} })
    expect(pick(screens, '/trial/1/30')).toEqual({ screen: Trial, params: { tariff: '1', days: '30' } })
    expect(pick(screens, '/nope')).toBeNull()
  })

  it('проводник рисует свой экран по адресу', async () => {
    window.location.hash = '#/buy'
    await loadScreens()
    const f = fakeApp(golden<MeResponse>('me_no_sub'), { tariffs: vi.fn(async () => ({ tariffs: [] })) } as never, { style: 'wallet' })
    await f.loader.reload()
    const r = render(WalletScreen, {}, {}, f.extra)
    stop = r.unmount
    flushSync()
    expect(r.root.querySelector('.w-head h1')?.textContent).toBe('app.tab_tariffs')
  })
})
