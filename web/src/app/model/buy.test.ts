import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { BuyResponse, ErrorBody, MeResponse, QuoteResponse, TariffsResponse } from '../../lib/types.gen'
import { BuyFlow, cheapest, lowestPrice, missing, periodOf } from './buy.svelte'
import { testDeps } from './testDeps'

const quote = golden<QuoteResponse>('quote_enough')
const fail = (status: number, code: string, extra: Partial<ErrorBody> = {}) => new ApiError(status, { code, text: 'Отказ', ...extra } as ErrorBody)

function flow(ep: Record<string, unknown>) {
  const t = testDeps({ quote: vi.fn(async () => quote), ...ep } as never, golden<MeResponse>('me_no_sub'))
  return { ...t, buy: new BuyFlow(t.d) }
}

describe('покупка: суммы', () => {
  it('цена «от», срок по дням и недостача', () => {
    const tr = golden<TariffsResponse>('tariffs').tariffs[0]!
    expect(cheapest(tr)).toBe(Math.min(...tr.periods.map((p) => p.price)))
    expect(periodOf(tr, tr.periods[0]!.days)).toBe(tr.periods[0])
    expect(periodOf(tr, 999)).toBeUndefined()
    expect(missing(25000, 10000)).toBe(15000)
    expect(missing(25000, 40000)).toBe(0)
  })

  it('«Тарифы от»: самая низкая цена среди всех тарифов, без тарифов ничего', () => {
    const tr = golden<TariffsResponse>('tariffs').tariffs[0]!
    const cheap = { ...tr, id: 2, periods: [{ ...tr.periods[0]!, days: 7, price: 9900 }] }
    expect(lowestPrice([tr, cheap])).toBe(9900)
    expect(lowestPrice([tr])).toBe(25000)
    expect(lowestPrice([])).toBeNull()
  })
})

describe('покупка: расчёт и оплата', () => {
  it('расчёт: загрузка, готово, ошибка текстом с кодом', async () => {
    const { buy } = flow({})
    expect(buy.quote.view).toBe('loading')
    await buy.loadQuote(1, 30)
    expect(buy.quote).toEqual({ view: 'ready', q: quote })
    const bad = flow({ quote: vi.fn(async () => Promise.reject(fail(404, 'E1001'))) })
    await bad.buy.loadQuote(1, 30)
    expect(bad.buy.quote).toEqual({ view: 'error', text: 'Отказ (E1001)' })
  })

  it('хватает: покупка с ключом по цене расчёта, главная перечитана, подключение', async () => {
    const buyFn = vi.fn(async () => golden<BuyResponse>('buy'))
    const { buy, go, loader } = flow({ buy: buyFn })
    await buy.pay(1, 30) // без расчёта ничего не уходит
    expect(buyFn).not.toHaveBeenCalled()
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(buyFn).toHaveBeenCalledWith(1, 30, quote.price, expect.stringMatching(/^[A-Za-z0-9_-]{16,64}$/))
    expect(loader.refresh).toHaveBeenCalled()
    expect(go).toHaveBeenCalledWith('/connect')
    expect(buy.busy).toBe(false)
  })

  it('второе нажатие, пока идёт первая покупка, не покупает второй раз', async () => {
    let done: (v: BuyResponse) => void = () => {}
    const buyFn = vi.fn(() => new Promise<BuyResponse>((r) => (done = r)))
    const { buy } = flow({ buy: buyFn })
    await buy.loadQuote(1, 30)
    const first = buy.pay(1, 30)
    await buy.pay(1, 30)
    expect(buyFn).toHaveBeenCalledOnce()
    done(golden<BuyResponse>('buy'))
    await first
    expect(buy.busy).toBe(false)
  })

  it('смена тарифа встаёт в очередь: экран подписки', async () => {
    const { buy, go } = flow({ buy: vi.fn(async () => ({ ...golden<BuyResponse>('buy'), queued: true })) })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(go).toHaveBeenCalledWith('/sub')
  })

  it('не хватает: главная перечитана, затем пополнение на разницу', async () => {
    const e = golden<ErrorBody>('buy_need_money')
    const { buy, go, loader } = flow({ buy: vi.fn(async () => Promise.reject(new ApiError(402, e))) })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(go).toHaveBeenCalledWith(`/topup/${e.money?.missing}`)
    // Выбор запомнил сервер: экран пополнения берёт его из свежей главной для галки автоплатежа.
    expect(vi.mocked(loader.refresh).mock.invocationCallOrder[0]).toBeLessThan(go.mock.invocationCallOrder[0]!)
    expect(buy.failure).toBe('')
  })

  it('цена изменилась: текст отказа остаётся, расчёт новый', async () => {
    const quoteFn = vi.fn(async () => quote)
    const { buy, go } = flow({ quote: quoteFn, buy: vi.fn(async () => Promise.reject(fail(409, 'E3016'))) })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(quoteFn).toHaveBeenCalledTimes(2)
    expect(buy.failure).toBe('Отказ (E3016)')
    expect(buy.quote.view).toBe('ready')
    expect(go).not.toHaveBeenCalled()
  })

  it('нет связи: «нет связи», повтор с тем же ключом', async () => {
    const buyFn = vi.fn(async (..._a: unknown[]) => Promise.reject(new NetworkError()))
    const { buy } = flow({ buy: buyFn })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    await buy.pay(1, 30)
    expect(buy.failure).toBe('app.offline')
    expect(buyFn.mock.calls[0]?.[3]).toBe(buyFn.mock.calls[1]?.[3])
  })

  it('другой выбор после «Нет связи» это новое действие с новым ключом', async () => {
    const buyFn = vi.fn(async (..._a: unknown[]) => golden<BuyResponse>('buy'))
    buyFn.mockRejectedValueOnce(new NetworkError())
    const quoteFn = vi.fn(async (id: number) => ({ ...quote, price: id === 2 ? 50_000 : quote.price }))
    const { buy, go } = flow({ quote: quoteFn, buy: buyFn })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(buy.failure).toBe('app.offline')
    await buy.loadQuote(2, 365)
    await buy.pay(2, 365)
    expect(buyFn).toHaveBeenLastCalledWith(2, 365, 50_000, expect.any(String))
    expect(buyFn.mock.calls[1]?.[3]).not.toBe(buyFn.mock.calls[0]?.[3])
    expect(go).toHaveBeenCalledWith('/connect')
  })

  it('тот же тариф и срок по другой цене после «Нет связи» это новое действие с новым ключом', async () => {
    const buyFn = vi.fn(async (..._a: unknown[]) => Promise.reject(new NetworkError()))
    const quoteFn = vi.fn(async () => quote)
    const { buy } = flow({ quote: quoteFn, buy: buyFn })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    quoteFn.mockResolvedValue({ ...quote, price: quote.price + 10_000 })
    await buy.loadQuote(1, 30)
    await buy.pay(1, 30)
    expect(buyFn.mock.calls[1]?.[2]).toBe(quote.price + 10_000)
    expect(buyFn.mock.calls[1]?.[3]).not.toBe(buyFn.mock.calls[0]?.[3])
  })

  it('поздний расчёт прежнего выбора не перетирает расчёт нового: итог и оплата по новому тарифу', async () => {
    const answers: Record<number, (q: QuoteResponse) => void> = {}
    const lost: Record<number, (e: unknown) => void> = {}
    const quoteFn = vi.fn((id: number) => new Promise<QuoteResponse>((ok, no) => ((answers[id] = ok), (lost[id] = no))))
    const buyFn = vi.fn(async () => golden<BuyResponse>('buy'))
    const { buy } = flow({ quote: quoteFn, buy: buyFn })
    const old = buy.loadQuote(1, 30)
    const fresh = buy.loadQuote(2, 30)
    answers[2]!({ ...quote, price: 50_000 })
    await fresh
    answers[1]!({ ...quote, price: 30_000 })
    await old
    expect(buy.quote).toEqual({ view: 'ready', q: { ...quote, price: 50_000 } })
    await buy.pay(2, 30)
    expect(buyFn).toHaveBeenCalledWith(2, 30, 50_000, expect.any(String))
    // Поздний отказ прежнего расчёта тоже не затирает новый.
    const again = buy.loadQuote(1, 30)
    const last = buy.loadQuote(2, 30)
    answers[2]!({ ...quote, price: 50_000 })
    await last
    lost[1]!(fail(404, 'E1001'))
    await again
    expect(buy.quote).toEqual({ view: 'ready', q: { ...quote, price: 50_000 } })
  })
})
