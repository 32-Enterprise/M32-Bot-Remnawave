import { afterEach, describe, expect, it, vi } from 'vitest'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { MeResponse, RecurringView, TopupResponse } from '../../../lib/types.gen'
import { gatewayMark } from './gateway'
import Topup from './Topup.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.trial_pay': 'Оплатить {price}',
  'app.wallet_on_balance': 'На балансе {amount}',
  'app.topup_bad_amount': 'Целое число рублей до {max}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const recurring = (over: Partial<RecurringView> = {}): RecurringView => ({
  enabled: true,
  gateways: ['fake'],
  consent: null,
  pending: { tariff_id: 7, days: 30, trial: false },
  ...over,
})

const me = (over: Partial<MeResponse> = {}): MeResponse => ({
  ...golden<MeResponse>('me_no_sub'),
  balance: 12_000,
  gateways: [
    { name: 'manual', title: 'Ручная' },
    { name: 'fake', title: 'Касса' },
    { name: 'stars', title: 'Telegram Stars' },
  ],
  ...over,
})

async function show(params: Record<string, string>, m: MeResponse = me(), ep: Record<string, unknown> = {}) {
  const f = fakeApp(m, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Topup, { params }, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

const text = (el: Element | null | undefined) => el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const button = (root: HTMLElement, label: string) => [...root.querySelectorAll('button')].find((b) => text(b).includes(label))
const main = (root: HTMLElement) => root.querySelector('.w-mainbar button') as HTMLButtonElement

describe('пополнение «Кошелька»: сумма', () => {
  it('готовая сумма выбирается плиткой, кнопка внизу ведёт к способу оплаты', async () => {
    const { root } = await show({})
    expect(text(root)).toContain('На балансе 120 ₽')
    expect(main(root).disabled).toBe(true)
    button(root, '250 ₽')?.click()
    flushSync()
    expect(root.querySelector('[aria-checked="true"]')?.textContent).toContain('250 ₽')
    expect(text(main(root))).toBe('Пополнить на 250 ₽')
    main(root).click()
    expect(window.location.hash).toBe('#/topup/25000')
  })

  it('своя сумма снимает выбор плитки, мусор отклоняется', async () => {
    const { root } = await show({})
    button(root, '100 ₽')?.click()
    const input = root.querySelector('input') as HTMLInputElement
    input.value = '12.5'
    input.dispatchEvent(new Event('input'))
    flushSync()
    expect(root.querySelector('[aria-checked="true"]')).toBeNull()
    expect(root.querySelector('[role="alert"]')?.textContent).toContain('Целое число рублей')
    expect(main(root).disabled).toBe(true)
    input.value = '700'
    input.dispatchEvent(new Event('input'))
    flushSync()
    main(root).click()
    expect(window.location.hash).toBe('#/topup/70000')
  })

  it('без раздела баланса нет строки «На балансе»', async () => {
    const { root } = await show({}, me({ features: ['app'] }))
    expect(text(root)).not.toContain('На балансе')
  })
})

describe('пополнение «Кошелька»: способ оплаты', () => {
  it('кассы строками, Stars вне Telegram не видны, первая выбрана, «Оплатить» создаёт счёт', async () => {
    const topup = vi.fn(async () => golden<TopupResponse>('topup_manual'))
    const { root } = await show({ amount: '50000' }, me(), { topup })
    const rows = [...root.querySelectorAll('[role="radio"]')].map((r) => text(r))
    expect(rows).toEqual(['Ручная', 'Касса'])
    button(root, 'Касса')?.click()
    flushSync()
    expect(text(root.querySelector('[aria-checked="true"]'))).toBe('Касса')
    button(root, 'Оплатить 500 ₽')?.click()
    expect(topup).toHaveBeenCalledWith('fake', 50000)
    await vi.waitFor(() => {
      flushSync()
      expect(text(root)).toContain('Карта 0000')
    })
    button(root, 'app.topup_check')?.click()
    expect(window.location.hash).toBe('#/pay/1')
  })

  it('сумма строкой: нажатие возвращает к выбору суммы', async () => {
    const { root } = await show({ amount: '50000' })
    button(root, 'app.topup_amount')?.click()
    expect(window.location.hash).toBe('#/topup')
  })

  it('нет касс: подсказка без кнопки оплаты', async () => {
    const { root } = await show({ amount: '50000' }, me({ gateways: [] }))
    expect(text(root)).toContain('app.topup_no_gateways')
    expect(root.querySelector('.w-mainbar')).toBeNull()
  })

  it('автоплатёж переключателем: условия видны, касса без автоплатежа недоступна', async () => {
    const terms = golden<{ text: string; amount: number }>('recurring_terms')
    const topup = vi.fn(async () => golden<TopupResponse>('topup_manual'))
    const { root } = await show({ amount: '50000' }, me({ recurring: recurring() }), { topup, recurringTerms: vi.fn(async () => terms) })
    await vi.waitFor(() => expect((root.querySelector('[role="switch"]') as HTMLButtonElement).disabled).toBe(false))
    ;(root.querySelector('[role="switch"]') as HTMLButtonElement).click()
    flushSync()
    expect(root.querySelector('[role="switch"]')?.getAttribute('aria-checked')).toBe('true')
    expect(text(root)).toContain(terms.text)
    expect((button(root, 'Ручная') as HTMLButtonElement).disabled).toBe(true)
    button(root, 'Касса')?.click()
    flushSync()
    button(root, 'Оплатить 500 ₽')?.click()
    await vi.waitFor(() => expect(topup).toHaveBeenCalledWith('fake', 50000, { agree: true, amount: terms.amount, tariff_id: 7, days: 30, trial: false }))
  })
})

describe('знак способа оплаты', () => {
  it('Stars звездой, криптовалюта монетой, ручная листом, остальное картой', () => {
    expect(gatewayMark('stars').icon).toBe('star')
    expect(gatewayMark('cryptobot').icon).toBe('coin')
    expect(gatewayMark('manual').icon).toBe('doc')
    expect(gatewayMark('yookassa').icon).toBe('card')
  })
})
