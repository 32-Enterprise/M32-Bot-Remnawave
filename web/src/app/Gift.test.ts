import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { fakeApp, flushSync, render } from '../lib/testing/mountTexts'
import type { ErrorBody, GiftBuyResponse, GiftClaimResponse, GiftsResponse, MeResponse, TariffsResponse } from '../lib/types.gen'
import Gift from './Gift.svelte'
import GiftClaim from './GiftClaim.svelte'

const dict = {
  'app.gift_title': 'Подарить подписку',
  'app.gift_hint': 'Выберите тариф',
  'app.gift_pay': 'Подарить с баланса',
  'app.gift_ready': 'Подарок готов',
  'app.gift_ready_hint': 'Ссылка сработает один раз, до {date}',
  'app.gift_replayed': 'Подарок уже оформлен',
  'app.gift_qr': 'QR-код подарка',
  'app.gift_mine': 'Мои подарки',
  'app.gift_line': '{tariff}, {days} дн.',
  'app.gift_until': 'до {date}',
  'app.gift_status_open': 'ждёт получателя',
  'app.gift_status_refunded': 'вернулся на баланс',
  'app.gift_claim_open': 'У меня есть подарок',
  'app.gift_show': 'Показать ссылку',
  'app.gift_return': 'Вернуть деньги',
  'app.gift_returned': 'Вернулось {amount}',
  'app.gift_claim_title': 'Получить подарок',
  'app.gift_claim_label': 'Ссылка или код',
  'app.gift_claim_apply': 'Получить',
  'app.gift_claimed': 'Подарок получен: {tariff}, {days} дн.',
  'app.gift_claimed_queued': 'Включится позже: {tariff}',
  'app.buy_limits': 'Трафик: {traffic}. Устройства: {devices}',
  'app.buy_from': 'от {price}',
  'app.buy_days': '{days} дн.',
  'app.buy_price': 'Цена',
  'app.buy_balance': 'На балансе',
  'app.buy_missing': 'Не хватает',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.connect_copy': 'Скопировать',
  'app.ref_share': 'Поделиться',
  'app.money': '{amount} ₽',
  'app.gb': '{n} ГБ',
}

const tariffs = golden<TariffsResponse>('tariffs')
const rich: MeResponse = { ...golden<MeResponse>('me_no_sub'), balance: 30000 }
let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(params: Record<string, string>, ep: Record<string, unknown>, me: MeResponse = rich) {
  const f = fakeApp(me, {
    giftTariffs: vi.fn(async () => tariffs),
    gifts: vi.fn(async () => golden<GiftsResponse>('gifts')),
    ...ep,
  } as never)
  await f.loader.reload()
  const r = render(Gift, { params }, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.querySelector('.card, .state')).not.toBeNull())
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return r
}

const click = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().includes(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b?.click()
  flushSync()
}

describe('Gift', () => {
  it('список тарифов, мои подарки и переход к получению', async () => {
    const { root } = await show({}, {})
    expect(root.textContent).toContain('Месяц')
    expect(root.textContent).toContain('Мои подарки')
    expect(root.textContent).toContain('Месяц, 30 дн.')
    expect(root.textContent).toContain('ждёт получателя, до 09.04.2026')
    click(root, 'У меня есть подарок')
    expect(window.location.hash).toBe('#/gift/claim')
  })

  it('тариф и сроки ведут на подтверждение', async () => {
    const { root } = await show({}, {})
    click(root, 'Месяц')
    expect(window.location.hash).toBe('#/gift/1')
    stop?.()
    const next = await show({ tariff: '1' }, {})
    click(next.root, '90 дн.')
    expect(window.location.hash).toBe('#/gift/1/90')
  })

  it('хватает денег: покупка с ключом, ссылка и QR', async () => {
    const giftBuy = vi.fn(async () => golden<GiftBuyResponse>('gift_buy'))
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy })
    expect(root.textContent).toContain('250 ₽')
    expect(root.textContent).toContain('300 ₽')
    expect(root.textContent).not.toContain('Не хватает')
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(root.textContent).toContain('Подарок готов'))
    expect(giftBuy).toHaveBeenCalledWith(1, 30, 25000, expect.stringMatching(/^[A-Za-z0-9_-]{16,64}$/))
    const link = golden<GiftBuyResponse>('gift_buy').link
    expect(root.querySelector('code')?.textContent).toBe(link)
    expect(root.querySelector('svg.qr')).not.toBeNull()
    expect(root.textContent).toContain('до 09.04.2026')
  })

  it('не хватает: недостача и пополнение на разницу', async () => {
    const e = golden<ErrorBody>('gift_need_money')
    const giftBuy = vi.fn(async () => Promise.reject(new ApiError(402, e)))
    const poor: MeResponse = { ...rich, balance: 10000 }
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy }, poor)
    expect(root.textContent).toContain('Не хватает')
    expect(root.textContent).not.toContain('Подарить с баланса')
    click(root, 'Пополнить на 150 ₽')
    await vi.waitFor(() => expect(window.location.hash).toBe('#/topup/15000'))
  })

  it('повтор с тем же ключом даёт «уже оформлен» без ссылки', async () => {
    const giftBuy = vi.fn(async (): Promise<GiftBuyResponse> => ({ code: '', link: '', expires_at: '2026-04-09T12:00:00Z', replayed: true }))
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy })
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(root.textContent).toContain('Подарок уже оформлен'))
    expect(root.querySelector('code')).toBeNull()
  })

  it('ошибка покупки: текст и код, ссылки нет', async () => {
    const e = { ...golden<ErrorBody>('error_not_found'), code: 'E5074', text: 'Подарки выключены' }
    const giftBuy = vi.fn(async () => Promise.reject(new ApiError(409, e)))
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy })
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E5074'))
    expect(root.querySelector('code')).toBeNull()
  })

  it('цена изменилась: E3016, ничего не куплено, на экране новая цена', async () => {
    const e = { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' }
    const giftBuy = vi.fn(async () => Promise.reject(new ApiError(409, e)))
    const dearer: TariffsResponse = { tariffs: tariffs.tariffs.map((x) => ({ ...x, periods: x.periods.map((p) => (p.days === 30 ? { ...p, price: 27000 } : p)) })) }
    const list = vi.fn().mockResolvedValueOnce(tariffs).mockResolvedValue(dearer)
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy, giftTariffs: list })
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E3016'))
    expect(giftBuy).toHaveBeenCalledWith(1, 30, 25000, expect.any(String))
    await vi.waitFor(() => expect(root.textContent).toContain('270 ₽'))
    expect(root.querySelector('code')).toBeNull()
  })

  it('после обрыва связи повтор шлёт тот же ключ', async () => {
    const giftBuy = vi.fn().mockRejectedValueOnce(new NetworkError()).mockResolvedValue(golden<GiftBuyResponse>('gift_buy'))
    const { root } = await show({ tariff: '1', days: '30' }, { giftBuy })
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(giftBuy).toHaveBeenCalledTimes(1))
    await vi.waitFor(() => expect((root.querySelector('button.btn') as HTMLButtonElement).disabled).toBe(false))
    click(root, 'Подарить с баланса')
    await vi.waitFor(() => expect(giftBuy).toHaveBeenCalledTimes(2))
    expect(giftBuy.mock.calls[1]?.[3]).toBe(giftBuy.mock.calls[0]?.[3])
  })
})

describe('Gift: мои подарки', () => {
  it('ссылка незабранного подарка показывается заново', async () => {
    const giftShow = vi.fn(async () => golden<GiftBuyResponse>('gift_buy'))
    const { root } = await show({}, { giftShow })
    click(root, 'Показать ссылку')
    await vi.waitFor(() => expect(root.textContent).toContain('Подарок готов'))
    expect(giftShow).toHaveBeenCalledWith(golden<GiftsResponse>('gifts').gifts[0]?.id)
    expect(root.querySelector('code')?.textContent).toBe(golden<GiftBuyResponse>('gift_buy').link)
  })

  it('возврат: деньги на баланс, список обновляется', async () => {
    const giftCancel = vi.fn(async () => ({ refunded: 25000 }))
    const gifts = vi.fn(async () => golden<GiftsResponse>('gifts'))
    const { root } = await show({}, { giftCancel, gifts })
    click(root, 'Вернуть деньги')
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Вернулось 250 ₽'))
    expect(giftCancel).toHaveBeenCalledOnce()
    await vi.waitFor(() => expect(gifts).toHaveBeenCalledTimes(2))
  })

  it('возврат: второе нажатие не уходит, пока идёт первое; после возврата подарок вернулся, кнопок нет', async () => {
    let done: (r: { refunded: number }) => void = () => {}
    const giftCancel = vi.fn(() => new Promise<{ refunded: number }>((r) => (done = r)))
    // Список отвечает один раз: тихое перечитывание после возврата не кончается, на экране то, что положил поток.
    const gifts = vi.fn().mockResolvedValueOnce(golden<GiftsResponse>('gifts')).mockReturnValue(new Promise(() => {}))
    const { root } = await show({}, { giftCancel, gifts })
    click(root, 'Вернуть деньги')
    click(root, 'Вернуть деньги')
    expect(giftCancel).toHaveBeenCalledOnce()
    done({ refunded: 25000 })
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Вернулось 250 ₽'))
    expect(root.textContent).toContain('вернулся на баланс')
    expect([...root.querySelectorAll('button')].some((b) => b.textContent?.includes('Вернуть деньги'))).toBe(false)
    expect(root.querySelector('[role=alert]')).toBeNull()
  })

  it('ошибка возврата: текст и код', async () => {
    const e = golden<ErrorBody>('gift_claimed_error')
    const giftCancel = vi.fn(async () => Promise.reject(new ApiError(409, e)))
    const { root } = await show({}, { giftCancel })
    click(root, 'Вернуть деньги')
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E5071'))
  })
})

describe('GiftClaim', () => {
  async function claimScreen(ep: Record<string, unknown>) {
    const f = fakeApp(rich, ep as never)
    await f.loader.reload()
    const r = render(GiftClaim, {}, dict, f.extra)
    stop = r.unmount
    return r
  }
  const submit = async (root: HTMLElement, text: string) => {
    const input = root.querySelector('input') as HTMLInputElement
    input.value = text
    input.dispatchEvent(new Event('input', { bubbles: true }))
    flushSync()
    root.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
    flushSync()
  }

  it('получение: итог с тарифом и сроком', async () => {
    const giftClaim = vi.fn(async () => golden<GiftClaimResponse>('gift_claim'))
    const { root } = await claimScreen({ giftClaim })
    await submit(root, '  https://t.me/bot?start=g_aaaaaaaaaaaaaaaaaaaaaaaaaa ')
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Подарок получен: Месяц, 30 дн.'))
    expect(giftClaim).toHaveBeenCalledWith('https://t.me/bot?start=g_aaaaaaaaaaaaaaaaaaaaaaaaaa')
  })

  it('ждущая смена: другой текст', async () => {
    const giftClaim = vi.fn(async () => ({ ...golden<GiftClaimResponse>('gift_claim'), queued: true }))
    const { root } = await claimScreen({ giftClaim })
    await submit(root, 'aaaaaaaaaaaaaaaaaaaaaaaaaa')
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Включится позже'))
  })

  it('уже получен: текст и код ошибки', async () => {
    const e = golden<ErrorBody>('gift_claimed_error')
    const giftClaim = vi.fn(async () => Promise.reject(new ApiError(409, e)))
    const { root } = await claimScreen({ giftClaim })
    await submit(root, 'aaaaaaaaaaaaaaaaaaaaaaaaaa')
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E5071'))
    expect(root.querySelector('[role=status]')).toBeNull()
  })

  it('пустое поле не отправляется', async () => {
    const giftClaim = vi.fn(async () => golden<GiftClaimResponse>('gift_claim'))
    const { root } = await claimScreen({ giftClaim })
    await submit(root, '   ')
    expect(giftClaim).not.toHaveBeenCalled()
    expect((root.querySelector('button.btn') as HTMLButtonElement).disabled).toBe(true)
  })
})
