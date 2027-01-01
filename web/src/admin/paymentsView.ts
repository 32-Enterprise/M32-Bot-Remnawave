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
    at: p.at,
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

// Список платежей на экране «Деньги / Платежи»: период, группы по дням и ожидание кассы словами. Границы периода,
// день платежа и «сегодня» считает сервер в поясе сводки, как сводку: здесь только подписи.

export type PayPeriod = 'today' | '7d' | '30d' | 'year'

/** Время платежа в строке, «17:38»: часы и минуты из времени сервера в поясе сводки (at со сдвигом пояса). */
export function hhmm(at: string): string {
  return at.slice(11, 16)
}

/** Подпись дня группы: «Сегодня, 7 декабря» и день недели, для прошлого года с годом. today это сегодня
 * по серверу, 2026-12-07. */
export function dayTitle(day: string, today: string): { title: string; hint: string } {
  const ymd = (s: string) => s.split('-').map(Number) as [number, number, number]
  const [y, m, d] = ymd(day)
  const [ty, tm, td] = ymd(today)
  const back = Math.round((Date.UTC(ty, tm - 1, td) - Date.UTC(y, m - 1, d)) / 86_400_000)
  const long = longDay(day, y !== ty)
  const week = new Date(y, m - 1, d).toLocaleDateString('ru-RU', { weekday: 'long' })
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

/** Платежи по дням от свежих к старым: день платежа с сервера (day), подписи от сегодня по серверу (today).
 * more: у списка есть ещё страница, последний день может быть неполным. */
export function byDay(items: AdminPayment[], today: string, more: boolean): PayGroup[] {
  const groups: PayGroup[] = []
  const paid: Record<string, { count: number; sum: number }> = {}
  for (const p of items) {
    const key = p.day
    let g = groups.at(-1)
    if (!g || g.key !== key) {
      g = { key, ...dayTitle(key, today), rows: [], total: null }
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
