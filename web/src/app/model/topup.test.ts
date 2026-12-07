import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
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
