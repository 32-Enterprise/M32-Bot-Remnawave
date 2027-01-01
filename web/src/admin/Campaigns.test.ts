import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminCampaignList, AdminCampaignReport, AdminMe, AdminRefLeaders } from '../lib/types.gen'
import Campaigns from './Campaigns.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(unmountScreen)

function server() {
  const list = golden<AdminCampaignList>('admin_campaigns')
  const report = golden<AdminCampaignReport>('admin_campaign_report')
  const id = list.items[0]!.id
  const calls = fakeServer({
    'GET /campaigns': list,
    'GET /referrals': golden<AdminRefLeaders>('admin_referrals'),
    [`GET /campaigns/${id}/report`]: (_: unknown, path: string) => {
      const q = new URLSearchParams(path.split('?')[1] ?? '')
      return { ...report, from: q.get('from') ?? '2025-12-26', to: q.get('to') ?? '2026-01-01' }
    },
  })
  return { calls, id }
}

describe('экран «Кампании»', () => {
  it('отчёт: первый раз период считает сервер, потом поля несут его даты', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const { calls, id } = server()
    const root = await showScreen(Campaigns)
    button(root, 'Отчёт').click()
    await settle()
    expect(calls.at(-1)?.path).toBe(`/campaigns/${id}/report`)
    expect((root.querySelector('#cf') as HTMLInputElement).value).toBe('2025-12-26')
    expect(root.querySelectorAll('.figures > div')).toHaveLength(6)
    button(root, 'Показать').click()
    await settle()
    expect(calls.at(-1)?.path).toBe(`/campaigns/${id}/report?from=2025-12-26&to=2026-01-01`)
  })

  it('кто сколько привёл: отдельный раздел под кампаниями, абонент ведёт в карточку', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const { calls } = server()
    const root = await showScreen(Campaigns)
    expect(calls.map((c) => c.path)).toContain('/referrals')
    const refs = root.querySelector('section.refs')!
    expect(refs.querySelector('h2')?.textContent).toBe('Кто сколько привёл')
    const rows = [...refs.querySelectorAll('tbody tr')].map((tr) => [...tr.querySelectorAll('td')].map((td) => td.textContent?.replace(/\s/g, ' ').trim()))
    expect(rows).toEqual([
      ['i@ivan', '2', '2', '100,00 ₽', '7'],
      ['p@petr', '1', '0', '0,00 ₽', '0'],
    ])
    expect(refs.querySelector('a.who')?.getAttribute('href')).toBe('#/users/7')
  })

  it('без права promo нет кнопок создания и выключения', async () => {
    session.me = { ...golden<AdminMe>('admin_me_helper'), perms: ['stats'] }
    server()
    const root = await showScreen(Campaigns)
    const texts = [...root.querySelectorAll('button')].map((b) => b.textContent?.trim())
    expect(texts).not.toContain('Новая кампания')
    expect(texts).not.toContain('Выключить')
    expect(texts).toContain('Отчёт')
  })
})
