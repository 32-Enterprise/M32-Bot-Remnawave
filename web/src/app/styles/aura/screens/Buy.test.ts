import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../../lib/api'
import { golden } from '../../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../../lib/testing/mountTexts'
import type { BuyResponse, ErrorBody, MeResponse, QuoteResponse, TariffsResponse } from '../../../../lib/types.gen'
import Buy from './Buy.svelte'

const dict = {
  'app.aura_buy_title': 'Подписка',
  'app.aura_renew_title': 'Продление',
  'app.aura_now': 'Сейчас',
  'app.home_until': 'до {date}',
  'app.aura_your_plan': 'ваш тариф',
  'app.aura_for_me': 'Себе',
  'app.aura_as_gift': 'В подарок',
  'app.aura_months': '{n|месяц|месяца|месяцев}',
  'app.buy_days': '{days|день|дня|дней}',
  'app.aura_off': '−{n}%',
  'app.aura_per_month': '{price} в месяц',
  'app.aura_no_discount': 'без скидки',
  'app.aura_on_term': 'на {term}',
  'app.aura_short_by': 'не хватает {amount}',
  'app.aura_pay': 'Оплатить {price}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.aura_balance_is': 'На балансе {balance}',
  'app.aura_balance_short': '{balance}, не хватает {missing}',
  'app.buy_queued': 'Включится {date}',
  'app.aura_have_promo': 'У меня есть промокод',
  'app.aura_for_term': 'за {term}',
  'app.buy_empty': 'Тарифов пока нет',
  'app.money': '{amount} ₽',
}

const base = golden<TariffsResponse>('tariffs')
// Второй тариф и скидка за длинный срок: 90 дней дешевле трёх по 30.
const tariffs: TariffsResponse = {
  tariffs: [
    { ...base.tariffs[0]!, periods: [{ days: 30, price: 25000, per_month: 25000, saving: 0 }, { days: 90, price: 67500, per_month: 22500, saving: 10 }] },
    { id: 2, name: 'Семья', traffic_bytes: 0, devices: 5, periods: [{ days: 30, price: 40000, per_month: 40000, saving: 0 }] },
  ],
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(params: Record<string, string>, ep: Record<string, unknown> = {}, me = golden<MeResponse>('me_no_sub')) {
  const quote = vi.fn(async () => golden<QuoteResponse>('quote_enough'))
  const all = { tariffs: vi.fn(async () => tariffs), quote, ...ep }
  const f = fakeApp(me, all as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Buy, { params }, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.terms, .state')).not.toBeNull())
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { ...r, ep: all }
}

const press = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().includes(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b?.click()
  flushSync()
}
const checked = (root: HTMLElement) => [...root.querySelectorAll('[role=radio][aria-checked=true]')].map((b) => b.textContent?.replace(/\s+/g, ' ').trim())

describe('покупка «Свет»', () => {
  it('без адреса: первый тариф и самый короткий срок, расчёт, оплата с баланса и подключение', async () => {
    const buy = vi.fn(async () => golden<BuyResponse>('buy'))
    const { root, ep } = await show({}, { buy })
    expect(root.querySelector('h1')?.textContent).toBe('Подписка')
    expect(checked(root)[0]).toContain('Месяц')
    expect(checked(root)[1]).toContain('1 месяц')
    expect(ep.quote).toHaveBeenCalledWith(1, 30)
    expect(root.textContent).toContain('На балансе 400 ₽')
    press(root, 'Оплатить 250 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
    expect(buy).toHaveBeenCalledWith(1, 30, 25000, expect.any(String))
  })

  it('срок списком: скидка и цена за месяц, выбор пересчитывает без смены адреса', async () => {
    const { root, ep } = await show({ tariff: '1' })
    expect(root.textContent).toContain('−10%')
    expect(root.textContent).toContain('225 ₽ в месяц')
    expect(root.textContent).toContain('без скидки')
    press(root, '3 месяца')
    expect(checked(root)[1]).toContain('3 месяца')
    expect(ep.quote).toHaveBeenLastCalledWith(1, 90)
    expect(window.location.hash).toBe('')
    press(root, 'Семья')
    expect(ep.quote).toHaveBeenLastCalledWith(2, 30)
    expect(root.querySelector('.au-dock')?.textContent).toContain('Семья')
  })

  it('не хватает денег: недостача в итоге, кнопка пополняет на разницу через покупку', async () => {
    const e = golden<ErrorBody>('buy_need_money')
    const buy = vi.fn(async () => Promise.reject(new ApiError(402, e)))
    const { root } = await show({ tariff: '1', days: '30' }, { quote: vi.fn(async () => golden<QuoteResponse>('quote_short')), buy })
    expect(root.querySelector('.au-dock')?.textContent).toContain('не хватает 250 ₽')
    press(root, 'Пополнить на 250 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/topup/15000'))
    expect(buy).toHaveBeenCalledOnce()
  })

  it('живая подписка: «Продление», свой тариф с меткой, срок из адреса, когда включится другой', async () => {
    const q: QuoteResponse = { ...golden<QuoteResponse>('quote_enough'), queued: true, starts_at: '2026-04-09T12:00:00Z' }
    const { root } = await show({ tariff: '2', days: '30' }, { quote: vi.fn(async () => q) }, golden<MeResponse>('me_with_sub'))
    expect(root.querySelector('h1')?.textContent).toBe('Продление')
    expect(root.querySelector('.au-head p')?.textContent?.replace(/\s+/g, ' ').trim()).toBe('Сейчас Месяц до 9 апреля')
    expect(root.querySelector('.own')?.closest('button')?.textContent).toContain('Месяц')
    expect(root.querySelector('.tag, .au-tile')).toBeNull()
    expect(checked(root)[0]).toContain('Семья')
    expect(root.textContent).toContain('Включится 09.04.2026')
  })

  it('«В подарок» ведёт на подарок с тем же выбором, промокод на свой экран', async () => {
    const { root } = await show({ tariff: '1', days: '90' })
    press(root, 'промокод')
    expect(window.location.hash).toBe('#/promo')
    press(root, 'В подарок')
    expect(window.location.hash).toBe('#/gift/1/90')
  })

  it('подарки и промокоды выключены: ни переключателя, ни строки промокода', async () => {
    const me = { ...golden<MeResponse>('me_no_sub'), features: ['app', 'balance'] }
    const { root } = await show({}, {}, me)
    expect(root.querySelector('[role=tablist]')).toBeNull()
    expect(root.textContent).not.toContain('промокод')
  })

  it('тарифов нет: пустой экран без кнопки оплаты', async () => {
    const { root } = await show({}, { tariffs: vi.fn(async () => ({ tariffs: [] })) })
    expect(root.textContent).toContain('Тарифов пока нет')
    expect(root.querySelector('.au-dock')).toBeNull()
  })
})
