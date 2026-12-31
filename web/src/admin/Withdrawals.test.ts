import { afterEach, describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { AdminMe, AdminMenu, AdminWithdrawalCard, AdminWithdrawalList } from '../lib/types.gen'
import { menuLive } from './menuState.svelte'
import { session } from './session.svelte'
import { button, fakeServer, settle, showScreen, type, unmountScreen } from './testServer'
import { shell } from './ui/shell.svelte'
import Withdrawals from './Withdrawals.svelte'

afterEach(() => {
  unmountScreen()
  menuLive.data = null
})

const list = golden<AdminWithdrawalList>('admin_withdrawals_list')
const item = list.items[1]!
const card: AdminWithdrawalCard = {
  item: { ...item, details: 'Карта 0000 0000 0000 1234' },
  earned: 300000,
  paid: 0,
  pending: item.amount,
  available: 0,
  balance: 0,
  later: 0,
  later_at: null,
}

describe('экран «Выводы»', () => {
  it('под заголовком заявки, которые ждут решения', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    menuLive.data = { ...golden<AdminMenu>('admin_menu'), open_withdrawals: 2 }
    fakeServer({ 'GET /withdrawals': list })
    await showScreen(Withdrawals)
    expect(shell.head?.note).toBe('2 заявки ждут решения')
  })

  it('сначала ждущие решения, поиск на сервере, реквизиты в списке маской', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ 'GET /withdrawals': list })
    const root = await showScreen(Withdrawals)
    expect(calls[0]?.path).toBe('/withdrawals?status=open')
    expect(root.querySelector('[role=tab][aria-selected="true"]')?.textContent).toBe('Ждут решения')
    expect(root.querySelectorAll('tbody tr')).toHaveLength(2)
    expect(root.textContent).toContain('•••• 1234')
    expect(root.textContent).not.toContain('0000 0000')
    expect(root.querySelector('a[href="#/money/withdrawals/9"]')).not.toBeNull()

    type(root.querySelector('input[type=search]') as HTMLInputElement, '@user3001')
    root.querySelector('form[role=search]')!.dispatchEvent(new Event('submit', { cancelable: true }))
    await settle()
    expect(calls.at(-1)?.path).toBe('/withdrawals?status=open&q=%40user3001')

    button(root, 'Все').click()
    await settle()
    expect(calls.at(-1)?.path).toBe('/withdrawals?q=%40user3001')
  })

  it('прокси ответил 502 без тела: список не загрузился, а не «заявок нет»', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer({ 'GET /withdrawals': () => new Response('', { status: 502 }) })
    const root = await showScreen(Withdrawals)
    expect(root.querySelector('.note.danger')?.textContent).toContain('Сервер не ответил, код 502')
    expect(root.textContent).toContain('Список не загрузился')
    expect(root.textContent).not.toContain('Заявок, которые ждут решения, нет')
  })

  it('карточка: реквизиты целиком, сначала «Взять в выплату», потом «Выплачено» через подтверждение', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const taken = { ...card, item: { ...card.item, taken_at: '2026-01-02T09:00:00Z' } }
    let took = false
    const calls = fakeServer({
      'GET /withdrawals': list,
      [`GET /withdrawals/${item.id}`]: () => (took ? taken : card),
      [`POST /withdrawals/${item.id}/take`]: () => {
        took = true
        return {}
      },
      [`POST /withdrawals/${item.id}/paid`]: {},
    })
    const root = await showScreen(Withdrawals, { arg: String(item.id) })
    const sheet = root.querySelector('[role=dialog][aria-label="Заявка на вывод"]') as HTMLElement
    expect(sheet.textContent).toContain('Карта 0000 0000 0000 1234')
    expect(sheet.querySelector('a[href="#/users/7"]')?.textContent).toBe('@user3001')
    const names = () => [...sheet.querySelectorAll('button')].map((b) => b.textContent?.trim())
    expect(names()).toContain('Отказать')
    expect(names()).not.toContain('Выплачено')
    button(sheet, 'Взять в выплату').click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')).toEqual({ method: 'POST', path: `/withdrawals/${item.id}/take`, body: {}, type: 'application/json' })
    expect(sheet.querySelector('.plates')?.textContent?.trim()).toBe('В выплате')
    expect(sheet.textContent).toContain('Заявка в выплате. Переведите деньги')
    expect(names()).not.toContain('Взять в выплату')
    button(sheet, 'Выплачено').click()
    await settle()
    expect(root.querySelector('[role=alertdialog] h2')?.textContent).toBe('Отметить выплату?')
    expect(calls.some((c) => c.path.endsWith('/paid'))).toBe(false)
    button(root.querySelector('[role=alertdialog]') as HTMLElement, 'Выплачено').click()
    await settle()
    expect(calls.filter((c) => c.method === 'POST').at(-1)).toEqual({ method: 'POST', path: `/withdrawals/${item.id}/paid`, body: {}, type: 'application/json' })
    expect(root.textContent).toContain('Отмечено: выплачено')
  })

  it('отказ только с причиной, причина уходит на сервер', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const calls = fakeServer({ 'GET /withdrawals': list, [`GET /withdrawals/${item.id}`]: card, [`POST /withdrawals/${item.id}/reject`]: {} })
    const root = await showScreen(Withdrawals, { arg: String(item.id) })
    button(root, 'Отказать').click()
    await settle()
    const dialog = root.querySelector('[role=alertdialog]') as HTMLElement
    expect(button(dialog, 'Отказать').disabled).toBe(true)
    type(dialog.querySelector('textarea')!, 'Номер карты неполный')
    expect(button(dialog, 'Отказать').disabled).toBe(false)
    button(dialog, 'Отказать').click()
    await settle()
    expect(calls.find((c) => c.method === 'POST')?.body).toEqual({ reason: 'Номер карты неполный' })
  })

  it('вкладка не загрузилась: строк прошлой вкладки нет, только ошибка', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    fakeServer({ 'GET /withdrawals': (_: unknown, path: string) => (path.includes('status=open') ? list : [500, { code: 'E1000', text: 'Сбой базы' }]) })
    const root = await showScreen(Withdrawals)
    expect(root.querySelectorAll('tbody tr:not(.none)')).toHaveLength(2)
    button(root, 'Все').click()
    await settle()
    expect(root.textContent).toContain('Сбой базы')
    expect(root.querySelectorAll('tbody tr:not(.none)')).toHaveLength(0)
    expect(root.textContent).not.toContain('Заявок не нашли')
  })

  it('решение не прошло (заявку уже отменили): карточка перечитывается, кнопок решения больше нет', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const canceled = { ...card, pending: 0, item: { ...card.item, status: 'canceled', decided_at: '2026-01-02T10:00:00Z' } }
    let reads = 0
    fakeServer({
      'GET /withdrawals': list,
      [`GET /withdrawals/${item.id}`]: () => (reads++ ? canceled : card),
      [`POST /withdrawals/${item.id}/take`]: [409, { code: 'E5094', text: 'По заявке уже есть решение' }],
    })
    const root = await showScreen(Withdrawals, { arg: String(item.id) })
    const sheet = root.querySelector('[role=dialog][aria-label="Заявка на вывод"]') as HTMLElement
    button(sheet, 'Взять в выплату').click()
    await settle()
    expect(reads).toBe(2)
    expect(sheet.textContent).toContain('По заявке уже есть решение')
    const names = [...sheet.querySelectorAll('button')].map((b) => b.textContent?.trim())
    for (const name of ['Взять в выплату', 'Выплачено', 'Отказать']) expect(names).not.toContain(name)
  })

  it('решённая заявка без кнопок решения, с причиной отказа', async () => {
    session.me = golden<AdminMe>('admin_me_owner')
    const done = { ...card, item: { ...card.item, status: 'rejected', reason: 'Номер карты неполный', admin_tg: 1, decided_at: '2026-01-02T10:00:00Z' } }
    fakeServer({ 'GET /withdrawals': list, [`GET /withdrawals/${item.id}`]: done })
    const root = await showScreen(Withdrawals, { arg: String(item.id) })
    const sheet = root.querySelector('[role=dialog][aria-label="Заявка на вывод"]')!
    expect([...sheet.querySelectorAll('button')].map((b) => b.textContent?.trim())).not.toContain('Выплачено')
    expect(sheet.textContent).toContain('Номер карты неполный')
    expect(sheet.textContent).toContain('Отказано')
  })
})
