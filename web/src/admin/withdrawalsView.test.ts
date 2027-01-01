import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminWithdrawalCard, AdminWithdrawalList } from '../lib/types.gen'
import { dt } from './format'
import { reasonError, stateOf, STATUSES, withdrawCard, withdrawRow } from './withdrawalsView'

const list = golden<AdminWithdrawalList>('admin_withdrawals_list')
const plain = (s: string) => s.replace(/\s/g, ' ')

describe('заявки на вывод', () => {
  it('первыми ждущие решения, у каждого состояния слово и цвет', () => {
    expect(STATUSES.map((s) => s.id)).toEqual(['open', 'paid', 'rejected', 'canceled', ''])
    expect(['open', 'paid', 'rejected', 'canceled'].map((s) => `${stateOf(s).tone}:${stateOf(s).text}`)).toEqual([
      'warn:Ждёт решения',
      'ok:Выплачено',
      'danger:Отказано',
      'muted:Отменена абонентом',
    ])
    expect(stateOf('lost').text).toBe('lost')
  })

  it('строка списка: абонент, сумма рублями, реквизиты как пришли маской', () => {
    const r = withdrawRow(list.items[1]!, new Date('2026-03-01T00:00:00Z'))
    expect(plain(r.amount)).toBe('1 500,00 ₽')
    expect(r).toMatchObject({ name: '@user3001', details: '•••• 1234', status: 'Ждёт решения', open: true })
    expect(r.created).toBe('1 янв')
  })

  it('карточка: реквизиты целиком и деньги абонента за друзей', () => {
    const c: AdminWithdrawalCard = {
      item: { ...list.items[1]!, details: 'Карта 0000 0000 0000 1234', status: 'rejected', reason: 'нет банка', admin_tg: 1, decided_at: '2026-01-02T10:00:00Z' },
      earned: 300000,
      paid: 100000,
      pending: 0,
      available: 200000,
      balance: 250000,
      later: 0,
      later_at: null,
    }
    const v = withdrawCard(c)
    expect(v.details).toBe('Карта 0000 0000 0000 1234')
    expect(v).toMatchObject({ status: 'Отказано', open: false, reason: 'нет банка', by: '1' })
    expect(v.money.map((m) => plain(m.value))).toEqual(['3 000,00 ₽', '1 000,00 ₽', '2 000,00 ₽', '2 500,00 ₽'])
  })

  it('взятая в выплату: «В выплате» в строке и в карточке, с датой взятия', () => {
    const item = { ...list.items[1]!, taken_at: '2026-01-02T09:00:00Z' }
    expect(`${stateOf('open', true).tone}:${stateOf('open', true).text}`).toBe('warn:В выплате')
    expect(stateOf('paid', true).text).toBe('Выплачено')
    expect(withdrawRow(item)).toMatchObject({ status: 'В выплате', open: true })
    const c: AdminWithdrawalCard = { item, earned: 300000, paid: 0, pending: 150000, available: 0, balance: 150000, later: 0, later_at: null }
    expect(withdrawCard(c)).toMatchObject({ status: 'В выплате', open: true, taken: true, takenAt: dt('2026-01-02T09:00:00Z') })
    expect(withdrawCard({ ...c, item: list.items[1]! })).toMatchObject({ status: 'Ждёт решения', taken: false, takenAt: '' })
  })

  it('карточка: бонусы на удержании отдельной строкой с датой', () => {
    const c: AdminWithdrawalCard = {
      item: list.items[1]!,
      earned: 300000,
      paid: 0,
      pending: 150000,
      available: 0,
      balance: 150000,
      later: 150000,
      later_at: '2026-01-15T10:00:00Z',
    }
    const rows = withdrawCard(c).money
    const later = rows.find((m) => m.label === 'Станет доступно позже')
    expect(plain(later?.value ?? '')).toBe(plain(`1 500,00 ₽ с ${dt('2026-01-15T10:00:00Z')}`))
    expect(rows.map((m) => m.label)).toEqual(['Заработано на друзьях', 'Уже выплачено', 'Можно вывести ещё', 'Станет доступно позже', 'На балансе'])
  })

  it('причина отказа обязательна и не длиннее 500 знаков', () => {
    expect(reasonError('  ')).not.toBe('')
    expect(reasonError('я'.repeat(501))).not.toBe('')
    expect(reasonError('я'.repeat(500))).toBe('')
  })
})
