import type { AdminPayPeriod, AdminPayStats, AdminStats } from '../lib/types.gen'
import { rub } from './format'
import type { Delta, Stat } from './ui/Stats.svelte'

// Дни периода сервер разбирает в своём часовом поясе (summary.tz). Поэтому «сегодня» берётся из ответа сервера
// (запрос без дат отдаёт from и to сегодняшним днём сервера), а не из часов браузера. Дни считаются как даты
// календаря в UTC: сдвиг на n дней не зависит от пояса браузера и перехода на летнее время.

/** День, сдвинутый на n дней: shiftDay('2026-03-01', -1) = '2026-02-28'. Неверная дата: как есть. */
export function shiftDay(day: string, n: number): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day)
  if (!m) return day
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]) + n))
  return d.toISOString().slice(0, 10)
}

/** Быстрый период из days дней по сегодняшний день сервера включительно. */
export function period(today: string, days: number): { from: string; to: string } {
  return { from: shiftDay(today, -(days - 1)), to: today }
}

/** Подпись дня на графике и в таблице: «31.01». */
export function dayLabel(day: string): string {
  const m = /^\d{4}-(\d{2})-(\d{2})$/.exec(day)
  return m ? `${m[2]}.${m[1]}` : day
}

const pct = (n: number | null) => (n === null ? '-' : `${n} %`)

// пункты со знаком: +10, -5, 0. Нет разницы: пусто.
const points = (n: number | null) => (n === null ? '' : `${n > 0 ? '+' : ''}${n} п.п. к прошлому периоду`)

const count = (p: AdminPayPeriod, prev: AdminPayPeriod, pick: (x: AdminPayPeriod) => number) =>
  pick(prev) === 0 && pick(p) === 0 ? '' : `было ${pick(prev)}`

// Сорвавшиеся покупки: с недостачи прошли сутки без оплаты. Свежие недостачи ещё могут оплатить, их показываем отдельно.
function failedNote(p: AdminPayStats): string {
  const was = count(p.now, p.prev, (x) => x.failed)
  const pending = p.now.pending > 0 ? `ещё могут оплатить ${p.now.pending}` : ''
  return [was, pending].filter(Boolean).join(', ')
}

// payView это показатели оплат с пометкой «к прошлому периоду той же длины».
export function payView(p: AdminPayStats) {
  return [
    { title: 'Оплачено платежей', value: `${p.now.paid} из ${p.now.created}`, note: count(p.now, p.prev, (x) => x.paid) },
    { title: 'Доля оплат', value: pct(p.now.rate_pct), note: points(p.rate_delta) },
    { title: 'Сорвавшиеся покупки', value: String(p.now.failed), note: failedNote(p) },
    { title: 'Возвраты', value: p.now.refunds > 0 ? `${p.now.refunds} на ${rub(p.now.refund_sum)}` : '0', note: count(p.now, p.prev, (x) => x.refunds) },
  ]
}

/** Сравнение с прошлым периодом той же длины: стрелка, «было N» и цвет. Больше это хорошо. Нет прошлого: нет сравнения. */
export function delta(now: number, prev: number | undefined, fmt: (n: number) => string = String): Delta | undefined {
  if (prev === undefined) return undefined
  const dir = now > prev ? 'up' : now < prev ? 'down' : 'flat'
  const tone = dir === 'up' ? 'ok' : dir === 'down' ? 'danger' : 'muted'
  // Процент только от ненулевого прошлого: от нуля рост бесконечный.
  const pctText = prev > 0 && dir !== 'flat' ? `${Math.round((Math.abs(now - prev) / prev) * 100)} %, ` : ''
  return { dir, tone, text: `${pctText}было ${fmt(prev)}` }
}

// overviewView это сводка для экрана: полоса цифр со сравнением к прошлому периоду (prev, если сервер его отдал),
// столбики по дням с высотой от лучшего дня, кассы с долей от лучшей и зависшие задачи.
export function overviewView(s: AdminStats, prev?: AdminStats) {
  const best = Math.max(1, ...s.days.map((d) => Math.abs(d.revenue)))
  const bestGateway = Math.max(1, ...s.gateways.map((g) => g.revenue))
  const stats: Stat[] = [
    { label: 'Выручка', value: rub(s.revenue), tone: s.revenue < 0 ? 'danger' : undefined, delta: delta(s.revenue, prev?.revenue, rub) },
    { label: 'Новые абоненты', value: String(s.new_users), delta: delta(s.new_users, prev?.new_users) },
    { label: 'Пробные', value: String(s.trials), delta: delta(s.trials, prev?.trials) },
    { label: 'Первые оплаты', value: String(s.first_paid), delta: delta(s.first_paid, prev?.first_paid) },
    // Активные подписки это срез на сейчас, сравнивать не с чем.
    { label: 'Активные подписки', value: String(s.active_subs) },
  ]
  const top = s.days.reduce<AdminStats['days'][number] | null>((a, d) => (!a || d.revenue > a.revenue ? d : a), null)
  return {
    from: s.from,
    to: s.to,
    stats,
    best: top && top.revenue > 0 && s.days.length > 1 ? `лучший день ${dayLabel(top.day)}, ${rub(top.revenue)}` : '',
    days: s.days.map((d) => ({
      day: d.day,
      label: dayLabel(d.day),
      revenue: rub(d.revenue),
      refunded: d.refunded > 0 ? `возвраты ${rub(d.refunded)}` : '',
      share: Math.round((Math.abs(d.revenue) / best) * 100),
      negative: d.revenue < 0,
    })),
    pay: payView(s.pay),
    gateways: [...s.gateways]
      .sort((a, b) => b.revenue - a.revenue)
      .map((g) => ({ name: g.gateway, title: g.title || g.gateway, revenue: rub(g.revenue), share: Math.max(0, Math.round((g.revenue / bestGateway) * 100)) })),
    stuck: s.stuck_tasks > 0 ? { count: s.stuck_tasks, users: s.stuck_users } : null,
  }
}

/** Прошлый период той же длины перед выбранным: с prev_from сервера по день перед from. */
export function prevPeriod(s: AdminStats): { from: string; to: string } | null {
  return s.pay.prev_from ? { from: s.pay.prev_from, to: shiftDay(s.from, -1) } : null
}

export interface Bar {
  x: number
  y: number
  w: number
  h: number
  negative: boolean
}

// Столбик не шире MAX_BAR точек и не уже 2: за один день график не превращается в сплошную полосу во всю ширину,
// за 30 дней столбики делят ширину поровну.
const MAX_SLOT = 64
const MAX_BAR = 40

/** Геометрия графика выручки в точках: столбики слева направо, высота доли от лучшего дня (share в процентах). */
export function chartBars(days: { share: number; negative: boolean }[], width: number, height: number): Bar[] {
  if (days.length === 0 || width <= 0) return []
  const slot = Math.min(width / days.length, MAX_SLOT)
  const w = Math.max(2, Math.min(MAX_BAR, slot * 0.68))
  return days.map((d, i) => {
    const h = Math.max(2, (height * d.share) / 100)
    return { x: i * slot + (slot - w) / 2, y: height - h, w, h, negative: d.negative }
  })
}
