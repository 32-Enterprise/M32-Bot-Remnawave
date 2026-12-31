import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminAttention, AdminSignal } from '../lib/types.gen'
import { age, signalView, sortSignals } from './attentionView'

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
    expect(v.tone).toBe('warn')
  })

  it('заявки на вывод: число, сумма, самая старая и кнопка к «Выводам»', () => {
    const v = signalView(signal({ kind: 'withdrawals', screen: 'withdrawals', count: 2, amount: 250000, since: '2026-01-01T12:00:00Z' }), now)
    expect(v.title).toBe('2 заявки на вывод ждут решения')
    expect(v.text.replace(/\s/g, ' ')).toBe('На 2 500 ₽. Самая старая ждёт 2 ч 14 мин.')
    expect(v.href).toBe('#/money/withdrawals')
    expect(v.tone).toBe('accent')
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
    expect(v.tone).toBe('accent')
  })

  it('зависшие задачи панели дают ссылки на абонентов, кнопка к первому', () => {
    const v = signalView(signal({ kind: 'stuck_tasks', screen: 'users', target: 'panel', count: 5, users: [5, 7] }), now)
    expect(v.title).toBe('5 задач панели зависли')
    expect(v.text).toContain('Панель не отвечает')
    expect(v.users).toEqual([
      { id: 5, href: '#/users/5' },
      { id: 7, href: '#/users/7' },
    ])
    expect(v.href).toBe('#/users/5')
  })

  it('зависшие письма, уведомления в Telegram и отмены звёзд называют свой вид, а не панель', () => {
    const view = (target: string, count: number) => signalView(signal({ kind: 'stuck_tasks', screen: 'users', target, count, users: [5] }), now)
    const mail = view('mail', 3)
    expect(mail.title).toBe('3 письма абонентам не уходят')
    expect(mail.text).toContain('почт')
    const tg = view('telegram', 3)
    expect(tg.title).toBe('3 уведомления в Telegram не уходят')
    expect(tg.text).toContain('Telegram')
    const stars = view('stars', 1)
    expect(stars.title).toBe('1 отмена автоплатежа звёздами не проходит')
    for (const v of [mail, tg, stars]) {
      expect(`${v.title} ${v.text}`).not.toMatch(/[Пп]анел/)
      expect(v.users).toEqual([{ id: 5, href: '#/users/5' }])
    }
  })

  it('поддержка без группы и контакта ведёт к контакту в «Настройках»', () => {
    const v = signalView(items[2]!, now)
    expect(v.title).toBe('Поддержка ведёт в тупик')
    expect(v.text).toContain('тема «Поддержка» выключена')
    expect(v.action).toBe('Указать контакт')
    expect(v.href).toBe('#/settings/support.contact')
  })

  it('почта без SMTP ведёт к пустой настройке в «Настройках»', () => {
    const host = signalView(signal({ kind: 'mail_no_smtp', screen: 'settings', target: 'mail.host' }), now)
    expect(host.title).toBe('Почта включена, но не настроена')
    expect(host.text).toBe('Не заполнен адрес SMTP-сервера: вход по почте скрыт, коды и письма абонентам не уходят.')
    expect(host.action).toBe('Заполнить')
    expect(host.href).toBe('#/settings/mail.host')
    const from = signalView(signal({ kind: 'mail_no_smtp', screen: 'settings', target: 'mail.from' }), now)
    expect(from.text).toContain('Не заполнен адрес отправителя')
    expect(from.href).toBe('#/settings/mail.from')
  })

  it('письма не уходят: сколько отказов подряд и с каких пор, кнопка к настройкам почты', () => {
    const v = signalView(signal({ kind: 'mail_failing', screen: 'settings', target: 'mail.host', count: 3, since: '2026-01-01T14:02:00Z' }), now)
    expect(v.title).toBe('Письма не уходят')
    expect(v.text).toBe(
      'Почта отказала 3 раза подряд, первый отказ 12 мин назад: коды входа по почте не доходят. Текст ошибки в теме «Ошибки» и в журнале, пункт пропадёт, когда уйдёт первое письмо.',
    )
    expect(v.action).toBe('Проверить почту')
    expect(v.href).toBe('#/settings/mail.host')
    expect(v.tone).toBe('danger')
  })

  it('пробный без сквадов ведёт к сквадам пробного в «Настройках»', () => {
    const v = signalView(signal({ kind: 'trial_no_squads', screen: 'settings', target: 'trial.squads' }), now)
    expect(v.title).toBe('Пробный не выдаётся')
    expect(v.text).toBe('Не выбраны сквады пробного: кнопки пробного у абонентов нет, пока сквады не выбраны.')
    expect(v.action).toBe('Выбрать сквады')
    expect(v.href).toBe('#/settings/trial.squads')
    expect(v.tone).toBe('warn')
  })

  it('группа уведомлений и техработы ведут на свои экраны в «Системе»', () => {
    const chat = signalView(items[1]!, now)
    expect(chat.title).toBe('Группа уведомлений не привязана')
    expect(chat.href).toBe('#/system/notifications')
    expect(chat.tone).toBe('warn')
    const off = signalView(items[3]!, now)
    expect(off.title).toBe('Включены техработы')
    expect(off.href).toBe('#/system/maintenance')
  })

  it('первая настройка: сколько шагов осталось и кнопка «Продолжить» на её экран', () => {
    const v = signalView(signal({ kind: 'setup', screen: 'setup', count: 3 }), now)
    expect(v.title).toBe('Первая настройка: осталось 3 шага')
    expect(v.text).toBe('Название, тарифы, касса, поддержка и проверка бота. Сделанное отмечается само.')
    expect(v.action).toBe('Продолжить')
    expect(v.href).toBe('#/setup')
    expect(v.icon).toBe('list')
    const title = (count: number) => signalView(signal({ kind: 'setup', screen: 'setup', count }), now).title
    expect(title(1)).toBe('Первая настройка: остался 1 шаг')
    expect(title(5)).toBe('Первая настройка: осталось 5 шагов')
  })

  it('тон плашки по срочности: опасность, внимание, цвет бренда', () => {
    const cases: [string, string][] = [
      ['gateway_no_keys', 'danger'],
      ['stuck_tasks', 'danger'],
      ['no_support', 'danger'],
      ['mail_no_smtp', 'danger'],
      ['mail_failing', 'danger'],
      ['pending_payments', 'warn'],
      ['no_chat', 'warn'],
      ['maintenance', 'warn'],
      ['trial_no_squads', 'warn'],
      ['requests', 'accent'],
      ['withdrawals', 'accent'],
      ['setup', 'accent'],
      ['новый_сигнал', 'warn'],
    ]
    for (const [kind, tone] of cases) expect(signalView(signal({ kind, screen: 'users' }), now).tone, kind).toBe(tone)
  })

  it('срочное сверху: опасность, потом внимание, потом цвет бренда, внутри тона порядок ядра', () => {
    const kinds = ['withdrawals', 'pending_payments', 'stuck_tasks', 'no_chat', 'requests', 'gateway_no_keys']
    const sorted = sortSignals(kinds.map((kind) => signalView(signal({ kind, screen: 'users', target: kind }), now)))
    expect(sorted.map((s) => s.key.split(':')[0])).toEqual(['stuck_tasks', 'gateway_no_keys', 'pending_payments', 'no_chat', 'withdrawals', 'requests'])
    expect(kinds[0]).toBe('withdrawals')
  })

  it('незнакомый сигнал не ломает экран', () => {
    const v = signalView(signal({ kind: 'new_thing', screen: 'overview', target: 'x' }), now)
    expect(v.key).toBe('new_thing:x')
    expect(v.action).toBe('Открыть')
    expect(v.href).toBe('#/overview')
  })
})
