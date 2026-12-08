import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { BuyResponse, ErrorBody, MeResponse, QuoteResponse, TariffsResponse } from '../../../lib/types.gen'
import Buy from './Buy.svelte'
import Trial from './Trial.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.days_forms': 'день|дня|дней',
  'app.card_months': '{n|месяц|месяца|месяцев}',
  'app.card_no_discount': 'без скидки',
  'app.card_yours': 'Ваш тариф',
  'app.card_now': 'Сейчас у вас {tariff} до {date}.',
  'app.card_adds': 'Новый срок добавится к нему.',
  'app.card_for_me': 'Себе',
  'app.card_as_gift': 'В подарок',
  'app.card_pay': 'Оплатить {price}',
  'app.card_short': ', не хватает {amount}',
  'app.card_promo_row': 'Есть промокод',
  'app.card_for': 'за {price}',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.trial_pay': 'Оплатить {price}',
  'app.trial_unavailable': 'Недоступен',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(comp: typeof Buy, me: MeResponse, ep: Record<string, unknown> = {}, params: Record<string, string> = {}) {
  const all = {
    tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    quote: vi.fn(async () => golden<QuoteResponse>('quote_enough')),
    ...ep,
  }
  const f = fakeApp(me, all as never)
  await f.loader.reload()
  const r = render(comp, { params }, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.terms')).not.toBeNull())
  return { ...r, ep: all }
}

const button = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll<HTMLButtonElement>('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim() === text)
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  return b!
}
const press = (root: HTMLElement, text: string) => {
  button(root, text).click()
  flushSync()
}
const sub = () => ({ ...golden<MeResponse>('me_with_sub'), app_name: 'Север VPN' })

describe('покупка вида «Карта»', () => {
  it('лента карт с «Ваш тариф», сроки месяцами, итог с баланса и «Оплатить»', async () => {
    const { root } = await show(Buy, sub())
    const card = root.querySelector('[role=radio][aria-checked=true].plate')!
    expect(card.textContent).toContain('Месяц')
    expect(card.textContent).toContain('Ваш тариф')
    expect(root.querySelector('.terms')?.textContent).toContain('1 месяц')
    expect(root.querySelector('.terms')?.textContent).toContain('3 месяца')
    expect(root.querySelector('.lead')?.textContent).toContain('Сейчас у вас Месяц до 9 апреля.')
    await vi.waitFor(() => expect(button(root, 'Оплатить 250 ₽').disabled).toBe(false))
    expect(root.querySelector('.lead')?.textContent).toContain('Новый срок добавится к нему.')
  })

  it('выбор срока пересчитывает сумму, оплата покупает и ведёт на подключение', async () => {
    const buy = vi.fn(async () => golden<BuyResponse>('buy'))
    const { root, ep } = await show(Buy, sub(), { buy })
    ;[...root.querySelectorAll<HTMLElement>('.terms [role=radio]')].find((b) => b.textContent?.includes('3 месяца'))?.click()
    flushSync()
    await vi.waitFor(() => expect(ep.quote).toHaveBeenLastCalledWith(1, 90))
    await vi.waitFor(() => expect(button(root, 'Оплатить 250 ₽').disabled).toBe(false))
    press(root, 'Оплатить 250 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
    expect(buy).toHaveBeenCalledWith(1, 90, 25000, expect.any(String))
  })

  it('не хватает: недостача у баланса, «Пополнить на разницу» ведёт на пополнение', async () => {
    const buy = vi.fn(async () => Promise.reject(new ApiError(402, golden<ErrorBody>('buy_need_money'))))
    const { root } = await show(Buy, sub(), { quote: vi.fn(async () => golden<QuoteResponse>('quote_short')), buy })
    await vi.waitFor(() => expect(root.textContent).toContain('не хватает 250 ₽'))
    press(root, 'Пополнить на 250 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/topup/15000'))
  })

  it('«В подарок» и промокод ведут на свои экраны, выключенные пропадают', async () => {
    const { root } = await show(Buy, sub())
    press(root, 'В подарок')
    expect(window.location.hash).toBe('#/gift')
    press(root, 'Есть промокод')
    expect(window.location.hash).toBe('#/promo')
    stop?.()
    const off = await show(Buy, { ...sub(), features: ['app', 'balance'] })
    expect(off.root.textContent).not.toContain('В подарок')
    expect(off.root.textContent).not.toContain('Есть промокод')
  })

  it('лента карт встаёт на выбранный тариф: свой, если адрес ничего не говорит', async () => {
    const one = golden<TariffsResponse>('tariffs').tariffs[0]!
    const tariffs = vi.fn(async () => ({ tariffs: [one, { ...one, id: 2, name: 'Семья' }, { ...one, id: 3, name: 'Год' }] }))
    const left = vi.spyOn(HTMLElement.prototype, 'offsetLeft', 'get').mockImplementation(function (this: HTMLElement) {
      return Number(this.dataset.id ?? 0) * 100
    })
    const scroll = vi.spyOn(Element.prototype, 'scrollTo').mockImplementation(() => {})
    try {
      const me = sub()
      const { root } = await show(Buy, { ...me, sub: { ...me.sub!, tariff_id: 2 } }, { tariffs })
      expect(root.querySelector('[role=radio][aria-checked=true].plate')?.textContent).toContain('Семья')
      expect(scroll).toHaveBeenCalledWith({ left: 200, behavior: 'instant' })
    } finally {
      left.mockRestore()
      scroll.mockRestore()
    }
  })

  it('без подписки нет строки «Сейчас у вас» и отметки «Ваш тариф»', async () => {
    const { root } = await show(Buy, golden<MeResponse>('me_no_sub'))
    expect(root.querySelector('.lead')).toBeNull()
    expect(root.textContent).not.toContain('Ваш тариф')
  })
})

describe('платный пробный вида «Карта»', () => {
  const offer = { price: 1000, days: 3, free_too: false }

  it('карта с днями и ценой, оплата пробного с тарифом и сроком после него', async () => {
    const paidTrial = vi.fn(async () => ({}))
    const { root } = await show(Trial, { ...golden<MeResponse>('me_no_sub'), paid_trial: offer }, { paidTrial })
    expect(root.querySelector('.days')?.textContent).toBe('3дня')
    expect(root.textContent).toContain('за 10 ₽')
    press(root, 'Оплатить 10 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
    expect(paidTrial).toHaveBeenCalledWith(1, 30, 1000, expect.any(String))
  })

  it('предложения нет: так и сказано, кнопки нет', async () => {
    const f = fakeApp(golden<MeResponse>('me_no_sub'), { tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')) } as never)
    await f.loader.reload()
    const r = render(Trial, { params: {} }, dict, f.extra)
    stop = r.unmount
    expect(r.root.textContent).toContain('Недоступен')
    expect(r.root.querySelector('button.btn')).toBeNull()
  })
})
