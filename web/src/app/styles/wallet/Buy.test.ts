import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { BuyResponse, MeResponse, QuoteResponse, TariffsResponse } from '../../../lib/types.gen'
import { loadStyle } from '..'
import { SCREEN } from '.'
import Buy from './Buy.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.buy_days': '{days|день|дня|дней}',
  'app.wallet_pick_sum': '{tariff} на {period}',
  'app.trial_pay': 'Оплатить {price}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.wallet_save': '−{n}%',
}

const tariffs: TariffsResponse = {
  tariffs: [
    { id: 1, name: 'Базовый', traffic_bytes: 0, devices: 2, periods: [{ days: 30, price: 19_900, per_month: 19_900, saving: 0 }, { days: 90, price: 54_900, per_month: 18_300, saving: 8 }] },
    { id: 2, name: 'Семейный', traffic_bytes: 0, devices: 5, periods: [{ days: 30, price: 34_900, per_month: 34_900, saving: 0 }, { days: 365, price: 329_000, per_month: 27_000, saving: 23 }] },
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

async function show(me: MeResponse, params: Record<string, string> = {}, over: Record<string, unknown> = {}) {
  const ep = {
    tariffs: vi.fn(async () => tariffs),
    quote: vi.fn(async () => golden<QuoteResponse>('quote_enough')),
    buy: vi.fn(async () => golden<BuyResponse>('buy')),
    ...over,
  }
  const f = fakeApp(me, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Buy, { params }, dict, f.extra)
  stop = r.unmount
  await tick()
  return { ...r, ep }
}

const me = (over: Partial<MeResponse> = {}) => ({ ...golden<MeResponse>('me_with_sub'), sub: null, ...over })
const button = (root: HTMLElement, text: string) => [...root.querySelectorAll('button')].find((b) => b.textContent?.replace(/\s+/g, ' ').trim().includes(text))
const checked = (root: HTMLElement) => [...root.querySelectorAll('[aria-checked="true"]')].map((b) => b.textContent?.replace(/\s+/g, ' ').trim())

describe('тарифы «Кошелька»', () => {
  it('выбор тарифа у вида свой: проводник по своим экранам', async () => {
    expect((await loadStyle('wallet')).buy).toBe(SCREEN)
  })

  it('без выбора: первый тариф и его короткий срок, выгода и итог внизу', async () => {
    const { root } = await show(me())
    expect(checked(root)[0]).toContain('Базовый')
    expect(checked(root)[1]).toContain('30 дней')
    expect(root.textContent).toContain('−8%')
    expect(root.querySelector('.w-mainbar')?.textContent).toContain('Базовый на 30 дней')
    expect(button(root, 'Оплатить 199 ₽')).toBeDefined()
    expect(root.textContent).toContain('app.wallet_all_unlimited')
  })

  it('тариф и срок из адреса; у нового тарифа нет выбранного срока: его короткий', async () => {
    const { root } = await show(me(), { tariff: '2', days: '365' })
    expect(checked(root)[1]).toContain('365 дней')
    button(root, 'Базовый')?.click()
    flushSync()
    expect(checked(root)[0]).toContain('Базовый')
    expect(checked(root)[1]).toContain('30 дней')
    button(root, '90 дней')?.click()
    flushSync()
    expect(button(root, 'Оплатить 549 ₽')).toBeDefined()
  })

  it('свой тариф отмечен и выбран сразу', async () => {
    const { root } = await show(me({ sub: { ...golden<MeResponse>('me_with_sub').sub!, tariff_id: 2 } }))
    expect(checked(root)[0]).toContain('Семейный')
    expect(checked(root)[0]).toContain('app.wallet_yours')
  })

  it('«Оплатить» открывает шторку с расчётом, оплата идёт покупкой по цене расчёта', async () => {
    const { root, ep } = await show(me(), { tariff: '1', days: '90' })
    button(root, 'Оплатить 549 ₽')?.click()
    await tick()
    expect(ep.quote).toHaveBeenCalledWith(1, 90)
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement
    expect(dialog.textContent).toContain('Базовый на 90 дней')
    expect(dialog.textContent).toContain('app.wallet_from_balance')
    const q = golden<QuoteResponse>('quote_enough')
    button(dialog, 'Оплатить')?.click()
    await tick()
    expect(ep.buy).toHaveBeenCalledWith(1, 90, q.price, expect.any(String))
    expect(window.location.hash).toBe('#/connect')
  })

  it('не хватает денег: недостача и пополнение на разницу', async () => {
    const { root } = await show(me(), {}, { quote: vi.fn(async () => golden<QuoteResponse>('quote_short')) })
    button(root, 'Оплатить')?.click()
    await tick()
    const dialog = document.querySelector('[role="dialog"]') as HTMLElement
    expect(dialog.textContent).toContain('app.wallet_balance_short')
    expect(button(dialog, 'Пополнить на')).toBeDefined()
    ;(dialog.querySelector('[aria-label="app.wallet_close"]') as HTMLElement).click()
    flushSync()
    expect(document.querySelector('[role="dialog"]')).toBeNull()
  })

  it('в подарок, промокод; выключенные разделы пропадают', async () => {
    const { root } = await show(me())
    button(root, 'app.wallet_promo_row')?.click()
    expect(window.location.hash).toBe('#/promo')
    button(root, 'app.wallet_as_gift')?.click()
    expect(window.location.hash).toBe('#/gift')
    stop?.()
    const off = await show(me({ features: ['app'] }))
    expect(off.root.textContent).not.toContain('app.wallet_as_gift')
    expect(off.root.textContent).not.toContain('app.wallet_promo_row')
    expect(off.root.textContent).not.toContain('app.home_balance')
  })
})
