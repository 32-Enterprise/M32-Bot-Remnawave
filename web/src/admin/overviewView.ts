import type { AdminPayPeriod, AdminPayStats, AdminStats } from '../lib/types.gen'
import { rub } from './format'

const dayMs = 24 * 3600 * 1000

// range даёт даты «с» и «по» (включая обе) для быстрых периодов: сегодня, 7 дней, 30 дней.
export function range(days: number, now: Date = new Date()): { from: string; to: string } {
  const iso = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  return { from: iso(new Date(now.getTime() - (days - 1) * dayMs)), to: iso(now) }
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

// payView это показатели оплат: плитки с пометкой «к прошлому периоду той же длины».
export function payView(p: AdminPayStats) {
  return [
    { title: 'Оплачено платежей', value: `${p.now.paid} из ${p.now.created}`, note: count(p.now, p.prev, (x) => x.paid) },
    { title: 'Доля оплат', value: pct(p.now.rate_pct), note: points(p.rate_delta) },
    { title: 'Сорвавшиеся покупки', value: String(p.now.failed), note: failedNote(p) },
    { title: 'Возвраты', value: p.now.refunds > 0 ? `${p.now.refunds} на ${rub(p.now.refund_sum)}` : '0', note: count(p.now, p.prev, (x) => x.refunds) },
  ]
}

// overviewView это сводка для экрана: плитки, дни с долей от лучшего дня и зависшие задачи.
export function overviewView(s: AdminStats) {
  const best = Math.max(1, ...s.days.map((d) => Math.abs(d.revenue)))
  return {
    tiles: [
      { title: 'Выручка', value: rub(s.revenue) },
      { title: 'Новые абоненты', value: String(s.new_users) },
      { title: 'Пробные', value: String(s.trials) },
      { title: 'Первые оплаты', value: String(s.first_paid) },
      { title: 'Активные подписки', value: String(s.active_subs) },
    ],
    days: s.days.map((d) => ({
      day: d.day,
      revenue: rub(d.revenue),
      refunded: d.refunded > 0 ? `возвраты ${rub(d.refunded)}` : '',
      share: Math.round((Math.abs(d.revenue) / best) * 100),
      negative: d.revenue < 0,
    })),
    pay: payView(s.pay),
    gateways: s.gateways.map((g) => ({ name: g.gateway, revenue: rub(g.revenue) })),
    stuck: s.stuck_tasks > 0 ? { count: s.stuck_tasks, users: s.stuck_users } : null,
  }
}
