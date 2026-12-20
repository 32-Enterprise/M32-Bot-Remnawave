import type { Component } from 'svelte'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ErrorBody, GiftBuyResponse, GiftClaimResponse, GiftsResponse, MeResponse, TariffsResponse } from '../../../lib/types.gen'
import Claim from './Claim.svelte'
import Gift from './Gift.svelte'
import Sub from './Sub.svelte'

const dict = {
  'app.money': '{amount} ₽',
  'app.days_forms': 'день|дня|дней',
  'app.home_until': 'до {date}',
  'app.sub_until': 'Действует до',
  'app.card_autorenew': 'Автопродление',
  'app.card_on': 'включено',
  'app.card_off_state': 'выключено',
  'app.sub_revoke': 'Выпустить новую ссылку',
  'app.sub_revoke_confirm': 'Точно? Старая ссылка перестанет работать',
  'app.devices_cancel': 'Отмена',
  'app.sub_add_traffic': '+{gb} ГБ трафика',
  'app.sub_add_device': '+1 устройство',
  'app.buy_topup_diff': 'Пополнить на {amount}',
  'app.home_buy': 'Купить подписку',
  'app.sub_next': 'С {date} тариф {tariff}.',
  'app.sub_cancel': 'Отменить смену тарифа',
  'app.sub_cancel_confirm': 'Точно отменить?',
  'app.gift_pay': 'Оплатить подарок',
  'app.gift_ready_hint': 'Ссылка работает до {date}',
  'app.connect_copy': 'Скопировать',
  'app.card_months': '{n|месяц|месяца|месяцев}',
  'app.gift_claim_apply': 'Получить',
  'app.gift_claimed': 'Подарок ваш: {tariff}, {days} дней',
  'app.home_connect': 'Подключить',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const me = (over: Partial<MeResponse> = {}): MeResponse => ({ ...golden<MeResponse>('me_with_sub'), app_name: 'Север VPN', ...over })
const fail = (e: ErrorBody) => Promise.reject(new ApiError(402, e))

async function show(comp: Component<never>, m: MeResponse, ep: Record<string, unknown> = {}, props: Record<string, unknown> = {}) {
  const sub = golden<GiftClaimResponse>('gift_claim').sub
  const all = {
    autorenew: vi.fn(async () => sub),
    revokeLink: vi.fn(async () => ({})),
    buyTraffic: vi.fn(async () => sub),
    cancelPlan: vi.fn(async () => sub),
    giftTariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    gifts: vi.fn(async () => golden<GiftsResponse>('gifts')),
    giftBuy: vi.fn(async () => golden<GiftBuyResponse>('gift_buy')),
    giftClaim: vi.fn(async () => golden<GiftClaimResponse>('gift_claim')),
    ...ep,
  }
  const f = fakeApp(m, all as never)
  await f.loader.reload()
  const r = render(comp as Component<Record<string, unknown>>, props, dict, f.extra)
  stop = r.unmount
  await vi.waitFor(() => expect(r.root.firstElementChild).not.toBeNull())
  return { ...r, ep: all }
}

const button = (root: ParentNode, text: string) => {
  const b = [...root.querySelectorAll<HTMLButtonElement>('button')].find((x) => x.textContent?.replace(/\s+/g, ' ').trim().startsWith(text))
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  return b!
}
const press = (root: ParentNode, text: string) => {
  button(root, text).click()
  flushSync()
}

describe('подписка вида «Карта»', () => {
  it('карта со сроком, строки фактов и автопродление переключателем', async () => {
    const { root, ep } = await show(Sub, me())
    expect(root.querySelector('.plate .days')?.textContent).toBe('28дней')
    expect(root.textContent).toContain('Действует до')
    const sw = root.querySelector<HTMLButtonElement>('[aria-label^="Автопродление"]')!
    expect(sw.getAttribute('aria-label')).toBe('Автопродление: выключено')
    sw.click()
    await vi.waitFor(() => expect(ep.autorenew).toHaveBeenCalledWith(true))
  })

  it('новая ссылка только после шторки', async () => {
    const { root, ep } = await show(Sub, me())
    press(root, 'Выпустить новую ссылку')
    const sheet = document.querySelector('.sheet')!
    expect(sheet.querySelector('h2')?.textContent).toBe('Точно? Старая ссылка перестанет работать')
    expect(ep.revokeLink).not.toHaveBeenCalled()
    press(sheet, 'Выпустить новую ссылку')
    await vi.waitFor(() => expect(ep.revokeLink).toHaveBeenCalled())
  })

  it('докупка трафика, не хватает денег: пополнение на разницу', async () => {
    const { root } = await show(Sub, { ...golden<MeResponse>('me_addons') }, { buyTraffic: vi.fn(() => fail(golden<ErrorBody>('buy_need_money'))) })
    press(root, '+10 ГБ трафика')
    await vi.waitFor(() => expect(root.querySelector('.error')).not.toBeNull())
    press(root, 'Пополнить на')
    expect(window.location.hash).toMatch(/^#\/topup\/\d+$/)
  })

  it('ждущая смена тарифа отменяется через шторку', async () => {
    const { root, ep } = await show(Sub, golden<MeResponse>('me_plan_queued'))
    press(root, 'Отменить смену тарифа')
    press(document.querySelector('.sheet')!, 'Отменить смену тарифа')
    await vi.waitFor(() => expect(ep.cancelPlan).toHaveBeenCalled())
  })

  it('без подписки: подсказка и «Купить подписку»', async () => {
    const { root } = await show(Sub, golden<MeResponse>('me_no_sub'))
    expect(root.querySelector('.plate')).toBeNull()
    press(root, 'Купить подписку')
    expect(window.location.hash).toBe('#/buy')
  })
})

describe('подарок вида «Карта»', () => {
  it('оплата с баланса показывает карту подарка с кодом', async () => {
    const { root, ep } = await show(Gift, me(), {}, { params: {} })
    await vi.waitFor(() => expect(button(root, 'Оплатить подарок').disabled).toBe(false))
    press(root, 'Оплатить подарок')
    await vi.waitFor(() => expect(ep.giftBuy).toHaveBeenCalled())
    await vi.waitFor(() => expect(root.querySelector('.code')).not.toBeNull())
    expect(root.textContent).toContain('Ссылка работает до')
  })

  it('получить подарок: код из поля, потом «Подключить»', async () => {
    const { root, ep } = await show(Claim, me())
    const area = root.querySelector('textarea')!
    area.value = ' abc '
    area.dispatchEvent(new Event('input'))
    flushSync()
    press(root, 'Получить')
    await vi.waitFor(() => expect(ep.giftClaim).toHaveBeenCalledWith('abc'))
    await vi.waitFor(() => expect(root.textContent).toContain('Подарок ваш: Месяц, 30 дней'))
    press(root, 'Подключить')
    expect(window.location.hash).toBe('#/connect')
  })
})
