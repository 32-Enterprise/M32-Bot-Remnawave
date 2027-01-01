import { plural } from '../lib/texts'
import type { AdminOverview } from '../lib/types.gen'

// Сводка для экрана из /api/admin/overview: цифры, проценты и изменения считает ядро, здесь только подписи
// и формат. Деньги приходят копейками.

export type Period = 'today' | '7d' | '30d' | 'year'

export const PERIODS: { id: Period; title: string; label: string; now: string; prev: string }[] = [
  { id: 'today', title: 'Сегодня', label: 'за сегодня', now: 'сегодня', prev: 'вчера' },
  { id: '7d', title: '7 дней', label: 'за 7 дней', now: 'эти 7 дней', prev: 'прошлые 7 дней' },
  { id: '30d', title: '30 дней', label: 'за 30 дней', now: 'эти 30 дней', prev: 'прошлые 30 дней' },
  { id: 'year', title: 'Год', label: 'за год', now: 'этот год', prev: 'прошлый год' },
]

const MONTHS = ['янв', 'фев', 'мар', 'апр', 'мая', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек']
const MONTHS_LONG = ['января', 'февраля', 'марта', 'апреля', 'мая', 'июня', 'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря']
const WEEKDAYS = ['Вс', 'Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб']

/** Число с разрядами по-русски: 184300 -> «184 300». */
export function num(n: number): string {
  return n.toLocaleString('ru-RU')
}

/** Рубли из копеек без знака валюты: целые без копеек, «184 300» и «250,50». */
export function rubles(kop: number): string {
  const sign = kop < 0 ? '−' : ''
  const abs = Math.abs(kop)
  const r = num(Math.floor(abs / 100))
  return abs % 100 === 0 ? sign + r : `${sign}${r},${String(abs % 100).padStart(2, '0')}`
}

function parts(day: string): [number, number, number] {
  const [y = 0, m = 1, d = 1] = day.split('-').map(Number)
  return [y, m, d]
}

/** День периода: shift('2026-02-27', 2) = '2026-03-01'. Календарь в UTC, пояс браузера не сдвигает дни. */
export function shift(day: string, n: number): string {
  const [y, m, d] = parts(day)
  return new Date(Date.UTC(y, m - 1, d + n)).toISOString().slice(0, 10)
}

/** «8 ноя» для подписей графика, с годом «8 ноя 2026». */
export function shortDay(day: string, year = false): string {
  const [y, m, d] = parts(day)
  return `${d} ${MONTHS[m - 1]}${year ? ` ${y}` : ''}`
}

/** «9 октября» для текста, с годом «9 октября 2026». */
export function longDay(day: string, year = false): string {
  const [y, m, d] = parts(day)
  return `${d} ${MONTHS_LONG[m - 1]}${year ? ` ${y}` : ''}`
}

/** «Сб, 28 ноября» для подсказки над графиком. */
export function weekDay(day: string): string {
  const [y, m, d] = parts(day)
  return `${WEEKDAYS[new Date(Date.UTC(y, m - 1, d)).getUTCDay()]}, ${longDay(day)}`
}

export interface Delta {
  dir: 'up' | 'down' | 'flat'
  text: string
}

/** Изменение в целых процентах из ядра: «+12%», «−4%», от трёх раз «в 15 раз больше»: +1439% никто не читает.
 * null: делить было не на что, изменения нет. */
export function pct(p: number | null): Delta | null {
  if (p === null) return null
  if (p >= 200) {
    const k = Math.round(p / 100) + 1
    return { dir: 'up', text: `в ${num(k)} ${plural(k, ['раз', 'раза', 'раз'])} больше` }
  }
  const dir = p > 0 ? 'up' : p < 0 ? 'down' : 'flat'
  return { dir, text: `${p > 0 ? '+' : p < 0 ? '−' : ''}${Math.abs(p)}%` }
}

/** Изменение доли в процентных пунктах: «+2 п.п.». */
export function points(p: number | null): Delta | null {
  if (p === null) return null
  return { dir: p > 0 ? 'up' : p < 0 ? 'down' : 'flat', text: `${p > 0 ? '+' : p < 0 ? '−' : ''}${Math.abs(p)} п.п.` }
}

export interface Kpi {
  label: string
  value: string
  unit: string
  delta: Delta | null
  was: string
}

function kpis(o: AdminOverview): Kpi[] {
  const { now, prev } = o
  return [
    { label: 'Активные подписки', value: num(now.active_subs), unit: '', delta: pct(o.active_subs_pct), was: `было ${num(prev.active_subs)}` },
    { label: 'Новые абоненты', value: num(now.new_users), unit: '', delta: pct(o.new_users_pct), was: `было ${num(prev.new_users)}` },
    {
      label: 'Пробные в оплату',
      value: now.trial_pct === null ? '-' : String(now.trial_pct),
      unit: now.trial_pct === null ? '' : '%',
      delta: points(o.trial_delta),
      was: prev.trial_pct === null ? 'раньше не было' : `было ${prev.trial_pct}%`,
    },
    { label: 'Средний чек', value: rubles(now.avg_check), unit: '₽', delta: pct(o.avg_check_pct), was: `было ${rubles(prev.avg_check)} ₽` },
  ]
}

/** Подписи оси дней: до пяти отметок через равное число дней, последняя «сегодня». У длинного периода шаг округлён. */
export function xTicks(from: string, n: number): { i: number; text: string }[] {
  if (n < 2) return []
  const steps = n > 14 ? 4 : ([4, 3, 2].find((k) => (n - 1) % k === 0) ?? n - 1)
  const at = Array.from({ length: steps + 1 }, (_, k) => Math.round((k / steps) * (n - 1)))
  return [...new Set(at)].map((i) => ({ i, text: i === n - 1 ? 'сегодня' : shortDay(shift(from, i)) }))
}

const two = (n: number) => String(n % 24).padStart(2, '0')

/** «14:00 - 15:00» для подсказки над графиком дня. */
export function hourSpan(h: number): string {
  return `${two(h)}:00 - ${two(h + 1)}:00`
}

/** Подписи оси часов: каждые шесть часов, последняя полночь. */
function hourTicks(): { i: number; text: string }[] {
  return [0, 6, 12, 18, 23].map((i) => ({ i, text: i === 23 ? '24:00' : `${two(i)}:00` }))
}

export interface GatewayShare {
  name: string
  title: string
  amount: string
  share: number
}

/** Доля кассы от выручки за период в целых процентах, от большей кассы к меньшей. */
function shares(o: AdminOverview): GatewayShare[] {
  const total = o.gateways.reduce((s, g) => s + Math.max(0, g.revenue), 0)
  return [...o.gateways]
    .sort((a, b) => b.revenue - a.revenue)
    .map((g) => ({ name: g.gateway, title: g.title || g.gateway, amount: rubles(g.revenue), share: total > 0 ? Math.round((Math.max(0, g.revenue) / total) * 100) : 0 }))
}

/** Сравнение с прошлым периодом словами: «На 15 769 ₽ больше, чем за прошлые 30 дней». Без оплат тогда сравнивать не с чем. */
function lead(o: AdminOverview, prev: string): string {
  const diff = o.now.revenue - o.prev.revenue
  if (o.prev.payments === 0 && diff > 0) return `${upper(prevWords[prev] ?? '')} оплат не было`
  if (diff === 0) return `Столько же, сколько ${prevWords[prev]}`
  return `На ${rubles(Math.abs(diff))} ₽ ${diff > 0 ? 'больше' : 'меньше'}, чем ${prevWords[prev]}`
}

const upper = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)

const prevWords: Record<string, string> = {
  вчера: 'за вчера',
  'прошлые 7 дней': 'за прошлые 7 дней',
  'прошлые 30 дней': 'за прошлые 30 дней',
  'прошлый год': 'за прошлый год',
}

export function overviewView(o: AdminOverview) {
  const p = PERIODS.find((x) => x.id === o.period) ?? PERIODS[2]!
  // Период через Новый год подписан с годами, иначе «9 декабря» прошлого и этого года не различить.
  const years = parts(o.prev_from)[0] !== parts(o.to)[0]
  const range = o.period === 'today' ? 'вчера' : `с ${longDay(o.prev_from, years)} по ${longDay(o.prev_to, years)}`
  // За сегодня график по часам: у сегодня часы до текущего, у вчера все 24.
  const hours = o.period === 'today'
  const cur = hours ? o.hours : o.days
  const prev = hours ? o.prev_hours : o.prev_days
  return {
    period: p,
    revenue: rubles(o.now.revenue),
    delta: pct(o.revenue_pct),
    was: rubles(o.prev.revenue),
    range,
    payments: `${num(o.now.payments)} ${plural(o.now.payments, ['оплата', 'оплаты', 'оплат'])} против ${num(o.prev.payments)}`,
    lead: lead(o, p.prev),
    hours,
    chart: { cur, prev, x: hours ? hourTicks() : xTicks(o.from, o.days.length), quiet: Math.max(0, ...cur, ...prev) === 0 },
    slot: (i: number) => (hours ? hourSpan(i) : weekDay(shift(o.from, i))),
    slotShort: (i: number) => (hours ? hourSpan(i) : shortDay(shift(o.from, i))),
    kpis: kpis(o),
    gateways: shares(o),
  }
}
