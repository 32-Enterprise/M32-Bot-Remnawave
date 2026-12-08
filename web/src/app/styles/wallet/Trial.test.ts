import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, TariffsResponse } from '../../../lib/types.gen'
import Trial from './Trial.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.buy_days': '{days|день|дня|дней}',
  'app.trial_pay': 'Оплатить {price}',
  'app.trial_confirm': 'Пробный на {days}, затем {tariff}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
}

const tariffs: TariffsResponse = {
  tariffs: [
    { id: 1, name: 'Базовый', traffic_bytes: 0, devices: 2, periods: [{ days: 30, price: 19_900, per_month: 19_900, saving: 0 }, { days: 90, price: 54_900, per_month: 18_300, saving: 8 }] },
    { id: 2, name: 'Семейный', traffic_bytes: 0, devices: 5, periods: [{ days: 30, price: 34_900, per_month: 34_900, saving: 0 }] },
  ],
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const tick = async () => {
  for (let i = 0; i < 3; i++) await new Promise((r) => setTimeout(r, 0))
  flushSync()
}

const me = (over: Partial<MeResponse> = {}): MeResponse => ({
  ...golden<MeResponse>('me_no_sub'),
  balance: 50_000,
  paid_trial: { price: 9_900, days: 3, free_too: false },
  ...over,
})

async function show(m: MeResponse, params: Record<string, string> = {}, over: Record<string, unknown> = {}) {
  const ep = { tariffs: vi.fn(async () => tariffs), paidTrial: vi.fn(async () => ({ queued: false })), ...over }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Trial, { params }, dict, f.extra)
  stop = r.unmount
  await tick()
  return { ...r, ep }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: ParentNode, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const checked = (root: HTMLElement) => [...root.querySelectorAll('[aria-checked="true"]')].map((b) => text(b))

describe('платный пробный «Кошелька»', () => {
  it('нет предложения: подпись, тарифов нет', async () => {
    const { root } = await show(me({ paid_trial: null }))
    expect(text(root)).toContain('app.trial_unavailable')
    expect(root.querySelector('[role="radio"]')).toBeNull()
  })

  it('тариф после пробного и срок на одном экране, итог внизу', async () => {
    const { root } = await show(me(), { tariff: '1', days: '90' })
    expect(checked(root)[0]).toContain('Базовый')
    expect(checked(root)[1]).toContain('90 дней')
    expect(text(root.querySelector('.w-mainbar'))).toContain('Пробный на 3, затем Базовый')
    button(root, 'Семейный')?.click()
    flushSync()
    expect(checked(root)[1]).toContain('30 дней')
  })

  it('«Оплатить» открывает шторку, оплата с баланса ведёт к подключению', async () => {
    const { root, ep } = await show(me(), { tariff: '1', days: '90' })
    button(root, 'Оплатить 99 ₽')?.click()
    flushSync()
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement
    expect(text(dialog)).toContain('app.wallet_from_balance')
    expect(text(dialog)).toContain('app.trial_after')
    button(dialog, 'Оплатить 99 ₽')?.click()
    await tick()
    expect(ep.paidTrial).toHaveBeenCalledWith(1, 90, 9_900, expect.any(String))
    expect(window.location.hash).toBe('#/connect')
  })

  it('не хватает денег: недостача в шторке, оплата ведёт к пополнению на разницу', async () => {
    const e = golden<ErrorBody>('buy_need_money')
    const { root } = await show(me({ balance: 0 }), {}, { paidTrial: vi.fn(async () => Promise.reject(new ApiError(402, e))) })
    button(root, 'Оплатить 99 ₽')?.click()
    flushSync()
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement
    expect(text(dialog)).toContain('app.wallet_balance_short')
    button(dialog, 'Пополнить на 99 ₽')?.click()
    await tick()
    expect(window.location.hash).toBe(`#/topup/${e.money?.missing}`)
  })
})
