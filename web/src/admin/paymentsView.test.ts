import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync } from 'svelte'
import type { AdminOverview, AdminPaymentList } from '../lib/types.gen'
import { golden } from '../lib/testing/golden'
import { render } from '../lib/testing/mountTexts'
import Payments from './Payments.svelte'
import { byDay, dayTitle, gatewayOptions, hhmm, payView, periodFrom } from './paymentsView'

const list = golden<AdminPaymentList>('admin_payments_list')

describe('платежи на эталоне API', () => {
  it('кнопки по флагам сервера, касса по названию', () => {
    const v = list.items.map(payView)
    expect(v.length).toBeGreaterThan(0)
    for (const [i, row] of v.entries()) {
      expect(row.status).toBe('Ожидает')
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

  it('платёж на проверке: свой статус и почему он ждёт', () => {
    const row = payView({ ...list.items[0]!, status: 'review' })
    expect([row.status, row.tone, row.pending]).toEqual(['На проверке', 'warn', false])
    expect(row.review).toBe('Пришла не та сумма, деньги не зачислены')
    expect(payView({ ...list.items[0]!, status: 'failed' }).review).toBe('')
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
        const out = url.includes('/refund') ? {} : url.includes('/overview') ? golden<AdminOverview>('admin_overview') : { ...list, items: [paid] }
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

describe('список по дням', () => {
  const now = new Date(2026, 11, 7, 20, 0)
  const at = (d: number, h: number) => new Date(2026, 11, d, h, 5).toISOString()
  const p = (id: number, created: string, status = 'paid', amount = 24900) => ({ ...list.items[0]!, id, created_at: created, status, amount })

  it('начало периода в поясе браузера: сегодня и дни назад', () => {
    expect(periodFrom('today', now)).toBe(new Date(2026, 11, 7).toISOString())
    expect(periodFrom('7d', now)).toBe(new Date(2026, 11, 1).toISOString())
    expect(periodFrom('30d', now)).toBe(new Date(2026, 10, 8).toISOString())
  })

  it('подпись дня: сегодня, вчера, дальше числом, прошлый год с годом', () => {
    expect(dayTitle('2026-12-07', now).title).toBe('Сегодня, 7 декабря')
    expect(dayTitle('2026-12-06', now).title).toBe('Вчера, 6 декабря')
    expect(dayTitle('2026-12-01', now)).toEqual({ title: '1 декабря', hint: 'вторник' })
    expect(dayTitle('2025-12-31', now).title).toBe('31 декабря 2025')
    expect(hhmm(at(7, 9))).toBe('09:05')
  })

  it('группы по дням, итог только оплаченных и только у целого дня', () => {
    const items = [p(5, at(7, 19)), p(4, at(7, 18), 'expired'), p(3, at(6, 23), 'paid', 50000), p(2, at(6, 10))]
    const full = byDay(items, now, false)
    expect(full.map((g) => [g.title, g.rows.length, g.total])).toEqual([
      ['Сегодня, 7 декабря', 2, { count: 1, sum: 24900 }],
      ['Вчера, 6 декабря', 2, { count: 2, sum: 74900 }],
    ])
    // Есть ещё страница: последний день мог загрузиться не весь, его итог не показывается.
    expect(byDay(items, now, true).map((g) => g.total)).toEqual([{ count: 1, sum: 24900 }, null])
  })
})
