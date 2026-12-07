import type { AdminGatewayName, AdminPayment } from '../lib/types.gen'
import { dt, rub } from './format'
import { payStatus } from './labels'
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
    status: payStatus[p.status] ?? p.status,
    tone: (p.status === 'paid' ? 'ok' : p.status === 'failed' ? 'danger' : p.status === 'pending' ? 'warn' : 'muted') as Tone,
    created: dt(p.created_at),
    paid: dt(p.paid_at),
    canConfirm: p.can_confirm,
    canRefund: p.can_refund,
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
