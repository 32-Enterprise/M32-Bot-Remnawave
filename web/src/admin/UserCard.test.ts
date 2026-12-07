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

describe('карточка абонента', () => {
  it('причины, статусы, кассы и журнал подписями, кнопки платежа по флагам сервера', async () => {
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
    const text = r.root.textContent ?? ''
    expect(text).toContain('покупка')
    expect(text).toContain('правка админом')
    expect(text).toContain('Telegram Stars')
    expect(text).toContain('оплачен')
    expect(text).toContain('правка баланса')
    expect(text).toContain('сумма 500,00 ₽')
    expect(text).not.toContain('balance.adjust')
    const refunds = [...r.root.querySelectorAll('button')].filter((b) => b.textContent?.trim() === 'Вернуть')
    expect(refunds).toHaveLength(1)
    expect([...r.root.querySelectorAll('button')].some((b) => b.textContent?.trim() === 'Подтвердить')).toBe(false)
  })
})
