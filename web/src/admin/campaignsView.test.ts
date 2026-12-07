import { describe, expect, it } from 'vitest'
import type { AdminCampaignList, AdminCampaignReport } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { campaignView, emptyCampaign, formToCampaign, reportView } from './campaignsView'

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
