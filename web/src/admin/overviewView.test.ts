import { describe, expect, it } from 'vitest'
import type { AdminStats } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { dayLabel, overviewView, payView, period, shiftDay } from './overviewView'

describe('сводка на эталоне API', () => {
  const s = golden<AdminStats>('admin_stats')

  it('полоса цифр, день и касса с названием', () => {
    const v = overviewView(s)
    expect(v.stats.map((t) => t.label)).toEqual(['Выручка', 'Новые абоненты', 'Пробные', 'Первые оплаты', 'Активные подписки'])
    expect(v.stats[0]?.value.replace(/\s/g, ' ')).toBe('1 000,00 ₽')
    expect(v.stats[1]?.value).toBe('2')
    expect(v.days[0]).toMatchObject({ day: '2026-01-01', label: '01.01', share: 100, negative: false, refunded: '' })
    expect(v.gateways.map((g) => ({ ...g, revenue: g.revenue.replace(/\s/g, ' ') }))).toEqual([
      { name: 'manual', title: 'Перевод по реквизитам', revenue: '1 000,00 ₽' },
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
