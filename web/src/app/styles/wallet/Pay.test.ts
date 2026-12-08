import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, PaymentResponse } from '../../../lib/types.gen'
import Pay from './Pay.svelte'

const dict = { 'app.money': '{amount} ₽', 'app.wallet_on_balance': 'На балансе {amount}' }
const paid = golden<PaymentResponse>('payment_paid')
const pending: PaymentResponse = { ...paid, status: 'pending', paid_at: null }

let stop: (() => void) | undefined
beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  stop?.()
  vi.useRealTimers()
  window.location.hash = ''
})

async function show(payments: (() => Promise<PaymentResponse>)[], me: MeResponse = golden<MeResponse>('me_with_sub')) {
  window.location.hash = '#/pay/1'
  const queue = [...payments]
  const payment = vi.fn(() => (queue.length > 1 ? queue.shift()! : queue[0]!)())
  const f = fakeApp(me, { payment } as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Pay, { params: { id: '1' }, every: 3000, limit: 60_000 }, dict, f.extra)
  stop = r.unmount
  await vi.advanceTimersByTimeAsync(0)
  flushSync()
  return { ...r, payment }
}

const tick = async (ms: number) => {
  await vi.advanceTimersByTimeAsync(ms)
  flushSync()
}
const button = (root: HTMLElement, text: string) => [...root.querySelectorAll('button')].find((b) => b.textContent?.includes(text))

describe('статус платежа «Кошелька»', () => {
  it('ждём: знак с бегущей дугой и сумма, опрос идёт', async () => {
    const { root, payment } = await show([async () => pending])
    expect(root.querySelector('.mark.wait .ring')).not.toBeNull()
    expect(root.textContent).toContain('app.pay_waiting')
    expect(root.querySelector('.price')?.textContent).toContain('300 ₽')
    await tick(3000)
    expect(payment).toHaveBeenCalledTimes(2)
  })

  it('уход с экрана останавливает опрос', async () => {
    const { payment } = await show([async () => pending])
    stop?.()
    stop = undefined
    await tick(30_000)
    expect(payment).toHaveBeenCalledOnce()
  })

  it('оплачен: отметка, баланс и «На главную»', async () => {
    const { root } = await show([async () => pending, async () => paid])
    await tick(3000)
    expect(root.querySelector('.mark.paid')).not.toBeNull()
    expect(root.textContent).toContain('app.pay_paid')
    expect(root.textContent).toContain('На балансе')
    button(root, 'app.pay_home')?.click()
    expect(window.location.hash).toBe('#/')
  })

  it('без раздела баланса после оплаты нет строки баланса', async () => {
    const { root } = await show([async () => paid], { ...golden<MeResponse>('me_with_sub'), features: ['app'] })
    expect(root.textContent).not.toContain('На балансе')
  })

  it('не прошёл: «Попробовать снова» ведёт к пополнению', async () => {
    const { root } = await show([async () => ({ ...pending, status: 'failed' })])
    expect(root.querySelector('.mark.lost')).not.toBeNull()
    expect(root.textContent).toContain('app.pay_failed')
    button(root, 'app.pay_again')?.click()
    expect(window.location.hash).toBe('#/topup')
  })

  it('не дождались: пояснение и поддержка', async () => {
    const { root } = await show([async () => pending])
    await tick(63_000)
    expect(root.querySelector('.mark.late')).not.toBeNull()
    expect(root.textContent).toContain('app.wallet_pay_late')
    expect(button(root, 'app.tile_support')).toBeDefined()
  })

  it('отказ сервера: текст с кодом, без суммы', async () => {
    const e = golden<ErrorBody>('error_not_found')
    const { root } = await show([() => Promise.reject(new ApiError(404, e))])
    expect(root.querySelector('[role=alert]')?.textContent).toContain('E1001')
    expect(root.querySelector('.price')).toBeNull()
  })
})
