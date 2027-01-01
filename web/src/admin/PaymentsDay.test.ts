import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminOverview, AdminPaymentList } from '../lib/types.gen'
import Payments from './Payments.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen, type Call } from './testServer'

afterEach(() => unmountScreen())

const list = golden<AdminPaymentList>('admin_payments_list')
const overview = golden<AdminOverview>('admin_overview')
// Запросы самого списка, без отдельного запроса группы ждущих.
const main = (calls: Call[]) => calls.map((c) => c.path).filter((p) => p.startsWith('/payments') && !p.startsWith('/payments?status=pending'))

// Под кнопкой периода список и цифры сводки считают один отрезок: период уходит серверу словом, границы, день
// платежа и «сегодня» сервер считает в поясе сводки, а не браузер.
describe('«Платежи»: период по поясу сводки', () => {
  it('«Сегодня» уходит словом, без момента из пояса браузера', async () => {
    const calls = fakeServer({ 'GET /payments': list, 'GET /overview': overview })
    const root = await showScreen(Payments)
    button(root, 'Сегодня').click()
    await settle()
    const last = main(calls).at(-1)!
    expect(last).toContain('period=today')
    expect(last).not.toContain('from=')
  })

  it('дни таблицы и подписи «Сегодня» и «Вчера» от сервера: оплата по дню оплаты', async () => {
    const paid = { ...list.items[0]!, status: 'paid', can_confirm: false }
    const late = { ...paid, id: 71, created_at: '2026-12-19T18:00:00Z', paid_at: '2026-12-20T07:00:00Z', at: '2026-12-20T07:00:00Z', day: '2026-12-20' }
    const older = { ...paid, id: 70, created_at: '2026-12-19T10:00:00Z', paid_at: '2026-12-19T10:05:00Z', at: '2026-12-19T10:05:00Z', day: '2026-12-19' }
    fakeServer({
      'GET /payments': (_: unknown, path: string) => (path.startsWith('/payments?status=pending') ? { ...list, items: [] } : { ...list, items: [late, older], today: '2026-12-20' }),
      'GET /overview': overview,
    })
    const root = await showScreen(Payments)
    const groups = [...root.querySelectorAll('tr.grp')].map((g) => g.textContent ?? '')
    expect(groups).toHaveLength(2)
    expect(groups[0]).toContain('Сегодня, 20 декабря')
    expect(groups[1]).toContain('Вчера, 19 декабря')
  })
})
