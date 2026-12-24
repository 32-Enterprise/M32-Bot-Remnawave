import { describe, expect, it } from 'vitest'
import type { AdminUserCard, AdminUserList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { cardView } from './userCardView'
import { daysTo, relLong, relShort, rowView, shortDate, statusOf } from './usersView'
import { parseRub, rub } from './format'
import { label, ledgerReason } from './labels'

describe('абоненты на эталонах API', () => {
  it('строка поиска', () => {
    const list = golden<AdminUserList>('admin_users_list')
    const v = list.items.map((r) => rowView(r))
    expect(v.length).toBeGreaterThan(0)
    const ivan = v.find((r) => r.name === '@ivan')
    expect(ivan?.status).toBe('Активна')
    expect(ivan?.hint).toBe('2001')
    expect(ivan?.balance).toMatch(/₽$/)
    expect(list.items.every((r) => r.id > 0)).toBe(true)
  })

  it('карточка с устройствами', () => {
    const v = cardView(golden<AdminUserCard>('admin_user_card'))
    expect(v.title).toBe('@ivan')
    expect(v.ids).toEqual(['ID 2001'])
    expect(v.sub?.tariff).toBe('Месяц')
    expect(v.devices).toEqual([{ id: 'hw-1', name: 'hw-1', note: '', icon: 'phone' }])
    expect(v.devicesNote).toBe('')
  })

  it('откуда пришёл: кампания, приглашение или сам', () => {
    const c = golden<AdminUserCard>('admin_user_card')
    expect(cardView(c).came).toBe('сам, без ссылки')
    expect(cardView({ ...c, referrer_tg: 5001 }).came).toBe('по приглашению')
    expect(cardView({ ...c, referrer_tg: 5001, campaign_id: 2, campaign: 'TikTok' }).came).toBe('по ссылке «TikTok»')
    expect(cardView({ ...c, campaign_id: 7, campaign: '' }).came).toBe('по ссылке «кампания 7»')
  })

  it('панель не ответила', () => {
    const c = golden<AdminUserCard>('admin_user_card')
    const v = cardView({ ...c, devices_ok: false, devices: [] })
    expect(v.devices).toBeNull()
    expect(v.devicesNote).toBe('Панель не ответила')
  })
})

describe('подписка в карточке: смена, докупка, перенос', () => {
  it('ждущая смена тарифа и докупленное', () => {
    const v = cardView(golden<AdminUserCard>('admin_user_card_extras')).sub!
    expect(v.queued).toMatch(/^Год, 365 дн., .* уже списано$/)
    expect(v.extras).toHaveLength(2)
    expect(v.extras[0]).toMatch(/^трафик \+10 ГБ до /)
    expect(v.extras[1]).toBe('устройства +2')
    expect(v.imported).toBe('')
  })

  it('перенесённая подписка с лимитами из панели', () => {
    const v = cardView(golden<AdminUserCard>('admin_user_card_imported')).sub!
    expect(v.imported).toBe('перенесён из панели (old_moved): 50 ГБ, устройств 3')
    expect(v.traffic).toBe('50 ГБ')
    expect(v.queued).toBe('')
    expect(v.extras).toEqual([])
  })

  it('обычная подписка без пометок', () => {
    const v = cardView(golden<AdminUserCard>('admin_user_card')).sub!
    expect([v.queued, v.imported, v.extras.length]).toEqual(['', '', 0])
  })
})

describe('деньги', () => {
  it('копейки в рубли и обратно', () => {
    expect(rub(12345)).toBe('123,45 ₽')
    expect(rub(-5)).toBe('−0,05 ₽')
    expect(parseRub('100')).toBe(10000)
    expect(parseRub('100,5')).toBe(10050)
    expect(parseRub('-20.25')).toBe(-2025)
    expect(parseRub('много')).toBeNull()
    expect(parseRub('1.234')).toBeNull()
    expect(parseRub('')).toBeNull()
  })
})

describe('мягкий доступ в карточке', () => {
  it('показывает конец мягкого доступа, иначе пусто', () => {
    const card = golden<AdminUserCard>('admin_user_card')
    expect(cardView(card).sub!.grace).toBe('')
    const withGrace = { ...card, sub: { ...card.sub!, grace_until: '2026-03-13T12:00:00Z' } }
    expect(cardView(withGrace).sub!.grace).toContain('13')
  })
})

describe('автоплатёж в карточке', () => {
  const base = golden<AdminUserCard>('admin_user_card')

  it('без согласий: пусто и кнопки нет', () => {
    const v = cardView(base)
    expect(v.consents).toEqual([])
    expect(v.hasLiveConsent).toBe(false)
  })

  it('живое и отозванное согласие', () => {
    const consent = (over: Partial<AdminUserCard['consents'][number]>) => ({
      id: 1, status: 'active', why: '', gateway: 'yookassa', tariff_id: 1, days: 30, amount: 25000, terms: 'условия', fails: 0,
      created_at: '2026-03-10T12:00:00Z', revoked_at: null, ...over,
    })
    const v = cardView({ ...base, consents: [consent({ id: 2, status: 'paused', why: 'price' }), consent({ id: 1, status: 'revoked', revoked_at: '2026-03-11T12:00:00Z' })] })
    expect(v.consents[0]?.title).toContain('приостановлено (цена изменилась)')
    expect(v.consents[0]?.title).toContain('250')
    expect(v.consents[0]?.terms).toBe('условия')
    expect(v.consents[1]?.when).toContain('отозвано')
    expect(v.hasLiveConsent).toBe(true)
    expect(cardView({ ...base, consents: [consent({ status: 'revoked', revoked_at: '2026-03-11T12:00:00Z' })] }).hasLiveConsent).toBe(false)
  })
})

describe('подписи вместо кодов в карточке', () => {
  it('причины денег, кассы, статусы платежей и действия журнала словами', () => {
    const c = golden<AdminUserCard>('admin_user_card')
    const pay = { id: 3, user_id: 7, username: 'ivan', gateway: 'manual', amount: 10000, status: 'pending', created_at: '2026-01-01T12:00:00Z',
      paid_at: null, gateway_title: 'Перевод по реквизитам', can_confirm: true, can_refund: false }
    const v = cardView({ ...c, payments: [pay] })
    expect(v.ledger.map((e) => e.reason)).toEqual(['покупка', 'правка админом'])
    expect(v.ledger[0]?.minus).toBe(true)
    expect(v.payments[0]).toMatchObject({ gateway: 'Перевод по реквизитам', status: 'ожидает' })
    expect(v.audit[0]?.action).toBe('правка баланса')
    expect(v.lang).toBe('русский')
    expect(v.plates.map((p) => p.text)).toEqual(['Активна', 'с января 2026'])
  })

  it('у каждой причины движения денег из ядра есть подпись, незнакомый код как есть', () => {
    // core/types.go: Reason*
    for (const r of ['topup', 'buy', 'promo', 'referral', 'admin', 'refund', 'import']) expect(ledgerReason[r], r).toBeTruthy()
    expect(label(ledgerReason, 'новое')).toBe('новое')
  })
})

describe('срок и состояние в списке', () => {
  const now = new Date(2026, 11, 8, 15, 0)

  it('дни до срока по календарю, коротко и словами', () => {
    expect(daysTo(new Date(2026, 11, 9, 1, 0).toISOString(), now)).toBe(1)
    expect(daysTo(new Date(2026, 11, 8, 23, 0).toISOString(), now)).toBe(0)
    expect(daysTo(new Date(2026, 10, 29).toISOString(), now)).toBe(-9)
    expect([0, 1, -1, 12, -9].map(relShort)).toEqual(['сегодня', 'завтра', 'вчера', '12 дн', '9 дн назад'])
    expect([403, 2, -3, 1].map(relLong)).toEqual(['ещё 403 дня', 'ещё 2 дня', 'кончилась 3 дня назад', 'кончается завтра'])
  })

  it('дата без года в этом году и с годом в другом', () => {
    expect(shortDate(new Date(2026, 0, 6).toISOString(), now)).toBe('6 янв')
    expect(shortDate(new Date(2028, 0, 14).toISOString(), now)).toBe('14 янв 2028')
  })

  it('бан главнее подписки, скорый конец предупреждением', () => {
    expect(statusOf('active', true, 100)).toEqual({ text: 'Бан', tone: 'danger' })
    expect(statusOf('active', false, 2)).toEqual({ text: 'Истекает', tone: 'warn' })
    expect(statusOf('active', false, 30)).toEqual({ text: 'Активна', tone: 'ok' })
    expect(statusOf('trial', false, 1)).toEqual({ text: 'Пробная', tone: 'info' })
    expect(statusOf('expired', false, -3)).toEqual({ text: 'Истекла', tone: 'muted' })
    expect(statusOf('none', false, null)).toEqual({ text: 'Нет подписки', tone: 'muted' })
  })

  it('строка с близким сроком отмечена, ноль на балансе приглушён', () => {
    const base = golden<AdminUserList>('admin_users_list').items[1]!
    const r = rowView({ ...base, expires_at: new Date(2026, 11, 9, 12).toISOString(), balance: 0 }, now)
    expect([r.status, r.till, r.rel, r.soon, r.zero]).toEqual(['Истекает', '9 дек', 'завтра', true, true])
  })
})

describe('карточка: шапка и полоса срока', () => {
  it('ещё сколько дней и доля оставшегося срока', () => {
    const c = golden<AdminUserCard>('admin_user_card')
    const v = cardView(c, new Date('2026-01-16T12:00:00Z'))
    expect(v.sub?.left).toBe('ещё 15 дней')
    expect(v.sub?.share).toBe(0.5)
    expect(v.plates[0]).toEqual({ text: 'Активна', tone: 'ok' })
  })
})
