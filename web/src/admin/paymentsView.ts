import type { AdminGatewayName, AdminPayment } from '../lib/types.gen'
import { cap, dt, rub } from './format'
import { payStatus } from './labels'
import { longDay } from './overviewView'
import type { Tone } from './ui/Pill.svelte'

// payView это строка платежа для экрана. Можно ли подтвердить или вернуть платёж, решает сервер
// (can_confirm, can_refund по статусу, кассе и правам админа), название кассы тоже с сервера.
export function payView(p: AdminPayment) {
  return {
    id: p.id,
    userId: p.user_id,
    user: p.username ? '@' + p.username : 'абонент ' + p.user_id,
    gateway: p.gateway_title || p.gateway,
    amount: rub(p.amount),
    status: cap(payStatus[p.status] ?? p.status),
    tone: (p.status === 'paid' ? 'ok' : p.status === 'failed' ? 'danger' : p.status === 'pending' || p.status === 'review' ? 'warn' : 'muted') as Tone,
    created: dt(p.created_at),
    createdAt: p.created_at,
    kop: p.amount,
    pending: p.status === 'pending',
    paid: dt(p.paid_at),
    canConfirm: p.can_confirm,
    canRefund: p.can_refund,
    // Касса подтвердила другую сумму: почему платёж ждёт админа.
    review: p.status === 'review' ? 'Пришла не та сумма, деньги не зачислены' : '',
    // Частичные возвраты кассы: сколько вернули всего и когда последний. Зачисление они не отменяют.
    partRefund: p.part_refunded > 0 ? `Частично возвращено ${rub(p.part_refunded)} (${dt(p.part_refunded_at)})` : '',
  }
}

export type PayRow = ReturnType<typeof payView>

// gatewayOptions это фильтр касс из ответа сервера: «все кассы» и кассы по названию.
export function gatewayOptions(list: AdminGatewayName[]): { id: string; title: string }[] {
  return [{ id: '', title: 'Все кассы' }, ...list.map((g) => ({ id: g.name, title: g.title || g.name }))]
}

// refundQuestion это вопрос перед возвратом: сколько, кому и через какую кассу.
export function refundQuestion(p: PayRow): string {
  return `Вернуть ${p.amount} ${p.user} через «${p.gateway}»? С баланса абонента спишется зачисленное, если денег не хватит, сократится срок подписки.`
}

// Список платежей на экране «Деньги / Платежи»: период, группы по дням и ожидание кассы словами.

export type PayPeriod = 'today' | '7d' | '30d' | 'year'

const PERIOD_DAYS: Record<PayPeriod, number> = { today: 1, '7d': 7, '30d': 30, year: 365 }

/** Начало периода в поясе браузера, как его считает сводка: сегодня и ещё days-1 дней назад. */
export function periodFrom(p: PayPeriod, now: Date): string {
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() - PERIOD_DAYS[p] + 1).toISOString()
}

const two = (n: number) => String(n).padStart(2, '0')
const dayKey = (d: Date) => `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`

/** Время платежа в строке: «17:38». */
export function hhmm(iso: string): string {
  const d = new Date(iso)
  return `${two(d.getHours())}:${two(d.getMinutes())}`
}

/** Подпись дня группы: «Сегодня, 7 декабря» и день недели, для прошлого года с годом. */
export function dayTitle(day: string, now: Date): { title: string; hint: string } {
  const [y = 0, m = 1, d = 1] = day.split('-').map(Number)
  const date = new Date(y, m - 1, d)
  const back = Math.round((new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime() - date.getTime()) / 86_400_000)
  const long = longDay(day, y !== now.getFullYear())
  const week = date.toLocaleDateString('ru-RU', { weekday: 'long' })
  if (back === 0) return { title: `Сегодня, ${long}`, hint: week }
  if (back === 1) return { title: `Вчера, ${long}`, hint: week }
  return { title: long.charAt(0).toUpperCase() + long.slice(1), hint: week }
}

export interface PayGroup {
  key: string
  title: string
  hint: string
  rows: PayRow[]
  // Итог оплаченных за день, если день загружен целиком: дальше в списке есть день раньше или страниц больше нет.
  total: { count: number; sum: number } | null
}

/** Платежи по дням от свежих к старым. more: у списка есть ещё страница, последний день может быть неполным. */
export function byDay(items: AdminPayment[], now: Date, more: boolean): PayGroup[] {
  const groups: PayGroup[] = []
  const paid: Record<string, { count: number; sum: number }> = {}
  for (const p of items) {
    const key = dayKey(new Date(p.created_at))
    let g = groups.at(-1)
    if (!g || g.key !== key) {
      g = { key, ...dayTitle(key, now), rows: [], total: null }
      groups.push(g)
      paid[key] = { count: 0, sum: 0 }
    }
    g.rows.push(payView(p))
    if (p.status === 'paid') {
      paid[key]!.count++
      paid[key]!.sum += p.amount
    }
  }
  groups.forEach((g, i) => {
    if (i < groups.length - 1 || !more) g.total = paid[g.key]!
  })
  return groups
}
