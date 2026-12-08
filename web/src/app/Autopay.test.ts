import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { fakeApp, flushSync, render } from '../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, RecurringView, TariffsResponse, TopupResponse } from '../lib/types.gen'
import Home from './Home.svelte'
import Sub from './Sub.svelte'
import Topup from './Topup.svelte'
import Trial from './Trial.svelte'

const dict = {
  'app.topup_gateways': 'Касса для {amount}',
  'app.autopay_label': 'Включить автоплатёж',
  'app.autopay_title': 'Автоплатёж',
  'app.autopay_on': 'Подключён {tariff} {amount} {days}',
  'app.autopay_paused_price': 'Цена изменилась',
  'app.autopay_confirm': 'Подтвердить автоплатёж',
  'app.autopay_off': 'Отключить автоплатёж',
  'app.home_trial': 'Попробовать бесплатно',
  'app.home_trial_paid': 'Попробовать за {price}',
  'app.home_buy': 'Купить',
  'app.trial_title': 'Пробный период',
  'app.trial_intro': 'Пробный {days} дн. за {price}',
  'app.trial_confirm': 'Пробный {days} дн., затем {tariff}',
  'app.trial_pay': 'Оплатить {price}',
  'app.buy_days': '{days} дн.',
  'app.buy_limits': '{traffic} {devices}',
  'app.money': '{amount} ₽',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const recurring = (over: Partial<RecurringView> = {}): RecurringView => ({
  enabled: true, gateways: ['fake'], consent: null, pending: { tariff_id: 7, days: 30, trial: false }, ...over,
})

async function mount(comp: unknown, params: Record<string, string>, me: MeResponse, ep: Record<string, unknown> = {}) {
  const f = fakeApp(me, ep as never)
  await f.loader.reload()
  const r = render(comp as never, { params }, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

const base = () => ({
  ...golden<MeResponse>('me_no_sub'),
  gateways: [{ name: 'manual', title: 'Ручная' }, { name: 'fake', title: 'Касса' }],
})

const click = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().includes(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b?.click()
  flushSync()
  return b as HTMLButtonElement
}

describe('Topup: автоплатёж', () => {
  const terms = golden<{ text: string; amount: number }>('recurring_terms')

  it('без галки платёж обычный, условия не показаны', async () => {
    const topup = vi.fn(async () => golden<TopupResponse>('topup_link'))
    const recurringTerms = vi.fn(async () => terms)
    const { root } = await mount(Topup, { amount: '25000' }, { ...base(), recurring: recurring() }, { topup, recurringTerms })
    expect(root.textContent).not.toContain(terms.text)
    click(root, 'Касса')
    await vi.waitFor(() => expect(topup).toHaveBeenCalled())
    expect(topup).toHaveBeenCalledWith('fake', 25000)
  })

  it('галка показывает условия и отправляет согласие с тарифом', async () => {
    const topup = vi.fn(async () => golden<TopupResponse>('topup_link'))
    const recurringTerms = vi.fn(async () => terms)
    const { root } = await mount(Topup, { amount: '25000' }, { ...base(), recurring: recurring() }, { topup, recurringTerms })
    const box = root.querySelector('input[type=checkbox]') as HTMLInputElement
    box.click()
    flushSync()
    expect(root.textContent).toContain(terms.text)
    expect(recurringTerms).toHaveBeenCalledWith(7, 30)
    click(root, 'Касса')
    await vi.waitFor(() => expect(topup).toHaveBeenCalled())
    expect(topup).toHaveBeenCalledWith('fake', 25000, { agree: true, amount: terms.amount, tariff_id: 7, days: 30, trial: false })
  })

  it('пока условия не загрузились, галка недоступна', async () => {
    const recurringTerms = vi.fn(() => new Promise<never>(() => {}))
    const { root } = await mount(Topup, { amount: '25000' }, { ...base(), recurring: recurring() }, { recurringTerms })
    expect((root.querySelector('input[type=checkbox]') as HTMLInputElement).disabled).toBe(true)
  })

  it('с галкой кассы без автоплатежа недоступны', async () => {
    const { root } = await mount(Topup, { amount: '25000' }, { ...base(), recurring: recurring() }, { recurringTerms: async () => terms })
    ;(root.querySelector('input[type=checkbox]') as HTMLInputElement).click()
    flushSync()
    const manual = [...root.querySelectorAll('.gw')].find((b) => b.textContent?.includes('Ручная')) as HTMLButtonElement
    expect(manual.disabled).toBe(true)
    expect((click(root, 'Касса') as HTMLButtonElement).disabled).toBe(false)
  })

  it('автоплатёж выключен или нет выбора: галки нет', async () => {
    for (const rec of [recurring({ enabled: false }), recurring({ pending: null }), recurring({ gateways: [] })]) {
      const { root } = await mount(Topup, { amount: '25000' }, { ...base(), recurring: rec }, {})
      expect(root.querySelector('input[type=checkbox]')).toBeNull()
      stop?.()
    }
  })
})

describe('Sub: автоплатёж', () => {
  const withSub = golden<MeResponse>('me_with_sub')
  const active = golden<RecurringView>('recurring_active')

  it('отключение одной кнопкой', async () => {
    const recurringOff = vi.fn(async () => ({}))
    const { root } = await mount(Sub, {}, { ...withSub, recurring: active }, { recurringOff })
    expect(root.textContent).toContain('Подключён')
    click(root, 'Отключить автоплатёж')
    await vi.waitFor(() => expect(recurringOff).toHaveBeenCalledTimes(1))
  })

  it('приостановленное по цене: подтверждение одной кнопкой', async () => {
    const proposal = { tariff_id: 7, tariff: 'Месяц', days: 30, amount: 30000 }
    const consent = { ...active.consent!, status: 'paused', why: 'price', can_confirm: true, proposal }
    const recurringConfirm = vi.fn(async () => ({ ...active }))
    const { root } = await mount(Sub, {}, { ...withSub, recurring: { ...active, consent } }, { recurringConfirm })
    expect(root.textContent).toContain('Цена изменилась')
    click(root, 'Подтвердить автоплатёж')
    await vi.waitFor(() => expect(recurringConfirm).toHaveBeenCalledWith(7, 30000)) // кнопка несёт показанные тариф и сумму
  })

  it('без согласия блока нет', async () => {
    const { root } = await mount(Sub, {}, { ...withSub, recurring: { ...active, consent: null } }, {})
    expect(root.textContent).not.toContain('Автоплатёж')
  })
})

describe('Платный пробный', () => {
  const tariffs: TariffsResponse = { tariffs: [{ id: 7, name: 'Месяц', traffic_bytes: 0, devices: 0, periods: [{ days: 30, price: 25000, per_month: 25000, saving: 0 }] }] }
  const paid = { price: 1000, days: 3, free_too: false }

  it('главная: только платный пробный ведёт на выбор тарифа', async () => {
    const { root } = await mount(Home, {}, { ...base(), trial_available: true, paid_trial: paid }, {})
    expect(root.textContent).not.toContain('Попробовать бесплатно')
    click(root, 'Попробовать за 10 ₽')
    expect(window.location.hash).toBe('#/trial')
  })

  it('главная: оба пробных на выбор', async () => {
    const { root } = await mount(Home, {}, { ...base(), trial_available: true, paid_trial: { ...paid, free_too: true } }, {})
    expect(root.textContent).toContain('Попробовать бесплатно')
    expect(root.textContent).toContain('Попробовать за 10 ₽')
  })

  it('покупка: тариф, срок, оплата с ключом', async () => {
    const paidTrial = vi.fn(async () => ({ sub: golden<MeResponse>('me_with_sub').sub!, queued: false }))
    const { root } = await mount(Trial, { tariff: '7', days: '30' }, { ...base(), trial_available: true, paid_trial: paid }, { tariffs: async () => tariffs, paidTrial })
    expect(root.textContent).toContain('Пробный 3 дн., затем Месяц')
    click(root, 'Оплатить 10 ₽')
    await vi.waitFor(() => expect(paidTrial).toHaveBeenCalledWith(7, 30, 1000, expect.stringMatching(/^[A-Za-z0-9_-]{16,64}$/)))
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
  })

  it('не хватает денег: пополнение на разницу', async () => {
    const err = new ApiError(402, { ...golden<ErrorBody>('error_not_found'), money: { price: 1000, balance: 0, missing: 1000 } })
    const paidTrial = vi.fn(async () => Promise.reject(err))
    const { root } = await mount(Trial, { tariff: '7', days: '30' }, { ...base(), trial_available: true, paid_trial: paid }, { tariffs: async () => tariffs, paidTrial })
    click(root, 'Оплатить 10 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/topup/1000'))
  })

  it('платный пробный выключен: выбора нет', async () => {
    const { root } = await mount(Trial, {}, { ...base(), paid_trial: null }, { tariffs: async () => tariffs })
    expect(root.querySelectorAll('.plan').length).toBe(0)
  })
})
