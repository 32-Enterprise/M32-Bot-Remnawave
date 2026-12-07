import type { AdminPayPeriod, AdminPayStats, AdminStats } from '../lib/types.gen'
import { rub } from './format'
import type { Stat } from './ui/Stats.svelte'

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

// overviewView это сводка для экрана: полоса цифр, столбики по дням с высотой от лучшего дня, кассы и зависшие задачи.
export function overviewView(s: AdminStats) {
  const best = Math.max(1, ...s.days.map((d) => Math.abs(d.revenue)))
  const stats: Stat[] = [
    { label: 'Выручка', value: rub(s.revenue), tone: s.revenue < 0 ? 'danger' : undefined },
    { label: 'Новые абоненты', value: String(s.new_users) },
    { label: 'Пробные', value: String(s.trials) },
    { label: 'Первые оплаты', value: String(s.first_paid) },
    { label: 'Активные подписки', value: String(s.active_subs) },
  ]
  return {
    from: s.from,
    to: s.to,
    stats,
    days: s.days.map((d) => ({
      day: d.day,
      label: dayLabel(d.day),
      revenue: rub(d.revenue),
      refunded: d.refunded > 0 ? `возвраты ${rub(d.refunded)}` : '',
      share: Math.round((Math.abs(d.revenue) / best) * 100),
      negative: d.revenue < 0,
    })),
    pay: payView(s.pay),
    gateways: s.gateways.map((g) => ({ name: g.gateway, title: g.title || g.gateway, revenue: rub(g.revenue) })),
    stuck: s.stuck_tasks > 0 ? { count: s.stuck_tasks, users: s.stuck_users } : null,
  }
}
