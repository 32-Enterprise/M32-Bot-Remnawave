import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import type { AdminPaymentList, AdminUserCard } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import UserCard from './UserCard.svelte'

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.unstubAllGlobals()
})

const tab = (root: HTMLElement, title: string) =>
  [...root.querySelectorAll<HTMLButtonElement>('[role=tab]')].find((t) => t.firstChild?.textContent === title)!

describe('карточка абонента', () => {
  it('шапка и вкладки; платежи таблицей со статусами, деньги и журнал подписями, кнопки платежа по флагам сервера', async () => {
    const pay = golden<AdminPaymentList>('admin_payments_list').items[0]!
    const card: AdminUserCard = {
      ...golden<AdminUserCard>('admin_user_card'),
      payments: [
        { ...pay, id: 1, status: 'paid', gateway: 'stars', gateway_title: 'Telegram Stars', can_confirm: false, can_refund: true },
        { ...pay, id: 2, can_confirm: false, can_refund: false },
      ],
    }
    vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(card), { status: 200 })))
    const r = render(UserCard as never, { id: 7 })
    stop = r.unmount
    await new Promise((res) => setTimeout(res, 20))
    flushSync()
    const tabs = [...r.root.querySelectorAll('[role=tab]')]
    expect(tabs.map((t) => t.firstChild?.textContent)).toEqual(['Обзор', 'Платежи', 'Устройства', 'Журнал'])
    expect(r.root.querySelector('[role=tab][aria-selected="true"]')?.textContent).toBe('Обзор')
    expect(r.root.querySelector('.head h1')?.textContent).toBeTruthy()
    expect(r.root.querySelector('.head .pill')).not.toBeNull()

    tab(r.root, 'Платежи').click()
    flushSync()
    const pays = r.root.querySelector('table[aria-label="Платежи абонента"]')!
    expect(pays.querySelectorAll('tbody tr')).toHaveLength(2)
    expect(pays.querySelector('tbody tr .pill.ok')?.textContent).toBe('оплачен')
    let text = r.root.textContent ?? ''
    expect(text).toContain('Telegram Stars')
    expect(text).toContain('покупка')
    expect(text).toContain('правка админом')
    expect(text).not.toContain('balance.adjust')
    const refunds = [...r.root.querySelectorAll('button')].filter((b) => b.textContent?.trim() === 'Вернуть')
    expect(refunds).toHaveLength(1)
    expect([...r.root.querySelectorAll('button')].some((b) => b.textContent?.trim() === 'Подтвердить')).toBe(false)

    tab(r.root, 'Журнал').click()
    flushSync()
    text = r.root.textContent ?? ''
    expect(text).toContain('правка баланса')
    expect(text).toContain('сумма 500,00 ₽')
  })
})
