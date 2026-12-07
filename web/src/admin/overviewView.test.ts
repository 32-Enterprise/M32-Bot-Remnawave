import { describe, expect, it } from 'vitest'
import type { AdminStats } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { chartBars, dayLabel, delta, overviewView, payView, period, prevPeriod, shiftDay } from './overviewView'

describe('сводка на эталоне API', () => {
  const s = golden<AdminStats>('admin_stats')

  it('полоса цифр, день и касса с названием', () => {
    const v = overviewView(s)
    expect(v.stats.map((t) => t.label)).toEqual(['Выручка', 'Новые абоненты', 'Пробные', 'Первые оплаты', 'Активные подписки'])
    expect(v.stats[0]?.value.replace(/\s/g, ' ')).toBe('1 000,00 ₽')
    expect(v.stats[1]?.value).toBe('2')
    expect(v.days[0]).toMatchObject({ day: '2026-01-01', label: '01.01', share: 100, negative: false, refunded: '' })
    expect(v.gateways.map((g) => ({ ...g, revenue: g.revenue.replace(/\s/g, ' ') }))).toEqual([
      { name: 'manual', title: 'Перевод по реквизитам', revenue: '1 000,00 ₽', share: 100 },
    ])
    expect(v).toMatchObject({ from: '2026-01-01', to: '2026-01-01' })
    expect(v.stuck).toBeNull()
  })

  it('зависшие задачи видны со ссылками на абонентов', () => {
    const v = overviewView({ ...s, stuck_tasks: 3, stuck_users: [7, 9] })
    expect(v.stuck).toEqual({ count: 3, users: [7, 9] })
  })

  it('возврат в день: доля и пометка', () => {
    const v = overviewView({ ...s, days: [{ day: '2026-01-02', gross: 0, refunded: 5000, revenue: -5000 }] })
    expect(v.days[0]).toMatchObject({ negative: true, refunded: 'возвраты 50,00 ₽', share: 100 })
  })
})

describe('сравнение с прошлым периодом', () => {
  const s = golden<AdminStats>('admin_stats')

  it('стрелка, процент от ненулевого прошлого и цвет: больше это хорошо', () => {
    expect(delta(120, 100)).toEqual({ dir: 'up', tone: 'ok', text: '20 %, было 100' })
    expect(delta(5, 8)).toEqual({ dir: 'down', tone: 'danger', text: '38 %, было 8' })
    expect(delta(3, 3)).toEqual({ dir: 'flat', tone: 'muted', text: 'было 3' })
    expect(delta(4, 0)).toEqual({ dir: 'up', tone: 'ok', text: 'было 0' })
    expect(delta(4, undefined)).toBeUndefined()
  })

  it('полоса со стрелками к прошлому периоду, активные подписки без стрелки', () => {
    const v = overviewView(s, { ...s, revenue: 50000, new_users: 5 })
    expect(v.stats[0]?.delta).toMatchObject({ dir: 'up', tone: 'ok' })
    expect(v.stats[0]?.delta?.text.replace(/\s/g, ' ')).toBe('100 %, было 500,00 ₽')
    expect(v.stats[1]?.delta).toMatchObject({ dir: 'down', tone: 'danger' })
    expect(v.stats[4]?.delta).toBeUndefined()
    expect(overviewView(s).stats.every((x) => !x.delta)).toBe(true)
  })

  it('прошлый период той же длины перед выбранным', () => {
    expect(prevPeriod({ ...s, from: '2026-01-08', pay: { ...s.pay, prev_from: '2026-01-01' } })).toEqual({ from: '2026-01-01', to: '2026-01-07' })
    expect(prevPeriod({ ...s, pay: { ...s.pay, prev_from: '' } })).toBeNull()
  })

  it('кассы от большей выручки к меньшей, доля от лучшей', () => {
    const v = overviewView({ ...s, gateways: [
      { gateway: 'a', title: 'А', revenue: 1000 },
      { gateway: 'b', title: 'Б', revenue: 4000 },
    ] })
    expect(v.gateways.map((g) => [g.name, g.share])).toEqual([['b', 100], ['a', 25]])
  })
})

describe('график выручки', () => {
  it('один день: нормальный столбик, а не полоса во всю ширину', () => {
    const [bar, ...rest] = chartBars([{ share: 100, negative: false }], 1000, 160)
    expect(rest).toHaveLength(0)
    expect(bar!.w).toBeLessThanOrEqual(40)
    expect(bar!.h).toBe(160)
    expect(bar!.x).toBeGreaterThanOrEqual(0)
  })

  it('30 дней делят ширину поровну, нулевой день виден тонкой чертой', () => {
    const days = Array.from({ length: 30 }, (_, i) => ({ share: i === 3 ? 0 : 50, negative: false }))
    const bars = chartBars(days, 900, 100)
    expect(bars).toHaveLength(30)
    expect(bars[29]!.x + bars[29]!.w).toBeLessThanOrEqual(900)
    expect(bars[1]!.x - bars[0]!.x).toBeCloseTo(30)
    expect(bars[3]!.h).toBe(2)
    expect(bars[0]!.y).toBe(50)
  })

  it('нет дней или ширины: столбиков нет', () => {
    expect(chartBars([], 900, 100)).toEqual([])
    expect(chartBars([{ share: 10, negative: false }], 0, 100)).toEqual([])
  })
})

describe('даты периода по дню сервера', () => {
  it('быстрые периоды считаются от сегодняшнего дня сервера, а не от часов браузера', () => {
    expect(period('2026-01-31', 1)).toEqual({ from: '2026-01-31', to: '2026-01-31' })
    expect(period('2026-01-31', 7)).toEqual({ from: '2026-01-25', to: '2026-01-31' })
    expect(period('2026-03-02', 30)).toEqual({ from: '2026-02-01', to: '2026-03-02' })
  })

  it('сдвиг через месяц, год и переход на летнее время не зависит от пояса', () => {
    expect(shiftDay('2026-03-01', -1)).toBe('2026-02-28')
    expect(shiftDay('2024-03-01', -1)).toBe('2024-02-29')
    expect(shiftDay('2026-01-01', -1)).toBe('2025-12-31')
    expect(shiftDay('2026-03-29', -1)).toBe('2026-03-28')
    expect(shiftDay('мусор', 3)).toBe('мусор')
  })

  it('подпись дня', () => {
    expect(dayLabel('2026-01-31')).toBe('31.01')
  })
})

describe('показатели оплат на эталоне API', () => {
  const s = golden<AdminStats>('admin_stats_pay')

  it('доля 80 % и +10 пунктов к прошлой неделе', () => {
    const v = payView(s.pay)
    expect(v.map((t) => t.title)).toEqual(['Оплачено платежей', 'Доля оплат', 'Сорвавшиеся покупки', 'Возвраты'])
    expect(v[0]).toMatchObject({ value: '4 из 5', note: 'было 7' })
    expect(v[1]).toMatchObject({ value: '80 %', note: '+10 п.п. к прошлому периоду' })
    expect(v[2]).toMatchObject({ value: '0', note: '' })
    expect(v[3]).toMatchObject({ value: '0' })
  })

  it('доля падает: минус без плюса', () => {
    const v = payView({ ...s.pay, rate_delta: -5 })
    expect(v[1]?.note).toBe('-5 п.п. к прошлому периоду')
    expect(payView({ ...s.pay, rate_delta: 0 })[1]?.note).toBe('0 п.п. к прошлому периоду')
  })

  it('нет платежей: прочерк вместо доли и без сравнения', () => {
    const empty = golden<AdminStats>('admin_stats').pay
    const v = payView({ ...empty, now: { ...empty.now, created: 0, paid: 0, rate_pct: null }, rate_delta: null })
    expect(v[1]).toMatchObject({ value: '-', note: '' })
  })

  it('свежие недостачи показаны отдельно от сорвавшихся', () => {
    const v = payView({ ...s.pay, now: { ...s.pay.now, failed: 2, pending: 3 } })
    expect(v[2]).toMatchObject({ value: '2' })
    expect(v[2]?.note).toContain('ещё могут оплатить 3')
    expect(payView({ ...s.pay, now: { ...s.pay.now, pending: 0 } })[2]?.note).not.toContain('могут оплатить')
  })

  it('возвраты с суммой', () => {
    const v = payView({ ...s.pay, now: { ...s.pay.now, refunds: 2, refund_sum: 30000 } })
    expect(v[3]?.value.replace(/\s/g, ' ')).toBe('2 на 300,00 ₽')
  })

  it('сводка за день несёт показатели оплат', () => {
    expect(overviewView(s).pay).toHaveLength(4)
  })
})
