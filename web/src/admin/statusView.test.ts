import { describe, expect, it } from 'vitest'
import type { AdminMenu } from '../lib/types.gen'
import { overviewStatus, paymentsStatus, usersStatus, withdrawalsStatus } from './statusView'

const menu = (m: Partial<AdminMenu>): AdminMenu => ({
  pending_payments: null,
  gateways: null,
  active_subs: null,
  broadcast_running: null,
  miniapp: null,
  maintenance: null,
  open_withdrawals: null,
  setup_left: null,
  ...m,
})

describe('строка статуса под заголовком', () => {
  it('Сводка: активные подписки и дела по числу плашек', () => {
    const cases: [string, number | null, number | null, string][] = [
      ['есть дела', 18, 2, '18 активных подписок, 2 дела требуют внимания'],
      ['одно дело', 21, 1, '21 активная подписка, 1 дело требует внимания'],
      ['пять дел', 3, 5, '3 активные подписки, 5 дел требуют внимания'],
      ['дел нет', 18, 0, '18 активных подписок, срочных дел нет'],
      ['подписок нет', 0, 0, 'Активных подписок пока нет, срочных дел нет'],
      ['подписки грузятся', null, 2, ''],
      ['дела грузятся', 18, null, ''],
    ]
    for (const [name, active, signals, want] of cases) expect(overviewStatus(active, signals), name).toBe(want)
  })

  it('Абоненты: активные подписки', () => {
    const cases: [number | null, string][] = [
      [18, '18 активных подписок'],
      [1, '1 активная подписка'],
      [1234, '1 234 активные подписки'],
      [0, 'Активных подписок пока нет'],
      [null, ''],
    ]
    for (const [active, want] of cases) expect(usersStatus(active).replace(/\s/g, ' '), String(active)).toBe(want)
  })

  it('Платежи: включённые кассы и платежи без ответа', () => {
    const cases: [string, Partial<AdminMenu>, string][] = [
      ['ждут', { pending_payments: 2, gateways: { on: 3, all: 9 } }, 'Включены 3 кассы, 2 платежа ждут ответа'],
      ['одна касса', { pending_payments: 1, gateways: { on: 1, all: 9 } }, 'Включена 1 касса, 1 платёж ждёт ответа'],
      ['пять касс', { pending_payments: 0, gateways: { on: 5, all: 9 } }, 'Включено 5 касс, платежей без ответа нет'],
      ['касс нет', { pending_payments: 0, gateways: { on: 0, all: 9 } }, 'Ни одна касса не включена'],
      ['касс нет, но ждут', { pending_payments: 4, gateways: { on: 0, all: 9 } }, 'Ни одна касса не включена, 4 платежа ждут ответа'],
      ['касс не видно без права', { pending_payments: 7 }, '7 платежей ждут ответа'],
      ['без права и без ожидания', { pending_payments: 0 }, 'Платежей без ответа нет'],
      ['не загрузилось', {}, ''],
    ]
    for (const [name, m, want] of cases) expect(paymentsStatus(menu(m)), name).toBe(want)
    expect(paymentsStatus(null)).toBe('')
  })

  it('Выводы: заявки, которые ждут решения', () => {
    const cases: [number | null, string][] = [
      [2, '2 заявки ждут решения'],
      [1, '1 заявка ждёт решения'],
      [11, '11 заявок ждут решения'],
      [0, 'Новых заявок нет'],
      [null, ''],
    ]
    for (const [open, want] of cases) expect(withdrawalsStatus(open), String(open)).toBe(want)
  })

  it('части строки через запятую, без «·»', () => {
    const all = [overviewStatus(18, 2), paymentsStatus(menu({ pending_payments: 2, gateways: { on: 3, all: 9 } }))]
    for (const s of all) expect(s).not.toContain('·')
  })
})
