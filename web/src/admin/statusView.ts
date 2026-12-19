import { plural } from '../lib/texts'
import type { AdminMenu } from '../lib/types.gen'
import { num } from './overviewView'

// Строка под заголовком экрана о живом состоянии: «Сводка», «Абоненты», «Платежи», «Выводы». Части строки через
// запятую. Пока данных нет, строки нет (пустая строка), без слоганов на месте ожидания.

const count = (n: number, forms: string[]) => `${num(n)} ${plural(n, forms)}`

/** «18 активных подписок», ноль: «Активных подписок пока нет». */
function active(n: number): string {
  return n ? count(n, ['активная подписка', 'активные подписки', 'активных подписок']) : 'Активных подписок пока нет'
}

/** Сводка: активные подписки и сколько дел ждёт внимания (по числу плашек «Нужно внимание»). */
export function overviewStatus(subs: number | null, signals: number | null): string {
  if (subs === null || signals === null) return ''
  const deeds = signals ? count(signals, ['дело требует', 'дела требуют', 'дел требуют']) + ' внимания' : 'срочных дел нет'
  return `${active(subs)}, ${deeds}`
}

/** Абоненты: сколько подписок сейчас идёт. */
export function usersStatus(subs: number | null): string {
  return subs === null ? '' : active(subs)
}

/** Платежи: сколько касс включено (если право видеть кассы есть) и сколько платежей ждут ответа кассы. */
export function paymentsStatus(m: AdminMenu | null): string {
  if (!m || m.pending_payments === null) return ''
  const wait = count(m.pending_payments, ['платёж ждёт', 'платежа ждут', 'платежей ждут']) + ' ответа'
  if (!m.gateways) return m.pending_payments ? wait : 'Платежей без ответа нет'
  const on = m.gateways.on
  const head = on ? `${plural(on, ['Включена', 'Включены', 'Включено'])} ${count(on, ['касса', 'кассы', 'касс'])}` : 'Ни одна касса не включена'
  if (m.pending_payments) return `${head}, ${wait}`
  return on ? `${head}, платежей без ответа нет` : head
}

/** Выводы: сколько заявок ждут решения. */
export function withdrawalsStatus(open: number | null): string {
  if (open === null) return ''
  return open ? count(open, ['заявка ждёт', 'заявки ждут', 'заявок ждут']) + ' решения' : 'Новых заявок нет'
}
