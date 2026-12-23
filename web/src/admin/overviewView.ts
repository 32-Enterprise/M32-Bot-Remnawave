import { plural } from '../lib/texts'
import type { AdminOverview } from '../lib/types.gen'

// Сводка для экрана из /api/admin/overview: цифры, проценты и изменения считает ядро, здесь только подписи
// и формат. Деньги приходят копейками.

export type Period = 'today' | '7d' | '30d' | 'year'

export const PERIODS: { id: Period; title: string; label: string; prev: string }[] = [
  { id: 'today', title: 'Сегодня', label: 'за сегодня', prev: 'вчера' },
  { id: '7d', title: '7 дней', label: 'за 7 дней', prev: 'прошлые 7 дней' },
  { id: '30d', title: '30 дней', label: 'за 30 дней', prev: 'прошлые 30 дней' },
  { id: 'year', title: 'Год', label: 'за год', prev: 'прошлый год' },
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

/** Изменение в целых процентах из ядра: «+12%», «−4%». null: делить было не на что, изменения нет. */
export function pct(p: number | null): Delta | null {
  if (p === null) return null
  const dir = p > 0 ? 'up' : p < 0 ? 'down' : 'flat'
  return { dir, text: `${p > 0 ? '+' : p < 0 ? '−' : ''}${Math.abs(p)}%` }
}

/** Изменение доли в процентных пунктах: «+2 п.п.». */
export function points(p: number | null): Delta | null {
  const d = pct(p)
  return d && { ...d, text: d.text.replace('%', ' п.п.') }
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

/** Подписи оси дней: пять отметок поровну, последняя «сегодня». */
export function xTicks(from: string, n: number): { i: number; text: string }[] {
  if (n < 2) return []
  const at = [0, 0.25, 0.5, 0.75, 1].map((f) => Math.round(f * (n - 1)))
  return [...new Set(at)].map((i) => ({ i, text: i === n - 1 ? 'сегодня' : shortDay(shift(from, i)) }))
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

/** Подписи оси часов «сегодня»: полночь, 6, 12, 18 и последний час. */
export function hourTicks(): { i: number; text: string }[] {
  return [0, 6, 12, 18, 23].map((i) => ({ i, text: `${i}:00` }))
}

/** «13:00 - 14:00» для подсказки часа. */
export function hourSpan(i: number): string {
  return `${i}:00 - ${i + 1}:00`
}

/** Доля в целых процентах, «-» без делителя. */
function share(part: number, whole: number): string {
  return whole > 0 ? `${Math.round((part / whole) * 100)}%` : '-'
}

/** Пользователи бота: всего, новые за период по дням (у «сегодня» по часам) с подключившимися и нет,
 * заблокировавшие бота. Не подключились это пришли в бота и ни разу не подключились к серверам. */
/** Откуда пришли новые за период: кампании по названию, приглашения, без метки последним (порядок от сервера).
 * Полоска это доля источника среди новых, подключились и оплатили в процентах от пришедших из него. */
function sourcesView(o: AdminOverview) {
  const all = (o.sources ?? []).reduce((t, s) => t + s.new, 0)
  return (o.sources ?? []).map((s) => ({
    key: `${s.kind}:${s.campaign_id}`,
    name: s.kind === 'campaign' ? s.name || `Кампания ${s.campaign_id}` : s.kind === 'referral' ? 'По приглашению' : 'Без метки',
    none: s.kind === 'none',
    new: num(s.new),
    newShare: share(s.new, all),
    width: all > 0 ? Math.round((s.new / all) * 100) : 0,
    connected: num(s.connected),
    connectedShare: share(s.connected, s.new),
    paid: num(s.paid),
    paidShare: share(s.paid, s.new),
  }))
}

function joinsView(o: AdminOverview, label: string) {
  const { now } = o
  const idle = Math.max(0, now.new_users - now.connected)
  const cur = o.joins.map((j) => j.new)
  const part = o.joins.map((j) => j.connected)
  const was = o.prev_joins.map((j) => j.new)
  const people = (n: number) => `${num(n)} ${plural(n, ['человек', 'человека', 'человек'])}`
  return {
    total: num(now.users_total),
    added: `+${num(now.new_users)} ${label}`,
    connected: num(now.connected),
    connectedShare: share(now.connected, now.new_users),
    idle: num(idle),
    idleShare: share(idle, now.new_users),
    blocked: num(now.blocked),
    blockedShare: share(now.blocked, now.users_total),
    hourly: o.hourly,
    sources: sourcesView(o),
    chart: { cur, part, prev: was, x: o.hourly ? hourTicks() : xTicks(o.from, cur.length), quiet: Math.max(0, ...cur, ...was) === 0 },
    // Подсказка дня (часа) или недели [a, b]: суммы за все её дни.
    tip: (a: number, b = a) => {
      const sum = (v: number[]) => v.slice(a, b + 1).reduce((t, x) => t + x, 0)
      const n = sum(cur)
      const c = sum(part)
      const when = a !== b ? `${shortDay(shift(o.from, a))} - ${shortDay(shift(o.from, b))}` : o.hourly ? hourSpan(a) : weekDay(shift(o.from, a))
      return { when, total: `Пришли ${people(n)}`, connected: `подключились ${num(c)}`, idle: `не подключились ${num(Math.max(0, n - c))}`, was: people(sum(was)) }
    },
  }
}

export function overviewView(o: AdminOverview) {
  const p = PERIODS.find((x) => x.id === o.period) ?? PERIODS[2]!
  // Период через Новый год подписан с годами, иначе «9 декабря» прошлого и этого года не различить.
  const years = parts(o.prev_from)[0] !== parts(o.to)[0]
  const range = o.period === 'today' ? 'вчера' : `с ${longDay(o.prev_from, years)} по ${longDay(o.prev_to, years)}`
  return {
    period: p,
    revenue: rubles(o.now.revenue),
    delta: pct(o.revenue_pct),
    was: rubles(o.prev.revenue),
    range,
    payments: `${num(o.now.payments)} ${plural(o.now.payments, ['оплата', 'оплаты', 'оплат'])} против ${num(o.prev.payments)}`,
    legend: o.period === 'today' ? shortDay(o.to) : `${shortDay(o.from, years)} - ${shortDay(o.to, years)}`,
    chart: { cur: o.days, prev: o.prev_days, x: xTicks(o.from, o.days.length), quiet: Math.max(0, ...o.days, ...o.prev_days) === 0 },
    tip: (i: number) => ({ day: weekDay(shift(o.from, i)), value: rubles(o.days[i] ?? 0), was: rubles(o.prev_days[i] ?? 0) }),
    kpis: kpis(o),
    gateways: shares(o),
    joins: joinsView(o, p.label),
  }
}
