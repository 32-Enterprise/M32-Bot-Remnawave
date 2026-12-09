import { describe, expect, it } from 'vitest'
import type { AdminAuditList, AdminPaymentList, AdminUserCard } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { actionTitle, auditView, detailsText, hasTitle, ledgerReason, payStatus, targetText } from './labels'

describe('подписи журнала', () => {
  // Новое действие в ядре без подписи во фронте роняет этот тест: список берётся из эталона API (core.AuditActions).
  it('у каждого действия ядра есть подпись', () => {
    const actions = golden<AdminAuditList>('admin_audit').actions
    expect(actions.length).toBeGreaterThan(40)
    const missing = actions.filter((a) => !hasTitle(a))
    expect(missing).toEqual([])
    for (const a of actions) expect(actionTitle(a), a).not.toContain(a)
  })

  it('заявки и отказы раскрываются словами', () => {
    expect(actionTitle('request:tariff_save')).toBe('запрос на «Да»: цены тарифа')
    expect(actionTitle('reject:login')).toBe('отклонено «Нет»: вход в админку')
    expect(actionTitle('denied:tariff.save')).toBe('отказ по праву: тариф сохранён')
    expect(actionTitle('что-то новое')).toBe('что-то новое')
    expect(hasTitle('request:что-то')).toBe(false)
  })

  it('подробности словами, деньги рублями, над чем по-человечески', () => {
    const row = auditView(golden<AdminAuditList>('admin_audit').items[0]!)
    expect(row.action).toBe('выданы дни')
    expect(row.details).toBe('дней 30')
    expect(row.target).toBe('абонент 7')
    expect(detailsText({ amount: '-15000', comment: 'возврат', active: 'true' })).toBe('включён да, сумма −150,00 ₽, комментарий возврат')
    expect(detailsText({})).toBe('')
    expect(targetText('bot.menu')).toBe('bot.menu')
    expect(targetText('read_key:3')).toBe('ключ сервиса 3')
    expect(detailsText({ name: 'Север', server_ip: '198.51.100.7' })).toBe('название Север, адрес сервиса 198.51.100.7')
  })

  it('JSON в подробностях раскрыт, разметка Telegram убрана, длинное обрезано', () => {
    // Запрос на «Да» хранит правку объектом в details: на экране пары без скобок и кавычек.
    expect(detailsText({ details: '{"key":"stars.enabled","value":"true"}' })).toBe('настройка stars.enabled, значение да')
    const run = detailsText({ details: JSON.stringify({ total: 16, preview: '<b>Новые серверы</b>\nСкорость выше', hash: 'a'.repeat(120) }) })
    expect(run).not.toMatch(/[{}"<>]/)
    expect(run).toContain('Новые серверы Скорость выше')
    expect(run).toContain('всего 16')
    expect(run).toContain('…')
    expect(detailsText({ new: '{"btn.buy":{"style":"success"}}' })).toBe('стало btn.buy style success')
    expect(detailsText({ text: 'a &lt; b &amp; c' })).toBe('текст a < b & c')
    expect(targetText('')).toBe('—')
  })
})

describe('подписи денег', () => {
  it('статусы платежей и причины движения денег из эталонов', () => {
    for (const p of golden<AdminPaymentList>('admin_payments_list').items) expect(payStatus[p.status], p.status).toBeTruthy()
    const card = golden<AdminUserCard>('admin_user_card')
    for (const e of card.ledger) expect(ledgerReason[e.reason], e.reason).toBeTruthy()
    for (const p of card.payments) expect(payStatus[p.status], p.status).toBeTruthy()
  })
})
