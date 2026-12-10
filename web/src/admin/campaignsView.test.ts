import { describe, expect, it } from 'vitest'
import type { AdminCampaignList, AdminCampaignReport, AdminRefLeaders } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { campaignView, emptyCampaign, formToCampaign, refLeaderView, reportView } from './campaignsView'

describe('кампании на эталоне API', () => {
  it('строка списка: доля, ссылка и статус', () => {
    const c = golden<AdminCampaignList>('admin_campaigns').items[0]!
    const v = campaignView(c)
    expect(v.code).toBe('blog1')
    expect(v.percent).toBe('20 %')
    expect(v.link).toBe('https://t.me/test_bot?start=c_blog1')
    expect(v.active).toBe(true)
  })

  it('отчёт: выручка 10 000 ₽ и доля партнёра 2 000 ₽', () => {
    const v = reportView(golden<AdminCampaignReport>('admin_campaign_report'))
    expect(v.title).toContain('Блог про VPN')
    expect(Object.fromEntries(v.stats.map((t) => [t.label, t.value.replace(/\s/g, ' ')]))).toEqual({
      Запуски: '1',
      Новые: '1',
      Пробные: '0',
      Оплаты: '1',
      Выручка: '10 000,00 ₽',
      'Доля партнёра 20 %': '2 000,00 ₽',
    })
  })
})

describe('кто сколько привёл на эталоне API', () => {
  it('строка: абонент ником со ссылкой на карточку, пришло, купили, деньги и дни', () => {
    const [ivan, petr] = golden<AdminRefLeaders>('admin_referrals').items.map(refLeaderView)
    expect(ivan).toMatchObject({ name: '@ivan', href: '#/users/7', invited: '2', bought: '2', days: '7' })
    expect(ivan?.initial.letter).toBe('i')
    expect(ivan?.earned.replace(/\s/g, ' ')).toBe('100,00 ₽')
    expect(petr).toMatchObject({ name: '@petr', invited: '1', bought: '0', days: '0' })
  })

  it('без ника: Telegram ID, без Telegram: почта', () => {
    const row = golden<AdminRefLeaders>('admin_referrals').items[0]!
    expect(refLeaderView({ ...row, username: '' }).name).toBe('id4001')
    expect(refLeaderView({ ...row, username: '', tg_id: 0, email: 'a@b.ru' }).name).toBe('a@b.ru')
  })
})

describe('форма кампании', () => {
  const ok = { ...emptyCampaign(), code: 'blog1', name: 'Блог', percent: '20' }

  it('верные поля уходят в запрос', () => {
    expect(formToCampaign(ok)).toEqual({ ok: { code: 'blog1', name: 'Блог', partner_percent: 20 } })
  })

  it('плохие поля отклоняются на месте', () => {
    expect(formToCampaign({ ...ok, code: 'a b' })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, code: '' })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, code: 'a'.repeat(33) })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, name: '  ' })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, percent: '101' })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, percent: '-5' })).toHaveProperty('error')
    expect(formToCampaign({ ...ok, percent: '1.5' })).toHaveProperty('error')
  })
})
