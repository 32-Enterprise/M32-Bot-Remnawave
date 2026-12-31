import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminMenu, AdminOverview, AdminPaymentList } from '../lib/types.gen'
import App from './App.svelte'
import { menuLive, resetMenu } from './menuState.svelte'
import Payments from './Payments.svelte'
import { session } from './session.svelte'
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
    expect(root.querySelector('tr.pend .pill.warn')?.textContent).toMatch(/^Ждёт /)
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
    expect(lists(calls.map((c) => c.path)).at(-1)).toMatch(/^\/payments\?status=pending&period=30d$/)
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

  it('поздний ответ прошлого выбора не перетирает новый: цифры периода и группа ждущих', async () => {
    const year = { ...overview, period: 'year', now: { ...overview.now, revenue: 77_700 } }
    const week = { ...overview, period: '7d', now: { ...overview.now, revenue: 25_050 } }
    fakeServer({
      'GET /payments': (_: unknown, path: string) => (path.includes('status=pending') ? list : { ...list, items: [paid] }),
      'GET /overview': (_: unknown, path: string) => (path.includes('period=year') ? year : week),
    })
    // Сводка за год и первый запрос группы ждущих отвечают позже запросов, сделанных после них.
    const answer = globalThis.fetch
    const held: (() => void)[] = []
    let yearHeld = false
    let waits = 0
    const slow = (url: string) => {
      if (url.includes('/overview?period=year') && !yearHeld) return (yearHeld = true)
      return url.endsWith('/payments?status=pending') && waits++ === 0
    }
    vi.stubGlobal('fetch', (url: string, init?: RequestInit) =>
      slow(url) ? new Promise<Response>((ok) => held.push(() => ok(answer(url, init)))) : answer(url, init),
    )
    const root = await showScreen(Payments)
    button(root, 'Год').click()
    await settle()
    button(root, '7 дней').click()
    await settle()
    const tab = [...root.querySelectorAll<HTMLButtonElement>('[role=tab]')].find((t) => t.textContent === 'Оплачены')!
    tab.click()
    await settle()
    expect(held).toHaveLength(2)
    for (const go of held) go()
    await settle()
    // Под нажатой «7 дней» цифры за 7 дней, во вкладке «Оплачены» нет группы ждущих.
    const counts = root.querySelector('.stat-row')?.textContent ?? ''
    expect(counts).toContain('250,50')
    expect(counts).not.toContain('777')
    expect(root.textContent).not.toContain('Ждут ответа кассы')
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

  it('частичные возвраты видны в строке платежа: сколько вернули и когда', async () => {
    const part = { ...paid, part_refunded: 5000, part_refunded_at: '2026-01-02T10:00:00Z' }
    fakeServer({
      'GET /payments': (_: unknown, path: string) => (path.includes('status=pending') ? { ...list, items: [] } : { ...list, items: [part, { ...paid, id: 69 }] }),
      'GET /overview': overview,
    })
    const root = await showScreen(Payments)
    const notes = [...root.querySelectorAll('tr.pr .part')].map((n) => n.textContent)
    expect(notes).toHaveLength(1)
    expect(notes[0]).toMatch(/^Частично возвращено 50,00 ₽ \(.+\)$/)
  })

  it('ждущий платёж по ссылке из поиска виден, с «Подтвердить»', async () => {
    const wait = { ...list.items[0]!, id: 70 } // ручной перевод ждёт подтверждения
    fakeServer({ 'GET /payments': { ...list, items: [wait] } })
    const root = await showScreen(Payments, { arg: '70' })
    expect(root.textContent).toContain('Платёж №70')
    expect(root.querySelector('tr.sel')).not.toBeNull()
    expect(button(root, 'Подтвердить')).toBeTruthy()
  })

  it('ссылка на платёж не берёт фильтр, оставшийся на экране, «Все платежи» ведут ко всем', async () => {
    session.me = null
    session.loaded = false
    resetMenu()
    location.hash = '#/money/payments/pending'
    const calls = fakeServer({
      'GET /me': golden<AdminMe>('admin_me_owner'),
      'GET /menu': golden<AdminMenu>('admin_menu'),
      'GET /confirms': { items: [] },
      'GET /payments': { ...list, items: [paid] },
      'GET /overview': overview,
    })
    await showScreen(App)
    await settle()
    await settle()
    expect(lists(calls.map((c) => c.path)).at(-1)).toMatch(/^\/payments\?status=pending&/)
    location.hash = '#/money/payments/70'
    await settle()
    expect(lists(calls.map((c) => c.path)).at(-1)).toBe('/payments?id=70')
    const before = calls.length
    location.hash = '#/money/payments'
    await settle()
    const after = lists(calls.slice(before).map((c) => c.path))
    expect(after.some((p) => /^\/payments\?period=/.test(p))).toBe(true)
    expect(after.some((p) => /^\/payments\?status=pending&/.test(p))).toBe(false)
    location.hash = ''
    session.me = null
  })
})
