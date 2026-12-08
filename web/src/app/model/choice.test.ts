import { describe, expect, it } from 'vitest'
import { golden } from '../../lib/testing/golden'
import type { MeResponse, PeriodView, SubView, TariffView } from '../../lib/types.gen'
import { bestSaving, buyChoice, shortestPeriod } from './choice'

const sub = { ...(golden<MeResponse>('me_with_sub').sub as SubView), trial: false }
// Сроки как их отдаёт сервер: цена за месяц и выгода посчитаны ядром.
const p = (days: number, price: number, per_month: number, saving: number): PeriodView => ({ days, price, per_month, saving })
const plan = (id: number, periods: PeriodView[]): TariffView => ({ id, name: `T${id}`, traffic_bytes: 0, devices: 3, periods })
const list = [
  plan(1, [p(90, 67500, 22500, 10), p(30, 25000, 25000, 0), p(365, 240000, 19700, 21)]),
  plan(2, [p(30, 39000, 39000, 0)]),
  plan(3, []),
]

describe('выбор тарифа и срока по умолчанию', () => {
  const cases: { name: string; tariffs: TariffView[]; sub: SubView | null; tariff: number; days: number; want: [number, number] | null }[] = [
    { name: 'тариф и срок из адреса', tariffs: list, sub, tariff: 1, days: 90, want: [1, 90] },
    { name: 'тариф из адреса важнее своего', tariffs: list, sub: { ...sub, tariff_id: 2 }, tariff: 1, days: 0, want: [1, 30] },
    { name: 'без адреса: свой тариф подписки и самый короткий срок', tariffs: list, sub: { ...sub, tariff_id: 2 }, tariff: 0, days: 0, want: [2, 30] },
    { name: 'подписка пробная: первый тариф', tariffs: list, sub: { ...sub, tariff_id: 2, trial: true }, tariff: 0, days: 0, want: [1, 30] },
    { name: 'без подписки: первый тариф', tariffs: list, sub: null, tariff: 0, days: 0, want: [1, 30] },
    { name: 'своего тарифа больше нет в продаже: первый', tariffs: list, sub: { ...sub, tariff_id: 99 }, tariff: 0, days: 0, want: [1, 30] },
    { name: 'тарифа из адреса нет: свой', tariffs: list, sub: { ...sub, tariff_id: 2 }, tariff: 99, days: 0, want: [2, 30] },
    { name: 'срока из адреса нет у тарифа: самый короткий', tariffs: list, sub, tariff: 2, days: 90, want: [2, 30] },
    { name: 'срок сохраняется при смене тарифа, где он есть', tariffs: list, sub, tariff: 1, days: 365, want: [1, 365] },
    { name: 'тариф из адреса без сроков: первый со сроками', tariffs: list, sub: null, tariff: 3, days: 30, want: [1, 30] },
    { name: 'тарифов нет', tariffs: [], sub, tariff: 0, days: 0, want: null },
    { name: 'тарифов со сроками нет', tariffs: [plan(3, [])], sub, tariff: 3, days: 30, want: null },
  ]
  for (const c of cases) {
    it(c.name, () => {
      const got = buyChoice(c.tariffs, c.sub, c.tariff, c.days)
      expect(got && [got.tariff.id, got.period.days]).toEqual(c.want)
    })
  }
})

describe('сроки тарифа', () => {
  it('самый короткий срок; без сроков ничего', () => {
    expect(shortestPeriod(list[0]!.periods)?.days).toBe(30)
    expect(shortestPeriod([])).toBeUndefined()
  })

  it('наибольшая выгода тарифа из выгоды сроков от ядра; без выгоды и без сроков 0', () => {
    expect(bestSaving(list[0]!)).toBe(21)
    expect(bestSaving(list[1]!)).toBe(0)
    expect(bestSaving(list[2]!)).toBe(0)
  })
})
