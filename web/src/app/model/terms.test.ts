import { describe, expect, it } from 'vitest'
import { basePeriod, bestSaving, perMonth, pickOf, saving } from './terms'

const periods = [
  { days: 30, price: 24900 },
  { days: 90, price: 71000 },
  { days: 180, price: 134500 },
  { days: 365, price: 254000 },
]

describe('сроки тарифа', () => {
  it('цена за 30 дней в копейках, до целого рубля', () => {
    expect(perMonth({ days: 30, price: 24900 })).toBe(24900)
    expect(perMonth({ days: 90, price: 71000 })).toBe(23700)
    expect(perMonth({ days: 7, price: 7000 })).toBe(30000)
  })

  it('выгода к самому короткому сроку целыми процентами', () => {
    expect(basePeriod(periods)?.days).toBe(30)
    expect(periods.map((p) => saving(p, periods))).toEqual([0, 5, 10, 16])
    expect(bestSaving(periods)).toBe(16)
  })

  it('дороже короткого или один срок: выгоды нет', () => {
    const odd = [{ days: 30, price: 10000 }, { days: 90, price: 40000 }]
    expect(saving(odd[1]!, odd)).toBe(0)
    expect(bestSaving([{ days: 30, price: 10000 }])).toBe(0)
    expect(bestSaving([])).toBe(0)
  })

  it('выбор по умолчанию: заданный, тариф подписки, средний; срока нет у тарифа: самый короткий', () => {
    const tr = (id: number) => ({ id, name: `t${id}`, traffic_bytes: 0, devices: 3, periods })
    const list = [tr(1), tr(2), tr(3)]
    expect(pickOf(list, 3, 90, 1)).toEqual({ tariff: list[2], days: 90 })
    expect(pickOf(list, 0, 0, 1)).toEqual({ tariff: list[0], days: 30 })
    expect(pickOf(list, 0, 0, 0)?.tariff.id).toBe(2)
    expect(pickOf(list.slice(0, 2), 0, 0, 0)?.tariff.id).toBe(1)
    expect(pickOf(list, 2, 45, 0)?.days).toBe(30)
    expect(pickOf([], 1, 30, 1)).toBeNull()
  })
})
