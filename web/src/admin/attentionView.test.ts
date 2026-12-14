import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminAttention, AdminSignal } from '../lib/types.gen'
import { age, signalView } from './attentionView'

const items = golden<AdminAttention>('admin_attention').items
const now = new Date('2026-01-01T14:14:00Z')
const signal = (s: Partial<AdminSignal>): AdminSignal => ({ kind: '', screen: '', target: '', title: '', count: 1, amount: 0, since: null, users: [], ...s })

describe('пункты «Нужно внимание»', () => {
  it('сколько ждёт: минуты, часы с минутами, дни', () => {
    expect(age(null, now)).toBe('')
    expect(age('2026-01-01T14:02:00Z', now)).toBe('12 мин')
    expect(age('2026-01-01T12:00:00Z', now)).toBe('2 ч 14 мин')
    expect(age('2026-01-01T11:14:00Z', now)).toBe('3 ч')
    expect(age('2025-12-29T10:00:00Z', now)).toBe('3 дн')
    expect(age('2026-01-01T15:00:00Z', now)).toBe('0 мин')
  })

  it('ждущие платежи: число, сумма, самый старый и кнопка к ждущим на новом месте', () => {
    const v = signalView(items[0]!, now)
    expect(v.title).toBe('2 платежа ждут ответа кассы')
    expect(v.text).toBe('На 400 ₽. Самый старый ждёт 2 ч 14 мин.')
    expect(v.action).toBe('Проверить')
    expect(v.href).toBe('#/money/payments/pending')
    expect(v.warn).toBe(true)
  })

  it('заявки на вывод: число, сумма, самая старая и кнопка к «Выводам»', () => {
    const v = signalView(signal({ kind: 'withdrawals', screen: 'withdrawals', count: 2, amount: 250000, since: '2026-01-01T12:00:00Z' }), now)
    expect(v.title).toBe('2 заявки на вывод ждут решения')
    expect(v.text.replace(/\s/g, ' ')).toBe('На 2 500 ₽. Самая старая ждёт 2 ч 14 мин.')
    expect(v.href).toBe('#/money/withdrawals')
    expect(v.warn).toBe(true)
  })

  it('касса без ключей открывает «Кассы» на этой кассе', () => {
    const v = signalView(signal({ kind: 'gateway_no_keys', screen: 'gateways', target: 'pally', title: 'Pally' }), now)
    expect(v.title).toBe('Касса Pally без ключей')
    expect(v.action).toBe('Добавить ключи')
    expect(v.href).toBe('#/money/gateways/pally')
  })

  it('заявки называют первую по виду и ведут в «Команду»', () => {
    const v = signalView(signal({ kind: 'requests', screen: 'team', target: 'bot_token', count: 2, since: '2026-01-01T14:00:00Z' }), now)
    expect(v.title).toBe('2 заявки ждут «Да»')
    expect(v.text).toContain('токен бота, ждёт 14 мин')
    expect(v.href).toBe('#/system/team')
    expect(v.warn).toBe(false)
  })

  it('зависшие задачи дают ссылки на абонентов, кнопка к первому', () => {
    const v = signalView(signal({ kind: 'stuck_tasks', screen: 'users', count: 5, users: [5, 7] }), now)
    expect(v.title).toBe('5 задач панели зависли')
    expect(v.users).toEqual([
      { id: 5, href: '#/users/5' },
      { id: 7, href: '#/users/7' },
    ])
    expect(v.href).toBe('#/users/5')
  })

  it('поддержка без группы и контакта ведёт к контакту в «Настройках»', () => {
    const v = signalView(items[2]!, now)
    expect(v.title).toBe('Поддержка ведёт в тупик')
    expect(v.text).toContain('тема «Поддержка» выключена')
    expect(v.action).toBe('Указать контакт')
    expect(v.href).toBe('#/settings/support.contact')
  })

  it('группа уведомлений и техработы ведут на свои экраны в «Системе»', () => {
    const chat = signalView(items[1]!, now)
    expect(chat.title).toBe('Группа уведомлений не привязана')
    expect(chat.href).toBe('#/system/notifications')
    expect(chat.warn).toBe(false)
    const off = signalView(items[3]!, now)
    expect(off.title).toBe('Включены техработы')
    expect(off.href).toBe('#/system/maintenance')
  })

  it('незнакомый сигнал не ломает экран', () => {
    const v = signalView(signal({ kind: 'new_thing', screen: 'overview', target: 'x' }), now)
    expect(v.key).toBe('new_thing:x')
    expect(v.action).toBe('Открыть')
    expect(v.href).toBe('#/overview')
  })
})
