import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import type { AdminPaymentList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import Payments from './Payments.svelte'
import { gatewayOptions, payView } from './paymentsView'

const list = golden<AdminPaymentList>('admin_payments_list')

describe('платежи на эталоне API', () => {
  it('кнопки по флагам сервера, касса по названию', () => {
    const v = list.items.map(payView)
    expect(v.length).toBeGreaterThan(0)
    for (const [i, row] of v.entries()) {
      expect(row.status).toBe('ожидает')
      expect(row.canConfirm).toBe(list.items[i]!.can_confirm)
      expect(row.canRefund).toBe(list.items[i]!.can_refund)
      expect(row.gateway).toBe(list.items[i]!.gateway_title)
      expect(row.user).toMatch(/^@user/)
    }
  })

  it('флаги не выводятся из кассы и статуса', () => {
    const p = { ...list.items[0]!, gateway: 'stars', status: 'paid', can_confirm: false, can_refund: false }
    expect(payView(p).canRefund).toBe(false)
    expect(payView({ ...p, gateway: 'новая', can_refund: true }).canRefund).toBe(true)
  })

  it('фильтр касс из ответа сервера', () => {
    const opts = gatewayOptions(list.gateways)
    expect(opts[0]).toEqual({ id: '', title: 'Все кассы' })
    expect(opts.map((o) => o.id)).toEqual(['', ...list.gateways.map((g) => g.name)])
    expect(opts.find((o) => o.id === 'stars')?.title).toBe('Telegram Stars')
  })
})

describe('экран «Платежи»', () => {
  let stop: (() => void) | undefined
  afterEach(() => {
    stop?.()
    vi.unstubAllGlobals()
  })

  it('возврат спрашивает подтверждение, «Отмена» ничего не шлёт', async () => {
    const paid = { ...list.items[0]!, id: 77, status: 'paid', gateway: 'stars', gateway_title: 'Telegram Stars', can_confirm: false, can_refund: true }
    const calls: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        calls.push(`${init?.method} ${url.replace('/api/admin', '')}`)
        const out = url.includes('/refund') ? {} : { ...list, items: [paid] }
        return new Response(JSON.stringify(out), { status: 200 })
      }),
    )
    const r = render(Payments as never, {})
    stop = r.unmount
    await new Promise((res) => setTimeout(res, 20))
    flushSync()
    const btn = (t: string) => [...r.root.querySelectorAll('button')].find((b) => b.textContent?.trim() === t) as HTMLButtonElement | undefined
    expect(r.root.textContent).toContain('Telegram Stars')
    expect(r.root.textContent).toContain('оплачен')
    expect([...r.root.querySelectorAll('select[aria-label="Касса"] option')].map((o) => o.textContent)).toContain('Перевод по реквизитам')
    expect(btn('Подтвердить')).toBeUndefined()
    btn('Вернуть')!.click()
    flushSync()
    expect(r.root.querySelector('[role="alertdialog"]')?.textContent).toContain('Вернуть 200,00 ₽ @user')
    btn('Отмена')!.click()
    flushSync()
    expect(calls.some((c) => c.includes('/refund'))).toBe(false)
    btn('Вернуть')!.click()
    flushSync()
    btn('Да, вернуть')!.click()
    await new Promise((res) => setTimeout(res, 20))
    flushSync()
    expect(calls).toContain('POST /payments/77/refund')
    expect(r.root.textContent).toContain('Платёж возвращён')
  })
})
