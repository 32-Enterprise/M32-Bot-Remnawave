import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import type { TgWebApp } from '../../lib/telegram'
import { golden } from '../../lib/testing/golden'
import type { ErrorBody, MeResponse, TopupResponse } from '../../lib/types.gen'
import { testDeps } from './testDeps'
import { autopayChoice, MAX_RUB, ownAmount, TopupFlow, visibleGateways } from './topup.svelte'

const me = golden<MeResponse>('me_no_sub')

describe('пополнение: сумма и кассы', () => {
  it('своя сумма: целые рубли до предела, иначе 0', () => {
    expect(ownAmount('500')).toBe(50000)
    expect(ownAmount(' 500 ')).toBe(50000) // пробелы по краям не мешают
    expect(ownAmount(String(MAX_RUB))).toBe(MAX_RUB * 100)
    for (const bad of ['', '0', '-5', '1.5', '1e3', '0500', 'abc', String(MAX_RUB + 1)]) expect(ownAmount(bad), bad).toBe(0)
  })

  it('Stars только в Telegram', () => {
    const m = { ...me, gateways: [{ name: 'stars', title: 'Stars' }, { name: 'fake', title: 'Касса' }] }
    expect(visibleGateways(m, false).map((g) => g.name)).toEqual(['fake'])
    expect(visibleGateways(m, true).map((g) => g.name)).toEqual(['stars', 'fake'])
  })

  it('автоплатёж предлагается с выбором тарифа и кассами автоплатежа', () => {
    const choice = { tariff_id: 1, days: 30, trial: false }
    const rec = (enabled: boolean, gateways: string[]) => ({ ...me, recurring: { ...me.recurring, enabled, gateways, pending: choice } })
    expect(autopayChoice(rec(true, ['fake']))).toEqual(choice)
    expect(autopayChoice(rec(false, ['fake']))).toBeNull()
    expect(autopayChoice(rec(true, []))).toBeNull()
    expect(autopayChoice(null)).toBeNull()
  })
})

describe('пополнение: счёт', () => {
  it('ссылка кассы: статус платежа; реквизиты: на экране; без ссылки: статус', async () => {
    const link = golden<TopupResponse>('topup_link')
    const a = testDeps({ topup: vi.fn(async () => link) }, me)
    const win = { open: () => null } as unknown as Window
    await new TopupFlow({ ...a.d, win }).create('fake', 50000, null)
    expect(a.go).toHaveBeenCalledWith(`/pay/${link.payment_id}`)
    const manual = golden<TopupResponse>('topup_manual')
    const b = new TopupFlow(testDeps({ topup: vi.fn(async () => manual) }, me).d)
    await b.create('manual', 50000, null)
    expect(b.manual).toEqual(manual)
  })

  it('согласие на автоплатёж уходит с суммой условий; касса без автоплатежа недоступна', async () => {
    const topup = vi.fn(async (..._a: unknown[]) => ({ payment_id: 5 }) as TopupResponse)
    const recurringTerms = vi.fn(async () => ({ text: 'Условия', amount: 25000 }))
    const m = { ...me, recurring: { ...me.recurring, gateways: ['fake'] } }
    const f = new TopupFlow(testDeps({ topup, recurringTerms }, m).d)
    const choice = { tariff_id: 1, days: 30, trial: false }
    f.loadTerms(choice)
    await vi.waitFor(() => expect(f.termsAmount).toBe(25000))
    expect(f.terms).toBe('Условия')
    f.agree = true
    expect(f.gatewayOff(m, 'other')).toBe(true)
    expect(f.gatewayOff(m, 'fake')).toBe(false)
    await f.create('fake', 25000, choice)
    expect(topup).toHaveBeenCalledWith('fake', 25000, { agree: true, amount: 25000, tariff_id: 1, days: 30, trial: false })
    f.loadTerms(null)
    expect([f.terms, f.termsAmount]).toEqual(['', 0])
  })

  it('сумма вне пределов кассы: пределы текстом', async () => {
    const e = new ApiError(400, { code: 'E2005', text: 'Предел', limit: { min: 10000, max: 0 } } as ErrorBody)
    const f = new TopupFlow(testDeps({ topup: vi.fn(async () => Promise.reject(e)) }, me, { 'app.topup_limits': 'От {min} до {max}', 'app.money': '{amount} ₽', 'app.unlimited': 'без предела' }).d)
    await f.create('fake', 500, null)
    expect(f.failure).toBe('От 100 ₽ до без предела')
    expect(f.busy).toBe(false)
  })
})

describe('пополнение: окно кассы и Stars', () => {
  const link = golden<TopupResponse>('topup_link')
  const stars = { ...link, gateway: 'stars', url: '', invoice_link: 'https://t.me/$inv', payment_id: 5 }
  const fakeTg = (status: string) => ({ openInvoice: vi.fn((_u: string, cb: (s: string) => void) => cb(status)) }) as unknown as TgWebApp
  const popup = () => ({ location: { href: '' }, opener: {} as unknown, close: vi.fn() })

  it('Stars: счёт окном Telegram, оплачен: статус платежа; отменён: остаёмся; не прошёл: свой текст', async () => {
    for (const [status, path, failure] of [
      ['paid', '/pay/5', ''],
      ['pending', '/pay/5', ''],
      ['cancelled', null, ''],
      ['failed', null, 'Платёж не прошёл'],
    ] as const) {
      const tg = fakeTg(status)
      const topup = vi.fn(async (..._a: unknown[]) => stars)
      const t = testDeps({ topup }, me, { 'app.pay_failed': 'Платёж не прошёл' })
      const f = new TopupFlow({ ...t.d, tg })
      await f.create('stars', 30000, null)
      expect(topup, status).toHaveBeenCalledWith('stars', 30000)
      expect(tg.openInvoice, status).toHaveBeenCalledWith('https://t.me/$inv', expect.any(Function))
      if (path) expect(t.go, status).toHaveBeenCalledWith(path)
      else expect(t.go, status).not.toHaveBeenCalled()
      expect(f.failure, status).toBe(failure)
    }
  })

  it('касса со ссылкой: окно открыто до ответа сервера, потом ведёт на кассу без доступа к кабинету', async () => {
    const w = popup()
    const open = vi.fn(() => w)
    let answer: (v: TopupResponse) => void = () => {}
    const topup = vi.fn(() => new Promise<TopupResponse>((r) => (answer = r)))
    const t = testDeps({ topup }, me)
    const done = new TopupFlow({ ...t.d, win: { open } as unknown as Window }).create('fake', 30000, null)
    expect(open).toHaveBeenCalledOnce()
    expect(w.location.href).toBe('')
    answer(link)
    await done
    expect(w.location.href).toBe(link.url)
    expect(w.opener).toBeNull()
    expect(w.close).not.toHaveBeenCalled()
    expect(t.go).toHaveBeenCalledWith(`/pay/${link.payment_id}`)
  })

  it('окно заблокировано браузером: ссылка кассы открывается обычным путём', async () => {
    const open = vi.fn().mockReturnValueOnce(null).mockReturnValue({})
    const t = testDeps({ topup: vi.fn(async () => link) }, me)
    await new TopupFlow({ ...t.d, win: { open } as unknown as Window }).create('fake', 30000, null)
    expect(open).toHaveBeenLastCalledWith(link.url, '_blank', 'noopener,noreferrer')
    expect(t.go).toHaveBeenCalledWith(`/pay/${link.payment_id}`)
  })

  it('ошибка кассы и ручная касса: пустое окно закрывается, на статус платежа не ведёт', async () => {
    const e = new ApiError(502, { code: 'E1001', text: 'Нет' } as ErrorBody)
    for (const topup of [vi.fn(async () => Promise.reject(e)), vi.fn(async () => golden<TopupResponse>('topup_manual'))]) {
      const w = popup()
      const t = testDeps({ topup }, me)
      await new TopupFlow({ ...t.d, win: { open: () => w } as unknown as Window }).create('fake', 30000, null)
      expect(w.close).toHaveBeenCalledOnce()
      expect(t.go).not.toHaveBeenCalled()
    }
  })

  it('условия автоплатежа: запрос по тарифу и сроку, до ответа суммы нет', async () => {
    const recurringTerms = vi.fn(async (..._a: unknown[]) => ({ text: 'Условия', amount: 30000 }))
    const f = new TopupFlow(testDeps({ recurringTerms }, me).d)
    f.loadTerms({ tariff_id: 7, days: 30 })
    expect(recurringTerms).toHaveBeenCalledWith(7, 30)
    expect(f.termsAmount).toBe(0)
    await vi.waitFor(() => expect(f.termsAmount).toBe(30000))
  })
})
