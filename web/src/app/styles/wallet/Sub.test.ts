import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ConnectResponse, MeResponse } from '../../../lib/types.gen'
import Sub from './Sub.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.sub_add_traffic': '+{gb} ГБ',
  'app.wallet_addon_q': '{what} за {price}?',
  'app.trial_pay': 'Оплатить {price}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
  window.location.hash = ''
})

const tick = () => new Promise((res) => setTimeout(res, 0))

async function show(m: MeResponse, over: Record<string, unknown> = {}) {
  const ep = {
    connect: vi.fn(async () => golden<ConnectResponse>('connect')),
    autorenew: vi.fn(async () => m.sub),
    revokeLink: vi.fn(async () => golden<ConnectResponse>('connect')),
    cancelPlan: vi.fn(async () => m.sub),
    buyTraffic: vi.fn(async () => m.sub),
    buyDevice: vi.fn(async () => m.sub),
    ...over,
  }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Sub, {}, dict, f.extra)
  stop = r.unmount
  await tick()
  flushSync()
  return { ...r, ep }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: Element, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const dialog = () => document.querySelector('[role="dialog"]') as HTMLElement

describe('подписка «Кошелька»', () => {
  it('тариф, срок и места строками, кнопки к подключению и продлению', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(text(root)).toContain('Месяц')
    expect(text(root)).toContain('app.sub_until')
    button(root, 'app.home_connect')?.click()
    expect(window.location.hash).toBe('#/connect')
    button(root, 'app.home_renew')?.click()
    expect(window.location.hash).toBe('#/buy')
  })

  it('автопродление переключателем', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_with_sub'))
    const sw = root.querySelector('[role="switch"]') as HTMLButtonElement
    expect(sw.getAttribute('aria-checked')).toBe('false')
    sw.click()
    await tick()
    expect(ep.autorenew).toHaveBeenCalledWith(true)
  })

  it('новая ссылка только после шторки, адрес перечитывается', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_with_sub'))
    expect(text(root)).toContain('sub.test/ref-1/0')
    button(root, 'app.sub_revoke')?.click()
    flushSync()
    expect(ep.revokeLink).not.toHaveBeenCalled()
    button(dialog(), 'app.wallet_revoke')?.click()
    await tick()
    await tick()
    expect(ep.revokeLink).toHaveBeenCalled()
    expect(ep.connect).toHaveBeenCalledTimes(2)
  })

  it('отмена ждущей смены тарифа через шторку', async () => {
    const { root, ep } = await show(golden<MeResponse>('me_plan_queued'))
    button(root, 'app.sub_cancel')?.click()
    flushSync()
    expect(text(dialog())).toContain('app.wallet_cancel_q')
    button(dialog(), 'app.sub_cancel')?.click()
    await tick()
    expect(ep.cancelPlan).toHaveBeenCalledWith(expect.any(String))
  })

  it('докупка спрашивает шторкой, при недостаче пополнение на разницу', async () => {
    const short = vi.fn(async () => {
      throw new ApiError(402, { code: 'E2001', text: 'Не хватает денег', money: { price: 15000, balance: 5000, missing: 10000 } })
    })
    const { root, ep } = await show(golden<MeResponse>('me_addons'), { buyTraffic: short })
    button(root, '+10 ГБ')?.click()
    flushSync()
    expect(text(dialog())).toContain('+10 ГБ за 150 ₽?')
    button(dialog(), 'Оплатить 150 ₽')?.click()
    await tick()
    flushSync()
    expect(ep.buyTraffic).toHaveBeenCalledWith(10, 15000, expect.any(String))
    button(dialog(), 'Пополнить на 100 ₽')?.click()
    expect(window.location.hash).toBe('#/topup/10000')
  })

  it('кончившаяся подписка без ссылки; без подписки ведёт к покупке', async () => {
    const ended = golden<MeResponse>('me_with_sub')
    const r = await show({ ...ended, sub: { ...ended.sub!, state: 'expired' } })
    expect(r.ep.connect).not.toHaveBeenCalled()
    expect(button(r.root, 'app.sub_revoke')).toBeUndefined()
    stop?.()
    const none = await show(golden<MeResponse>('me_no_sub'))
    button(none.root, 'app.home_buy')?.click()
    expect(window.location.hash).toBe('#/buy')
  })
})
