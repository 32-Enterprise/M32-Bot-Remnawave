import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMenu, AdminOverview, AdminPaymentList } from '../lib/types.gen'
import { menuLive } from './menuState.svelte'
import Payments from './Payments.svelte'
import { shell } from './ui/shell.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'

afterEach(() => {
  unmountScreen()
  menuLive.data = null
})

const list = golden<AdminPaymentList>('admin_payments_list')
const overview = golden<AdminOverview>('admin_overview')
const paid = { ...list.items[0]!, id: 70, status: 'paid', can_confirm: false, can_refund: false }
const lists = (calls: string[]) => calls.filter((p) => p.startsWith('/payments'))
// Запросы самого списка, без отдельного запроса группы ждущих.
const main = (calls: string[]) => lists(calls).filter((p) => !p.startsWith('/payments?status=pending'))

describe('экран «Платежи»', () => {
  it('под заголовком включённые кассы и платежи без ответа', async () => {
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), pending_payments: 2, gateways: { on: 3, all: 9 } }
    fakeServer({ 'GET /payments': list, 'GET /overview': overview })
    await showScreen(Payments)
    expect(shell.head?.note).toBe('Включены 3 кассы, 2 платежа ждут ответа')
  })

  it('ждущие ответа кассы отдельной группой сверху, ниже дни без них; сигнал ожидания в одном месте', async () => {
    menuLive.data = golden<AdminMenu>('admin_menu')
    const calls = fakeServer({
      'GET /payments': (_: unknown, path: string) => (path.includes('status=pending') ? list : { ...list, items: [paid, ...list.items] }),
      'GET /overview': overview,
    })
    const root = await showScreen(Payments)
    const groups = [...root.querySelectorAll('tr.grp')]
    expect(groups[0]?.classList.contains('wait')).toBe(true)
    expect(groups[0]?.textContent).toContain('Ждут ответа кассы')
    expect(root.querySelectorAll('tr.pr.pend')).toHaveLength(list.items.length)
    expect(root.querySelectorAll('tr.pr')).toHaveLength(list.items.length + 1)
    // Ждущий платёж меткой своего цвета, строка без подкраски.
    expect(root.querySelector('tr.pend .pill.warn')?.textContent).toMatch(/^ждёт /)
    // Цифры периода из сводки, по умолчанию 30 дней: выручка, оплаты, средний чек, без плитки ждущих.
    expect(calls.map((c) => c.path)).toContain('/overview?period=30d')
    expect([...root.querySelectorAll('.stat-row .lbl')].map((l) => l.textContent)).toEqual(['Выручка', 'Оплаты', 'Средний чек'])
    // Ждущие только группой: ни числа на вкладке, ни кнопки в шапке, фраза одна.
    expect(root.querySelectorAll('[role=tab] .count')).toHaveLength(0)
    expect((root.textContent ?? '').split('Ждут ответа кассы').length - 1).toBe(1)
    expect(root.querySelector('.ph-a button.primary')).toBeNull()
    const tab = [...root.querySelectorAll<HTMLButtonElement>('[role=tab]')].find((t) => t.textContent === 'Ждут кассы')!
    tab.click()
    await settle()
    expect(lists(calls.map((c) => c.path)).at(-1)).toMatch(/^\/payments\?status=pending&from=/)
    expect(root.querySelector('tr.grp.wait')).toBeNull()
  })

  it('период и касса уходят фильтрами, свой период дат главнее кнопок', async () => {
    const calls = fakeServer({ 'GET /payments': list, 'GET /overview': overview })
    const root = await showScreen(Payments)
    button(root, 'Сегодня').click()
    await settle()
    expect(calls.map((c) => c.path)).toContain('/overview?period=today')
    type(root.querySelector('select[aria-label="Касса"]') as HTMLSelectElement, 'stars')
    await settle()
    expect(main(calls.map((c) => c.path)).at(-1)).toMatch(/gateway=stars/)
    type(root.querySelector('input[aria-label="С даты"]') as HTMLInputElement, '2026-01-01')
    await settle()
    expect(main(calls.map((c) => c.path)).at(-1)).toMatch(/from=2026-01-01/)
    expect(root.querySelector('.ph-a .seg button[aria-pressed="true"]')).toBeNull()
  })

  it('адрес ждущих и адрес одного платежа из поиска', async () => {
    let calls = fakeServer({ 'GET /payments': list, 'GET /overview': overview })
    await showScreen(Payments, { arg: 'pending' })
    expect(lists(calls.map((c) => c.path))[0]).toMatch(/^\/payments\?status=pending/)

    calls = fakeServer({ 'GET /payments': { ...list, items: [paid] } })
    const root = await showScreen(Payments, { arg: '70' })
    expect(lists(calls.map((c) => c.path))).toEqual(['/payments?id=70'])
    expect(calls.some((c) => c.path.startsWith('/overview'))).toBe(false)
    expect(root.textContent).toContain('Платёж №70')
    expect(root.querySelector('tr.sel')).not.toBeNull()
  })
})
