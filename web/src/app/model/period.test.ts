import { describe, expect, it } from 'vitest'
import { perMonth, saving, shortestPeriod } from './period'

const periods = [
  { days: 90, price: 54_900 },
  { days: 30, price: 19_900 },
  { days: 180, price: 99_900 },
  { days: 365, price: 400_000 },
]

describe('сроки тарифа', () => {
  it('самый короткий срок; пусто без сроков', () => {
    expect(shortestPeriod(periods)).toEqual({ days: 30, price: 19_900 })
    expect(shortestPeriod([])).toBeNull()
  })

  it('цена за месяц до рубля', () => {
    expect(perMonth({ days: 30, price: 19_900 })).toBe(19_900)
    expect(perMonth({ days: 90, price: 54_900 })).toBe(18_300)
    expect(perMonth({ days: 180, price: 99_900 })).toBe(16_700)
  })

  it('выгода против короткого срока в целых процентах, без выгоды ноль', () => {
    expect(saving({ days: 30, price: 19_900 }, periods)).toBe(0)
    expect(saving({ days: 90, price: 54_900 }, periods)).toBe(8)
    expect(saving({ days: 180, price: 99_900 }, periods)).toBe(16)
    expect(saving({ days: 365, price: 400_000 }, periods)).toBe(0)
    expect(saving({ days: 90, price: 1 }, [{ days: 30, price: 0 }])).toBe(0)
  })
})
