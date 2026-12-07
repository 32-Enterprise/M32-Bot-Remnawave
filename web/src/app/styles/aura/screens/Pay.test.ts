import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { MeResponse, PaymentResponse } from '../../../../lib/types.gen'
import Pay from './Pay.svelte'

const dict = { 'app.pay_paid': 'Оплачено', 'app.pay_waiting': 'Ждём оплату', 'app.pay_expired': 'Счёт истёк', 'app.pay_again': 'Попробовать снова', 'app.pay_home': 'На главную', 'app.money': '{amount} ₽' }
const paid = golden<PaymentResponse>('payment_paid')
const pending: PaymentResponse = { ...paid, status: 'pending', paid_at: null }

let stop: (() => void) | undefined
beforeEach(() => vi.useFakeTimers())
afterEach(() => {
  stop?.()
  vi.useRealTimers()
  window.location.hash = ''
})

async function show(payments: (() => Promise<PaymentResponse>)[]) {
  const queue = [...payments]
  const payment = vi.fn(() => (queue.length > 1 ? queue.shift()! : queue[0]!)())
  window.location.hash = '#/pay/1'
  const f = fakeApp(golden<MeResponse>('me_with_sub'), { payment } as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Pay, { params: { id: '1' }, every: 3000 }, dict, f.extra)
  stop = r.unmount
  await vi.advanceTimersByTimeAsync(0)
  flushSync()
  return { ...r, payment }
}

const tick = async (ms: number) => {
  await vi.advanceTimersByTimeAsync(ms)
  flushSync()
}
const tone = (root: HTMLElement) => root.querySelector('.status')?.getAttribute('data-tone')

describe('статус платежа «Свет»', () => {
  it('ждём: бегущий свет на циферблате, потом оплачено с суммой и путь на главную', async () => {
    const { root } = await show([async () => pending, async () => paid])
    expect(root.textContent).toContain('Ждём оплату')
    expect(root.querySelector('.dial.loading')).not.toBeNull()
    await tick(3000)
    expect(tone(root)).toBe('ok')
    expect(root.textContent).toContain('Оплачено')
    expect(root.textContent).toContain('300 ₽')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'На главную')?.click()
    expect(window.location.hash).toBe('#/')
  })

  it('счёт истёк: тон ошибки и «Попробовать снова» на пополнение', async () => {
    const { root } = await show([async () => ({ ...pending, status: 'expired' })])
    expect(tone(root)).toBe('danger')
    expect(root.textContent).toContain('Счёт истёк')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Попробовать снова')?.click()
    expect(window.location.hash).toBe('#/topup')
  })
})
