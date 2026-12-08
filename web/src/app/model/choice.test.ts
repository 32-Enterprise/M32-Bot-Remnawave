import { describe, expect, it } from 'vitest'
import { golden } from '../../lib/testing/golden'
import type { MeResponse, SubView, TariffView } from '../../lib/types.gen'
import { buyChoice, periodDeal, shortestPeriod } from './choice'

const sub = golden<MeResponse>('me_with_sub').sub as SubView
const plan = (id: number, periods: [number, number][]): TariffView => ({ id, name: `T${id}`, traffic_bytes: 0, devices: 3, periods: periods.map(([days, price]) => ({ days, price })) })
const list = [plan(1, [[90, 67500], [30, 25000], [365, 240000]]), plan(2, [[30, 39000]]), plan(3, [])]

describe('выбор тарифа и срока', () => {
  it('самый короткий срок', () => {
    expect(shortestPeriod(list[0]!.periods)?.days).toBe(30)
    expect(shortestPeriod([])).toBeUndefined()
  })

  it('из адреса: тариф и срок', () => {
    const c = buyChoice(list, sub, 1, 90)
    expect([c?.tariff.id, c?.period.days]).toEqual([1, 90])
  })

  it('без адреса: свой тариф абонента и короткий срок, без подписки первый тариф', () => {
    expect(buyChoice(list, { ...sub, tariff_id: 2 }, 0, 0)?.tariff.id).toBe(2)
    const none = buyChoice(list, null, 0, 0)
    expect([none?.tariff.id, none?.period.days]).toEqual([1, 30])
  })

  it('у пробной своего тарифа нет: первый', () => {
    expect(buyChoice(list, { ...sub, tariff_id: 2, trial: true }, 0, 0)?.tariff.id).toBe(1)
  })

  it('срока из адреса нет у тарифа: самый короткий, сроки сохраняются при смене тарифа, где можно', () => {
    expect(buyChoice(list, sub, 2, 90)?.period.days).toBe(30)
    expect(buyChoice(list, sub, 1, 365)?.period.days).toBe(365)
  })

  it('тарифа нет или у него нет сроков: ничего не выбрано', () => {
    expect(buyChoice([], sub, 0, 0)).toBeNull()
    expect(buyChoice(list, sub, 3, 30)).toBeNull()
  })
})

describe('выгода срока', () => {
  it('цена за 30 дней и скидка к короткому сроку в целых процентах', () => {
    const tr = list[0]!
    expect(periodDeal(tr, tr.periods[1]!)).toEqual({ perMonth: 25000, off: 0 })
    expect(periodDeal(tr, tr.periods[0]!)).toEqual({ perMonth: 22500, off: 10 })
    expect(periodDeal(tr, tr.periods[2]!)).toEqual({ perMonth: 19700, off: 21 })
  })

  it('длинный срок дороже короткого: скидки нет', () => {
    const tr = plan(4, [[30, 10000], [90, 33000]])
    expect(periodDeal(tr, tr.periods[1]!)).toEqual({ perMonth: 11000, off: 0 })
  })
})
