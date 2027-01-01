import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminOverview } from '../lib/types.gen'
import { longDay, num, overviewView, pct, points, rubles, shift, shortDay, weekDay, xTicks } from './overviewView'

const o = golden<AdminOverview>('admin_overview')
const plain = (s: string) => s.replace(/\s/g, ' ')

describe('формат сводки', () => {
  it('рубли из копеек: целые без копеек, остаток через запятую, минус', () => {
    expect(plain(rubles(18430000))).toBe('184 300')
    expect(rubles(25050)).toBe('250,50')
    expect(rubles(5)).toBe('0,05')
    expect(rubles(-500)).toBe('−5')
    expect(plain(num(1284))).toBe('1 284')
  })

  it('изменение со знаком и направлением, без базы изменения нет', () => {
    expect(pct(12)).toEqual({ dir: 'up', text: '+12%' })
    expect(pct(-4)).toEqual({ dir: 'down', text: '−4%' })
    expect(pct(0)).toEqual({ dir: 'flat', text: '0%' })
    expect(pct(null)).toBeNull()
    // От трёх раз процент никто не читает.
    expect(pct(199)?.text).toBe('+199%')
    expect(pct(200)?.text).toBe('в 3 раза больше')
    expect(pct(1439)?.text).toBe('в 15 раз больше')
    expect(points(3)).toEqual({ dir: 'up', text: '+3 п.п.' })
    expect(points(null)).toBeNull()
  })

  it('дни календаря без сдвига пояса', () => {
    expect(shift('2026-02-27', 2)).toBe('2026-03-01')
    expect(shift('2026-01-01', -1)).toBe('2025-12-31')
    expect(shortDay('2026-11-08')).toBe('8 ноя')
    expect(longDay('2026-10-09')).toBe('9 октября')
    expect(longDay('2026-10-09', true)).toBe('9 октября 2026')
    expect(shortDay('2026-11-08', true)).toBe('8 ноя 2026')
    expect(weekDay('2026-11-28')).toBe('Сб, 28 ноября')
  })

  it('ось дней: пять подписей поровну, последняя «сегодня»', () => {
    expect(xTicks('2026-11-08', 30)).toEqual([
      { i: 0, text: '8 ноя' },
      { i: 7, text: '15 ноя' },
      { i: 15, text: '23 ноя' },
      { i: 22, text: '30 ноя' },
      { i: 29, text: 'сегодня' },
    ])
    expect(xTicks('2026-01-01', 2).map((t) => t.text)).toEqual(['1 янв', 'сегодня'])
    expect(xTicks('2026-01-01', 1)).toEqual([])
    expect(xTicks('2026-12-25', 7).map((t) => t.i)).toEqual([0, 2, 4, 6])
  })
})

describe('сводка на эталоне API', () => {
  it('выручка с прошлым периодом, оплаты и подписи графика', () => {
    const v = overviewView(o)
    expect(v.period.id).toBe('7d')
    expect(v.revenue).toBe('250,50')
    expect(v.delta).toEqual({ dir: 'up', text: '+151%' })
    expect(v.was).toBe('100')
    expect(v.range).toBe('с 19 декабря 2025 по 25 декабря 2025')
    expect(v.payments).toBe('2 оплаты против 1')
    expect(v.lead).toBe('На 150,50 ₽ больше, чем за прошлые 7 дней')
    expect(v.chart.cur).toHaveLength(7)
    expect(v.chart.quiet).toBe(false)
    expect([v.slot(6), v.slotShort(6)]).toEqual(['Чт, 1 января', '1 янв'])
  })

  it('полоса цифр: изменение к прошлому периоду, пробных раньше не было', () => {
    const v = overviewView(o)
    expect(v.kpis.map((k) => [k.label, k.value, k.unit, k.delta?.text ?? null, k.was])).toEqual([
      ['Активные подписки', '1', '', null, 'было 0'],
      ['Новые абоненты', '3', '', 'в 3 раза больше', 'было 1'],
      ['Пробные в оплату', '-', '', null, 'раньше не было'],
      ['Средний чек', '125,25', '₽', '+25%', 'было 100 ₽'],
    ])
  })

  it('доля пробных в оплату в процентах и пунктах', () => {
    const v = overviewView({ ...o, now: { ...o.now, trial_pct: 24 }, prev: { ...o.prev, trial_pct: 21 }, trial_delta: 3 })
    expect(v.kpis[2]).toMatchObject({ value: '24', unit: '%', delta: { dir: 'up', text: '+3 п.п.' }, was: 'было 21%' })
  })

  it('выручка за 30 дней 184 300 ₽ против 164 560 ₽: рост +12%', () => {
    const v = overviewView({ ...o, period: '30d', now: { ...o.now, revenue: 18430000 }, prev: { ...o.prev, revenue: 16456000 }, revenue_pct: 12 })
    expect(plain(v.revenue)).toBe('184 300')
    expect(plain(v.was)).toBe('164 560')
    expect(v.delta?.text).toBe('+12%')
    expect(v.period.prev).toBe('прошлые 30 дней')
  })

  it('сравнение словами: больше, меньше, столько же', () => {
    const lead = (now: number, prev: number) => plain(overviewView({ ...o, period: '30d', now: { ...o.now, revenue: now }, prev: { ...o.prev, revenue: prev } }).lead)
    expect(lead(500000, 100000)).toBe('На 4 000 ₽ больше, чем за прошлые 30 дней')
    expect(lead(100000, 500000)).toBe('На 4 000 ₽ меньше, чем за прошлые 30 дней')
    expect(lead(100, 100)).toBe('Столько же, сколько за прошлые 30 дней')
    expect(overviewView({ ...o, period: 'year', prev: { ...o.prev, revenue: 0, payments: 0 } }).lead).toBe('За прошлый год оплат не было')
  })

  it('сегодня график по часам: у сегодня по текущий час, у вчера все 24, без оплат молчит', () => {
    const prev_hours = Array.from({ length: 24 }, (_, i) => (i === 20 ? 30000 : 0))
    const v = overviewView({ ...o, period: 'today', days: [100], prev_days: [30000], hours: [0, 100], prev_hours })
    expect(v.range).toBe('вчера')
    expect([v.chart.cur.length, v.chart.prev.length, v.chart.quiet]).toEqual([2, 24, false])
    expect(v.chart.x.map((t) => [t.i, t.text])).toEqual([
      [0, '00:00'],
      [6, '06:00'],
      [12, '12:00'],
      [18, '18:00'],
      [23, '24:00'],
    ])
    expect([v.slot(1), v.slotShort(23)]).toEqual(['01:00 - 02:00', '23:00 - 00:00'])
    expect(overviewView({ ...o, period: 'today', hours: [0], prev_hours: [0] }).chart.quiet).toBe(true)
  })

  it('прошлый период через Новый год подписан с годами', () => {
    const v = overviewView({ ...o, period: 'year', from: '2025-12-09', to: '2026-12-08', prev_from: '2024-12-09', prev_to: '2025-12-08' })
    expect(v.range).toBe('с 9 декабря 2024 по 8 декабря 2025')
    expect(v.period.prev).toBe('прошлый год')
  })

  it('кассы от большей к меньшей, доля целыми процентами', () => {
    const gateways = [
      { gateway: 'stars', title: '', revenue: 10000 },
      { gateway: 'manual', title: 'Перевод по реквизитам', revenue: 30000 },
    ]
    expect(overviewView({ ...o, gateways }).gateways).toEqual([
      { name: 'manual', title: 'Перевод по реквизитам', amount: '300', share: 75 },
      { name: 'stars', title: 'stars', amount: '100', share: 25 },
    ])
    expect(overviewView({ ...o, gateways: [{ gateway: 'x', title: 'X', revenue: 0 }] }).gateways[0]?.share).toBe(0)
  })
})
