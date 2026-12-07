import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminCampaignList, AdminCampaignReport, AdminMe } from '../lib/types.gen'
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
    expect(root.querySelectorAll('.stats .stat')).toHaveLength(6)
    button(root, 'Показать').click()
    await settle()
    expect(calls.at(-1)?.path).toBe(`/campaigns/${id}/report?from=2025-12-26&to=2026-01-01`)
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
