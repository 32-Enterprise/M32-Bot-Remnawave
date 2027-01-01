import type { AdminWithdrawal, AdminWithdrawalCard } from '../lib/types.gen'
import { dt, rub } from './format'
import type { Tone } from './ui/Pill.svelte'
import { initialOf, nameOf, shortDate } from './usersView'

// Заявки абонентов на вывод денег за друзей. Что можно вывести и что делает решение, считает ядро: здесь подписи,
// цвет состояния и строка таблицы. Реквизиты в списке приходят маской, целиком только в карточке.

/** Состояния вкладками: фильтр /api/admin/withdrawals и подпись вкладки. Первыми ждущие решения. */
export const STATUSES: { id: string; title: string }[] = [
  { id: 'open', title: 'Ждут решения' },
  { id: 'paid', title: 'Выплачено' },
  { id: 'rejected', title: 'Отказано' },
  { id: 'canceled', title: 'Отменены' },
  { id: '', title: 'Все' },
]

/** Предел причины отказа, как в ядре (core.MaxRejectReason). */
export const MAX_REASON = 500

const STATE: Record<string, { text: string; tone: Tone }> = {
  open: { text: 'Ждёт решения', tone: 'warn' },
  paid: { text: 'Выплачено', tone: 'ok' },
  rejected: { text: 'Отказано', tone: 'danger' },
  canceled: { text: 'Отменена абонентом', tone: 'muted' },
}

/** Открытая заявка, которую владелец взял в выплату: абонент её уже не отменяет. */
const TAKEN: { text: string; tone: Tone } = { text: 'В выплате', tone: 'warn' }

/** Состояние заявки словом и цветом; открытая и взятая в выплату (taken) это «В выплате». Незнакомое остаётся
 *  как пришло. */
export function stateOf(status: string, taken = false): { text: string; tone: Tone } {
  if (status === 'open' && taken) return TAKEN
  return STATE[status] ?? { text: status, tone: 'muted' }
}

export function withdrawRow(w: AdminWithdrawal, now = new Date()) {
  const name = nameOf({ id: w.user_id, username: w.username, tg_id: w.tg_id, email: w.email })
  const st = stateOf(w.status, !!w.taken_at)
  return {
    id: w.id,
    userId: w.user_id,
    name,
    initial: initialOf(name, w.user_id),
    amount: rub(w.amount),
    details: w.details,
    status: st.text,
    tone: st.tone,
    open: w.status === 'open',
    created: shortDate(w.created_at, now),
  }
}

export type WithdrawRow = ReturnType<typeof withdrawRow>

/** Карточка заявки: строки «что и сколько», деньги абонента за друзей (бонусы на удержании отдельной строкой
 *  с датой, когда их можно вывести), причина и кто решил. taken: открытую заявку взяли в выплату, takenAt когда. */
export function withdrawCard(c: AdminWithdrawalCard) {
  const w = c.item
  const st = stateOf(w.status, !!w.taken_at)
  return {
    id: w.id,
    userId: w.user_id,
    name: nameOf({ id: w.user_id, username: w.username, tg_id: w.tg_id, email: w.email }),
    amount: rub(w.amount),
    details: w.details,
    status: st.text,
    tone: st.tone,
    open: w.status === 'open',
    taken: w.status === 'open' && !!w.taken_at,
    takenAt: w.taken_at ? dt(w.taken_at) : '',
    created: dt(w.created_at),
    decided: w.decided_at ? dt(w.decided_at) : '',
    reason: w.reason,
    by: w.admin_tg ? String(w.admin_tg) : '',
    money: [
      { label: 'Заработано на друзьях', value: rub(c.earned) },
      { label: 'Уже выплачено', value: rub(c.paid) },
      { label: 'Можно вывести ещё', value: rub(c.available) },
      ...(c.later > 0 ? [{ label: 'Станет доступно позже', value: `${rub(c.later)} с ${dt(c.later_at)}` }] : []),
      { label: 'На балансе', value: rub(c.balance) },
    ],
  }
}

/** Проверка причины отказа до запроса: пустая или длиннее предела. Пустая строка: всё в порядке. */
export function reasonError(reason: string): string {
  const n = [...reason.trim()].length
  if (!n) return 'Напишите причину: её увидит абонент'
  if (n > MAX_REASON) return `Причина длиннее ${MAX_REASON} знаков`
  return ''
}
