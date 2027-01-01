import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminOverview, AdminPayment, AdminPaymentList } from '../lib/types.gen'
import Payments from './Payments.svelte'
import { button, fakeServer, settle, showScreen, unmountScreen } from './testServer'

afterEach(() => unmountScreen())

const list = golden<AdminPaymentList>('admin_payments_list')
const overview = golden<AdminOverview>('admin_overview')
const wait = (id: number): AdminPayment => ({ ...list.items[0]!, id, amount: 10000 })

// Группа «Ждут ответа кассы» во вкладке «Все»: число и сумма всех ждущих с сервера, а не первой страницы,
// и до ждущих за первой страницей можно дойти.
describe('«Платежи»: ждущие за первой страницей', () => {
  it('заголовок группы по всем ждущим, «Ещё» подгружает следующую страницу ждущих', async () => {
    const first = Array.from({ length: 50 }, (_, i) => wait(1000 - i))
    const total = { count: 51, amount: 510000 }
    const calls = fakeServer({
      'GET /payments': (_: unknown, path: string) => {
        if (!path.startsWith('/payments?status=pending')) return { ...list, items: [] }
        if (path.includes('cursor=951')) return { ...list, items: [wait(900)], next: 0, total }
        return { ...list, items: first, next: 951, total }
      },
      'GET /overview': overview,
    })
    const root = await showScreen(Payments)
    expect(root.querySelector('tr.grp.wait')?.textContent?.replace(/\s/g, ' ')).toContain('51 на 5 100 ₽')
    expect(root.querySelectorAll('tr.pr.pend')).toHaveLength(50)
    button(root, 'Ещё 1').click()
    await settle()
    expect(calls.map((c) => c.path)).toContain('/payments?status=pending&cursor=951')
    expect(root.querySelectorAll('tr.pr.pend')).toHaveLength(51)
    expect([...root.querySelectorAll('tr.pr.pend .no')].map((n) => n.textContent)).toContain('900')
  })
})
