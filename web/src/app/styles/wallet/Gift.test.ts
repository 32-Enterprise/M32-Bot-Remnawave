import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { GiftBuyResponse, GiftClaimResponse, GiftsResponse, MeResponse, TariffsResponse } from '../../../lib/types.gen'
import Claim from './Claim.svelte'
import Gift from './Gift.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.buy_days': '{days} дней',
  'app.wallet_pick_sum': '{tariff} на {period}',
  'app.wallet_gift_pay': 'Подарить за {price}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.gift_line': '{tariff}, {days}',
}

const tariffs: TariffsResponse = {
  tariffs: [{ id: 1, name: 'Базовый', traffic_bytes: 0, devices: 2, periods: [{ days: 30, price: 19_900, per_month: 19_900, saving: 0 }, { days: 90, price: 54_900, per_month: 18_300, saving: 8 }] }],
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
  window.location.hash = ''
})

const tick = async () => {
  for (let i = 0; i < 3; i++) await new Promise((r) => setTimeout(r, 0))
  flushSync()
}

const me = (over: Partial<MeResponse> = {}): MeResponse => ({ ...golden<MeResponse>('me_with_sub'), balance: 100_000, ...over })

async function show(m: MeResponse, over: Record<string, unknown> = {}) {
  const ep = {
    giftTariffs: vi.fn(async () => tariffs),
    gifts: vi.fn(async () => golden<GiftsResponse>('gifts')),
    giftBuy: vi.fn(async () => golden<GiftBuyResponse>('gift_buy')),
    giftShow: vi.fn(async () => golden<GiftBuyResponse>('gift_buy')),
    giftCancel: vi.fn(async () => ({ refunded: 25_000 })),
    ...over,
  }
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Gift, { params: {} }, dict, f.extra)
  stop = r.unmount
  await tick()
  return { ...r, ep }
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: Element, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const dialog = () => document.querySelector('[role="dialog"]') as HTMLElement

describe('подарок «Кошелька»', () => {
  it('тариф и срок, «Подарить» спрашивает шторкой, после оплаты ссылка с QR-кодом и «Поделиться»', async () => {
    const { root, ep } = await show(me())
    button(root, '90 дней')?.click()
    flushSync()
    button(root, 'Подарить за 549 ₽')?.click()
    flushSync()
    expect(text(dialog())).toContain('Базовый на 90 дней')
    button(dialog(), 'app.gift_pay')?.click()
    await tick()
    expect(ep.giftBuy).toHaveBeenCalledWith(1, 90, 54_900, expect.any(String))
    expect(root.querySelector('svg.qr')).not.toBeNull()
    expect(text(root)).toContain('t.me/worker_bot?start=g_')
    expect(button(root, 'app.ref_share')).toBeDefined()
  })

  it('не хватает денег: шторка ведёт к пополнению на разницу', async () => {
    const { root, ep } = await show(me({ balance: 9_900 }))
    button(root, 'Подарить за 199 ₽')?.click()
    flushSync()
    button(dialog(), 'Пополнить на 100 ₽')?.click()
    expect(window.location.hash).toBe('#/topup/10000')
    expect(ep.giftBuy).not.toHaveBeenCalled()
  })

  it('свой незабранный подарок: шторка с показом ссылки и возвратом денег', async () => {
    const { root, ep } = await show(me())
    button(root, 'Месяц, 30')?.click()
    flushSync()
    button(dialog(), 'app.gift_return')?.click()
    await tick()
    expect(ep.giftCancel).toHaveBeenCalledWith(1)
    expect(text(root)).toContain('app.gift_returned')
  })

  it('возврат: пока он идёт, «Вернуть деньги» выключена и второго запроса нет; после него подарок вернулся', async () => {
    let done: (r: { refunded: number }) => void = () => {}
    const giftCancel = vi.fn(() => new Promise<{ refunded: number }>((r) => (done = r)))
    // Список отвечает один раз: тихое перечитывание после возврата не кончается, на экране то, что положил поток.
    const gifts = vi.fn().mockResolvedValueOnce(golden<GiftsResponse>('gifts')).mockReturnValue(new Promise(() => {}))
    const { root } = await show(me(), { giftCancel, gifts })
    button(root, 'Месяц, 30')?.click()
    flushSync()
    const back = button(dialog(), 'app.gift_return') as HTMLButtonElement
    back.click()
    flushSync()
    expect(back.disabled).toBe(true)
    back.click()
    expect(giftCancel).toHaveBeenCalledOnce()
    done({ refunded: 25_000 })
    await tick()
    expect(text(root)).toContain('app.gift_returned')
    expect(text(root)).toContain('app.gift_status_refunded')
    expect((button(root, 'Месяц, 30') as HTMLButtonElement).disabled).toBe(true)
  })

  it('«Себе» возвращает к тарифам, «У меня есть подарок» к получению', async () => {
    const { root } = await show(me())
    button(root, 'app.gift_claim_open')?.click()
    expect(window.location.hash).toBe('#/gift/claim')
    button(root, 'app.wallet_self')?.click()
    expect(window.location.hash).toBe('#/buy')
  })
})

describe('получение подарка «Кошелька»', () => {
  it('код без пробелов по краям, получен: строка с отметкой и «Подключить»', async () => {
    const giftClaim = vi.fn(async () => golden<GiftClaimResponse>('gift_claim'))
    const f = fakeApp(me(), { giftClaim } as never, { style: 'wallet' })
    await f.loader.reload()
    const r = render(Claim, {}, dict, f.extra)
    stop = r.unmount
    const input = r.root.querySelector('input') as HTMLInputElement
    input.value = '  CODE1 '
    input.dispatchEvent(new Event('input'))
    flushSync()
    ;(r.root.querySelector('button[type="submit"]') as HTMLButtonElement).click()
    await tick()
    expect(giftClaim).toHaveBeenCalledWith('CODE1')
    expect(text(r.root)).toContain('app.gift_claimed')
    button(r.root, 'app.home_connect')?.click()
    expect(window.location.hash).toBe('#/connect')
  })
})
