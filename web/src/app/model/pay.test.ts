import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { ErrorBody, PaymentResponse } from '../../lib/types.gen'
import { paymentLost, PaymentWatch } from './pay.svelte'
import { testDeps } from './testDeps'

const paid = golden<PaymentResponse>('payment_paid')
const pending = { ...paid, status: 'pending', paid_at: null }

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

function watch(payment: (id: number) => Promise<PaymentResponse>, limit = 60_000) {
  const { d, loader } = testDeps({ payment: vi.fn(payment) })
  const w = new PaymentWatch(d)
  return { w, start: () => w.start(7, 3000, limit), loader, payment: d.ep.payment as ReturnType<typeof vi.fn> }
}

describe('статус платежа', () => {
  it('ждёт раз в 3 секунды, оплачен: главная перечитана, опрос кончился', async () => {
    let n = 0
    const { w, start, loader, payment } = watch(async () => (++n < 3 ? pending : paid))
    start()
    await vi.advanceTimersByTimeAsync(0)
    expect(w.payment?.status).toBe('pending')
    await vi.advanceTimersByTimeAsync(6000)
    expect(w.payment?.status).toBe('paid')
    expect(loader.refresh).toHaveBeenCalledOnce()
    await vi.advanceTimersByTimeAsync(9000)
    expect(payment).toHaveBeenCalledTimes(3)
    expect(payment).toHaveBeenCalledWith(7)
  })

  it('нет связи: опрос идёт дальше; отказ сервера: текст и конец без повторов', async () => {
    let n = 0
    const { w, start, payment } = watch(async () => {
      if (++n === 1) throw new NetworkError()
      throw new ApiError(404, { code: 'E1001', text: 'Не найден' } as ErrorBody)
    })
    start()
    await vi.advanceTimersByTimeAsync(0)
    expect(w.offline).toBe(true)
    await vi.advanceTimersByTimeAsync(3000)
    expect(w.failure).toBe('Не найден (E1001)')
    await vi.advanceTimersByTimeAsync(30_000)
    expect(payment).toHaveBeenCalledTimes(2)
  })

  it('предел ожидания: перестаёт ждать; stop останавливает опрос', async () => {
    const { w, start, payment } = watch(async () => pending, 5000)
    start()
    await vi.advanceTimersByTimeAsync(9000)
    expect(w.gaveUp).toBe('app.pay_gave_up')
    const s = watch(async () => pending)
    s.start()
    await vi.advanceTimersByTimeAsync(0)
    s.w.stop()
    await vi.advanceTimersByTimeAsync(30_000)
    expect(s.payment).toHaveBeenCalledOnce()
    expect(payment.mock.calls.length).toBeGreaterThan(1)
  })

  it('платёж на проверке: опрос кончился, текст о проверке, это не отказ', async () => {
    const { w, start, payment } = watch(async () => ({ ...pending, status: 'review' }))
    start()
    await vi.advanceTimersByTimeAsync(30_000)
    expect(payment).toHaveBeenCalledOnce()
    expect(w.gaveUp).toBe('app.pay_review')
    expect(paymentLost(w.payment)).toBe(false)
  })

  it('неудачные статусы', () => {
    for (const status of ['expired', 'failed', 'refunded']) expect(paymentLost({ ...paid, status })).toBe(true)
    expect(paymentLost(paid)).toBe(false)
    expect(paymentLost(null)).toBe(false)
  })
})
