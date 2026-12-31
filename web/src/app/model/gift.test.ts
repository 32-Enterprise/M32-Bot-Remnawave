import { describe, expect, it, vi } from 'vitest'
import { NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { GiftBuyResponse, MeResponse } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import { GiftFlow } from './gift.svelte'
import { testDeps } from './testDeps'

const me = golden<MeResponse>('me_with_sub')

function flow(giftBuy: (...a: unknown[]) => Promise<GiftBuyResponse>) {
  const { d } = testDeps({ giftBuy, gifts: vi.fn(async () => ({ gifts: [] })) }, me)
  return new GiftFlow(d, createLoader(() => d.ep.gifts()))
}

// Ключ повтора подарка по тарифу, сроку и цене: повтор того же подарка после «Нет связи» идёт с тем же ключом,
// другой выбор это новое действие с новым ключом.
describe('подарок: ключ повтора', () => {
  it('нет связи: повтор того же подарка с тем же ключом', async () => {
    const giftBuy = vi.fn(async (..._a: unknown[]) => Promise.reject(new NetworkError()))
    const f = flow(giftBuy)
    await f.pay(1, 30, 25000)
    await f.pay(1, 30, 25000)
    expect(f.failure).toBe('app.offline')
    expect(giftBuy.mock.calls[1]?.[3]).toBe(giftBuy.mock.calls[0]?.[3])
  })

  it.each([
    ['другой тариф', 2, 30, 25000],
    ['другой срок', 1, 90, 60000],
    ['та же пара по другой цене', 1, 30, 35000],
  ])('%s после «Нет связи» это новое действие с новым ключом', async (_name, id, days, price) => {
    const giftBuy = vi.fn(async (..._a: unknown[]) => golden<GiftBuyResponse>('gift_buy'))
    giftBuy.mockRejectedValueOnce(new NetworkError())
    const f = flow(giftBuy)
    await f.pay(1, 30, 25000)
    await f.pay(id, days, price)
    expect(giftBuy).toHaveBeenLastCalledWith(id, days, price, expect.any(String))
    expect(giftBuy.mock.calls[1]?.[3]).not.toBe(giftBuy.mock.calls[0]?.[3])
    expect(f.bought).toEqual(golden<GiftBuyResponse>('gift_buy'))
  })
})
