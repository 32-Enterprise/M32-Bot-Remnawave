import { flushSync, tick } from 'svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import { render } from '../../lib/testing/mountTexts'
import type { ErrorBody, MeResponse, QuoteResponse, TariffsResponse } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import type { Endpoints } from '../endpoints'
import { BridgeFail } from '../model/bridge'
import { testDeps } from '../model/testDeps'
import PaySheet from './PaySheet.svelte'
import { MoneySheet } from './money.svelte'
import { parseMessage, type PayResult } from './protocol'

const me: MeResponse = {
  ...golden<MeResponse>('me_en'),
  balance: 5_000,
  gateways: [
    { name: 'yookassa', title: 'Карта' },
    { name: 'stars', title: 'Stars' },
  ],
}
const tariffs = golden<TariffsResponse>('tariffs')
const DICT = {
  'app.trial_confirm': 'Пробный на {days|день|дня|дней}, затем «{tariff}»',
  'app.trial_after': 'После пробного включится «{tariff}» на {days|день|дня|дней}',
  'app.trial_period_title': 'Срок после пробного',
  'app.buy_period_title': 'Срок покупки',
  'app.buy_days': '{days|день|дня|дней}',
  'app.topup_limits': 'Сумма для этого способа оплаты: от {min}',
  'app.money': '{amount} ₽', 'app.buy_pay': 'Оплатить с баланса', 'app.buy_topup_diff': 'Пополнить на {amount}', 'app.wd_cancel': 'Отмена', 'app.autopay_label': 'Списывать автоматически',
}

let cleanup: (() => void) | undefined
afterEach(() => {
  cleanup?.()
  cleanup = undefined
})

/** Главная before, которая при перечитывании приходит с сервера как after. */
function meLoader(before: MeResponse, after: MeResponse) {
  const loader = createLoader(async () => after, { auto: false })
  loader.set(before)
  return loader
}

/** after: главная, которую сервер отдаст при перечитывании; без него главная одна и та же. */
function setup(ep: Partial<Endpoints>, over: Partial<MeResponse> = {}, after?: MeResponse) {
  const t = testDeps({ tariffs: vi.fn(async () => tariffs), giftTariffs: vi.fn(async () => tariffs), ...ep }, { ...me, ...over }, DICT)
  const d = after ? { ...t.d, me: meLoader({ ...me, ...over }, after) } : t.d
  const popup = { opener: {}, location: { href: '' }, close: vi.fn() }
  d.win = { open: vi.fn(() => popup), navigator: window.navigator } as unknown as Window
  const pays: PayResult[] = []
  const sheet = new MoneySheet(d, (r) => pays.push(r))
  const view = render(PaySheet, { sheet, lang: 'ru' }, DICT)
  cleanup = () => (sheet.stop(), view.unmount())
  const button = (text: string) => [...view.root.querySelectorAll('button')].find((b) => b.textContent?.includes(text)) as HTMLButtonElement
  return { d, sheet, pays, root: view.root, button, popup }
}

const settle = async () => {
  for (let i = 0; i < 5; i++) await tick()
  flushSync()
}

async function failOf(p: Promise<unknown>) {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(BridgeFail)
    return (e as BridgeFail).e
  }
  throw new Error('ждали отказ')
}

describe('лист денег Worker', () => {
  it('дизайн просит 100, лист показывает цену сервера и списывает её', async () => {
    // Цену дизайн передать не может: лишнее поле в buy не проходит разбор.
    expect(parseMessage({ id: 1, m: 'buy', p: { tariff_id: 1, days: 30, price: 10_000 } })).toEqual({ ok: false, id: 1, code: 'E7002' })
    const q: QuoteResponse = { price: 34_900, balance: 50_000, missing: 0, queued: false, starts_at: null }
    const buy = vi.fn(async () => ({ queued: false }))
    const s = setup({ quote: vi.fn(async () => q), buy: buy as never }, { balance: 50_000 })
    const done = s.sheet.open({ action: 'buy', tariff_id: 1, days: 30 })
    await settle()
    expect(s.root.textContent).toContain('349 ₽')
    expect(s.root.textContent).not.toContain('100 ₽')
    s.button('Оплатить с баланса').click()
    expect(await done).toEqual({ action: 'buy', status: 'paid' })
    expect(buy).toHaveBeenCalledWith(1, 30, 34_900, expect.any(String))
    expect(s.pays).toEqual([{ action: 'buy', status: 'paid' }])
    flushSync()
    expect(s.root.querySelector('[role="dialog"]')).toBeNull()
  })

  it('не хватает денег: касса на разницу из нажатия, ожидание, итог pay', async () => {
    const q: QuoteResponse = { price: 34_900, balance: 5_000, missing: 29_900, queued: false, starts_at: null }
    const short = new ApiError(402, { code: 'E3001', text: 'Не хватает', money: { price: 34_900, balance: 5_000, missing: 29_900 } })
    const topup = vi.fn(async () => ({ payment_id: 7, url: 'https://pay.example.org/7', invoice_link: '', details: '' }))
    const payment = vi.fn(async () => ({ id: 7, status: 'paid', amount: 29_900 }))
    const s = setup({ quote: vi.fn(async () => q), buy: vi.fn(async () => Promise.reject(short)), topup: topup as never, payment: payment as never })
    const done = s.sheet.open({ action: 'buy', tariff_id: 1, days: 30 })
    await settle()
    s.button('Пополнить на 299 ₽').click()
    await settle()
    expect(s.sheet.step).toEqual({ kind: 'topup', amount: 29_900 })
    s.button('Пополнить на 299 ₽').click()
    // Окно оплаты открыто в том же нажатии, до ответа сервера.
    expect(s.d.win.open).toHaveBeenCalledTimes(1)
    expect(await done).toEqual({ action: 'buy', status: 'paid', payment_id: 7 })
    expect(topup).toHaveBeenCalledWith('yookassa', 29_900)
    expect(s.popup.location.href).toBe('https://pay.example.org/7')
    expect(s.pays).toEqual([{ action: 'buy', status: 'paid', payment_id: 7 }])
  })

  it('не хватает денег: на шаге пополнения галка автоплатежа для тарифа, который запомнил сервер', async () => {
    const q: QuoteResponse = { price: 34_900, balance: 5_000, missing: 29_900, queued: false, starts_at: null }
    const short = new ApiError(402, { code: 'E3001', text: 'Не хватает', money: { price: 34_900, balance: 5_000, missing: 29_900 } })
    const recurringTerms = vi.fn(async () => ({ text: 'Списание 349 ₽ раз в 30 дней', amount: 34_900 }))
    const recurring = { ...me.recurring, enabled: true, gateways: ['yookassa'], pending: null }
    const after = { ...me, recurring: { ...recurring, pending: { tariff_id: 1, days: 30, trial: false } } }
    const s = setup({ quote: vi.fn(async () => q), buy: vi.fn(async () => Promise.reject(short)), recurringTerms: recurringTerms as never }, { recurring }, after)
    s.sheet.open({ action: 'buy', tariff_id: 1, days: 30 }).catch(() => {})
    await settle()
    s.button('Пополнить на 299 ₽').click()
    await settle()
    expect(s.sheet.step).toEqual({ kind: 'topup', amount: 29_900 })
    flushSync()
    expect(s.root.querySelector('input[type="checkbox"]')).not.toBeNull()
    expect(recurringTerms).toHaveBeenCalledWith(1, 30)
  })

  it('пополнение: та же галка автоплатежа, что на встроенном экране, и тот же счёт с согласием', async () => {
    const choice = { tariff_id: 1, days: 30, trial: false }
    const topup = vi.fn(async (..._a: unknown[]) => ({ payment_id: 7, url: 'https://pay.example.org/7', invoice_link: '', details: '' }))
    const recurringTerms = vi.fn(async () => ({ text: 'Списание 349 ₽ раз в 30 дней', amount: 34_900 }))
    const s = setup({ topup: topup as never, recurringTerms: recurringTerms as never, payment: vi.fn(() => new Promise(() => {})) as never }, { gateways: [...me.gateways, { name: 'tbank', title: 'Т-Банк' }], recurring: { ...me.recurring, enabled: true, gateways: ['tbank'], pending: choice } })
    s.sheet.open({ action: 'topup', amount: 34_900 }).catch(() => {})
    await settle()
    expect(recurringTerms).toHaveBeenCalledWith(1, 30)
    const box = s.root.querySelector<HTMLInputElement>('input[type="checkbox"]')!
    expect(box).not.toBeNull()
    expect(box.disabled).toBe(false)
    expect(s.root.textContent).toContain('Списывать автоматически')
    expect(s.root.textContent).not.toContain('Списание 349 ₽')
    box.click()
    flushSync()
    // Касса без автоплатежа при галке недоступна, выбор уходит на ту, что умеет.
    expect(s.root.textContent).toContain('Списание 349 ₽ раз в 30 дней')
    expect(s.button('Карта').disabled).toBe(true)
    expect(s.sheet.gate).toBe('tbank')
    s.button('Пополнить на 349 ₽').click()
    await settle()
    expect(topup).toHaveBeenCalledWith('tbank', 34_900, { agree: true, amount: 34_900, tariff_id: 1, days: 30, trial: false })
  })

  it('пополнение без выбора тарифа для автоплатежа: галки нет, счёт без согласия', async () => {
    const topup = vi.fn(async (..._a: unknown[]) => ({ payment_id: 7, url: 'https://pay.example.org/7', invoice_link: '', details: '' }))
    const s = setup({ topup: topup as never, payment: vi.fn(() => new Promise(() => {})) as never }, { recurring: { ...me.recurring, enabled: true, gateways: ['yookassa'], pending: null } })
    s.sheet.open({ action: 'topup', amount: 10_000 }).catch(() => {})
    await settle()
    expect(s.root.querySelector('input[type="checkbox"]')).toBeNull()
    s.button('Пополнить на 100 ₽').click()
    await settle()
    expect(topup).toHaveBeenCalledWith('yookassa', 10_000)
  })

  it('платный пробный: лист говорит, на сколько дней пробный и что включится после него', async () => {
    const paidTrial = vi.fn(async () => ({}))
    const s = setup({ paidTrial: paidTrial as never }, { paid_trial: { price: 1_000, days: 3, free_too: false } })
    const done = s.sheet.open({ action: 'trialPaid', tariff_id: 1, days: 30 })
    await settle()
    const name = tariffs.tariffs.find((x) => x.id === 1)!.name
    expect(s.root.textContent).toContain(`Пробный на 3 дня, затем «${name}»`)
    expect(s.root.textContent).toContain(`После пробного включится «${name}» на 30 дней`)
    const terms = [...s.root.querySelectorAll('dt')].map((dt) => [dt.textContent, dt.nextElementSibling?.textContent])
    expect(terms).toContainEqual(['Срок после пробного', '30 дней'])
    expect(s.root.textContent).not.toContain('Срок покупки')
    await s.sheet.pay()
    expect(await done).toEqual({ action: 'trialPaid', status: 'paid' })
    expect(paidTrial).toHaveBeenCalledWith(1, 30, 1_000, expect.any(String))
  })

  it('минимум кассы больше недостачи: после отказа лист предлагает минимум, у другой кассы снова недостача', async () => {
    const short = new ApiError(402, { code: 'E3001', text: 'Не хватает', money: { price: 1_000, balance: 0, missing: 1_000 } })
    const topup = vi.fn(async (name: string, sum: number) => {
      if (name === 'yookassa' && sum < 10_000) throw new ApiError(400, { code: 'E4001', text: 'Сумма не подходит', limit: { min: 10_000, max: 0 } })
      return { payment_id: 7, url: 'https://pay.example.org/7', invoice_link: '', details: '' }
    })
    const payment = vi.fn(async () => ({ id: 7, status: 'paid', amount: 10_000 }))
    const gateways = [{ name: 'yookassa', title: 'Карта' }, { name: 'tbank', title: 'Т-Банк' }]
    const s = setup({ paidTrial: vi.fn(async () => Promise.reject(short)), topup: topup as never, payment: payment as never }, { balance: 0, gateways, paid_trial: { price: 1_000, days: 3, free_too: false } })
    const done = s.sheet.open({ action: 'trialPaid', tariff_id: 1, days: 30 })
    await settle()
    s.button('Пополнить на 10 ₽').click()
    await settle()
    s.button('Пополнить на 10 ₽').click()
    await settle()
    expect(s.sheet.failure).toBe('Сумма для этого способа оплаты: от 100 ₽')
    expect(s.button('Пополнить на 100 ₽')).toBeTruthy()
    s.button('Т-Банк').click()
    flushSync()
    expect(s.button('Пополнить на 10 ₽')).toBeTruthy()
    expect(s.sheet.failure).toBe('') // пределы были про другую кассу
    s.button('Карта').click()
    flushSync()
    s.button('Пополнить на 100 ₽').click()
    expect(await done).toEqual({ action: 'trialPaid', status: 'paid', payment_id: 7 })
    expect(topup.mock.calls).toEqual([['yookassa', 1_000], ['yookassa', 10_000]])
  })

  it('закрыл до оплаты: E7005, списаний нет', async () => {
    const buy = vi.fn()
    const s = setup({ quote: vi.fn(async () => ({ price: 25_000, balance: 50_000, missing: 0, queued: false, starts_at: null })), buy })
    const done = s.sheet.open({ action: 'buy', tariff_id: 1, days: 30 })
    await settle()
    s.button('Отмена').click()
    expect((await failOf(done)).code).toBe('E7005')
    expect(buy).not.toHaveBeenCalled()
    expect(s.pays).toEqual([])
  })

  it('закрыть во время списания нельзя: итог paid и событие pay, а не E7005', async () => {
    let finish: (r: { queued: boolean }) => void = () => {}
    const buy = vi.fn(() => new Promise<{ queued: boolean }>((r) => (finish = r)))
    const s = setup({ quote: vi.fn(async () => ({ price: 25_000, balance: 50_000, missing: 0, queued: false, starts_at: null })), buy: buy as never }, { balance: 50_000 })
    const done = s.sheet.open({ action: 'buy', tariff_id: 1, days: 30 })
    let answer: unknown = null
    done.then((r) => (answer = r), (e: unknown) => (answer = e))
    await settle()
    s.button('Оплатить с баланса').click()
    await settle()
    expect(buy).toHaveBeenCalledOnce()
    // «Отмена» в листе недоступна, а фон, Escape и «Назад» Telegram (они зовут close) лист не закрывают.
    expect(s.button('Отмена').disabled).toBe(true)
    s.sheet.close()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await settle()
    expect(answer).toBeNull()
    expect(s.root.querySelector('[role="dialog"]')).not.toBeNull()
    finish({ queued: false })
    expect(await done).toEqual({ action: 'buy', status: 'paid' })
    expect(s.pays).toEqual([{ action: 'buy', status: 'paid' }])
  })

  it('закрыл во время ожидания: pending, итог позже событием pay', async () => {
    let paid = false
    const payment = vi.fn(async () => ({ id: 9, status: paid ? 'paid' : 'pending', amount: 10_000 }))
    const s = setup({ topup: vi.fn(async () => ({ payment_id: 9, url: 'https://pay.example.org/9', invoice_link: '', details: '' })) as never, payment: payment as never })
    vi.useFakeTimers()
    try {
      const done = s.sheet.open({ action: 'topup', amount: 10_000 })
      await s.sheet.topup()
      s.sheet.close()
      expect(await done).toEqual({ action: 'topup', status: 'pending', payment_id: 9 })
      paid = true
      await vi.advanceTimersByTimeAsync(3_000)
      flushSync()
      expect(s.pays).toEqual([{ action: 'topup', status: 'paid', payment_id: 9 }])
    } finally {
      vi.useRealTimers()
    }
  })

  it('Stars вне Telegram и пополнение без касс: E7004', async () => {
    const s = setup({})
    expect((await failOf(s.sheet.open({ action: 'topup', amount: 10_000, gateway: 'stars' }))).code).toBe('E7004')
    cleanup?.()
    const n = setup({}, { gateways: [] })
    expect((await failOf(n.sheet.open({ action: 'topup', amount: 10_000 }))).code).toBe('E7004')
  })

  it('подарок: цена срока из списка сервера, ссылка в итоге', async () => {
    const gift = { id: 3, link: 'https://t.me/bot?start=g_x', code: 'x' }
    const giftBuy = vi.fn(async () => gift)
    const s = setup({ giftBuy: giftBuy as never, gifts: vi.fn(async () => ({ gifts: [] })) }, { balance: 100_000 })
    const done = s.sheet.open({ action: 'giftBuy', tariff_id: 1, days: 90 })
    await settle()
    expect(s.root.textContent).toContain('750 ₽')
    await s.sheet.pay()
    expect(await done).toEqual({ action: 'giftBuy', status: 'paid', gift })
    expect(giftBuy).toHaveBeenCalledWith(1, 90, 75_000, expect.any(String))
  })

  it('подарок: цена изменилась, лист показывает новую и не закрывается', async () => {
    const e = { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' }
    const giftBuy = vi.fn(async () => Promise.reject(new ApiError(409, e)))
    const dearer: TariffsResponse = { tariffs: tariffs.tariffs.map((x) => ({ ...x, periods: x.periods.map((p) => (p.days === 90 ? { ...p, price: 80_000 } : p)) })) }
    const list = vi.fn().mockResolvedValueOnce(tariffs).mockResolvedValue(dearer)
    const s = setup({ giftBuy: giftBuy as never, giftTariffs: list, gifts: vi.fn(async () => ({ gifts: [] })) }, { balance: 100_000 })
    const done = s.sheet.open({ action: 'giftBuy', tariff_id: 1, days: 90 })
    await settle()
    await s.sheet.pay()
    await settle()
    expect(giftBuy).toHaveBeenCalledWith(1, 90, 75_000, expect.any(String))
    expect(s.sheet.price).toBe(80_000)
    expect(s.sheet.failure).toContain('Цена изменилась')
    expect(s.root.textContent).toContain('800 ₽')
    expect(s.pays).toEqual([])
    s.sheet.close()
    expect((await failOf(done)).code).toBe('E3016')
  })

  it('тарифа нет: отказ с кодом «не найдено» после закрытия', async () => {
    const s = setup({}, { balance: 100_000 })
    const done = s.sheet.open({ action: 'giftBuy', tariff_id: 99, days: 30 })
    await settle()
    s.sheet.close()
    expect((await failOf(done)).code).toBe('E1001')
  })
})
