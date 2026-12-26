import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse, PaymentResponse, PromoResponse, TopupResponse } from '../../../lib/types.gen'
import Pay from './Pay.svelte'
import Promo from './Promo.svelte'
import Topup from './Topup.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.topup_check': 'Я оплатил, проверить',
  'app.topup_bad_amount': 'Целое число до {max}',
  'app.pay_paid': 'Оплачено',
  'app.pay_home': 'На главную',
  'app.pay_expired': 'Счёт истёк',
  'app.pay_again': 'Попробовать снова',
  'app.promo_apply': 'Применить',
  'app.promo_money': 'Начислено: {amount}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(comp: typeof Topup, props: Record<string, unknown>, ep: Record<string, unknown> = {}, me = golden<MeResponse>('me_with_sub')) {
  const f = fakeApp(me, ep as never)
  await f.loader.reload()
  const r = render(comp, props as never, dict, f.extra)
  stop = r.unmount
  return r
}

const button = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll<HTMLButtonElement>('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim() === text)
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  return b!
}

describe('пополнение вида «Карта»', () => {
  it('сумма из адреса выбрана, способ оплаты отмечен, ручная касса показывает реквизиты и ведёт на проверку', async () => {
    const topup = vi.fn(async () => golden<TopupResponse>('topup_manual'))
    const { root } = await show(Topup, { params: { amount: '15000' } }, { topup })
    expect(root.querySelector('.chip.on')?.textContent).toBe('150 ₽')
    expect(root.querySelector('.c-row[aria-checked=true]')?.textContent).toContain('Перевод по реквизитам')
    button(root, 'Пополнить на 150 ₽').click()
    await vi.waitFor(() => expect(root.textContent).toContain('Карта 0000'))
    expect(topup).toHaveBeenCalledWith('manual', 15000)
    button(root, 'Я оплатил, проверить').click()
    flushSync()
    expect(window.location.hash).toBe('#/pay/1')
  })

  it('про оплату на сайте с этого же баланса говорит только при связи с сайтом', async () => {
    const me = golden<MeResponse>('me_with_sub')
    const on = await show(Topup, { params: {} }, {}, { ...me, ext_url: 'https://site.example' })
    expect(on.root.querySelector('.shared')?.textContent).toBe('app.topup_shared')
    stop?.()
    const off = await show(Topup, { params: {} }, {}, { ...me, ext_url: undefined })
    expect(off.root.querySelector('.shared')).toBeNull()
  })

  it('готовая сумма и своя: неверная своя сумма закрывает кнопку', async () => {
    const { root } = await show(Topup, { params: {} })
    button(root, '500 ₽').click()
    flushSync()
    expect(button(root, 'Пополнить на 500 ₽').disabled).toBe(false)
    const own = root.querySelector<HTMLInputElement>('input.own')!
    own.value = '12.5'
    own.dispatchEvent(new Event('input'))
    flushSync()
    expect(root.querySelector('[role=alert]')?.textContent).toContain('Целое число')
    expect(root.querySelector<HTMLButtonElement>('.c-bar button')?.disabled).toBe(true)
  })
})

describe('оплата и промокод вида «Карта»', () => {
  it('платёж дошёл: сумма и «На главную»', async () => {
    const payment = vi.fn(async () => golden<PaymentResponse>('payment_paid'))
    window.location.hash = '#/pay/1'
    const { root } = await show(Pay as never, { params: { id: '1' }, every: 10, limit: 1000 }, { payment })
    await vi.waitFor(() => expect(root.textContent).toContain('Оплачено'))
    expect(root.textContent).toContain('300 ₽')
    button(root, 'На главную').click()
    flushSync()
    expect(['', '#/']).toContain(window.location.hash)
  })

  it('счёт истёк: «Попробовать снова» ведёт на пополнение', async () => {
    const payment = vi.fn(async () => ({ ...golden<PaymentResponse>('payment_paid'), status: 'expired', paid_at: null }))
    const { root } = await show(Pay as never, { params: { id: '1' }, every: 10, limit: 1000 }, { payment })
    await vi.waitFor(() => expect(root.textContent).toContain('Счёт истёк'))
    button(root, 'Попробовать снова').click()
    flushSync()
    expect(window.location.hash).toBe('#/topup')
  })

  it('промокод: код уходит без пробелов, итог строкой', async () => {
    const promo = vi.fn(async () => golden<PromoResponse>('promo_money'))
    const { root } = await show(Promo as never, {}, { promo })
    expect(button(root, 'Применить').disabled).toBe(true)
    const field = root.querySelector<HTMLInputElement>('input.code')!
    field.value = ' SPRING '
    field.dispatchEvent(new Event('input'))
    flushSync()
    button(root, 'Применить').click()
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Начислено: 150 ₽'))
    expect(promo).toHaveBeenCalledWith('SPRING')
  })
})
