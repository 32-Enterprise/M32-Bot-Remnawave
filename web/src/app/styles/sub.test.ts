import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../lib/testing/mountTexts'
import type { ConnectResponse, ErrorBody, MeResponse, RecurringView } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import AuraSub from './aura/screens/Sub.svelte'
import CardSub from './card/Sub.svelte'
import WalletMore from './wallet/More.svelte'
import WalletSub from './wallet/Sub.svelte'

// Что можно сделать с подпиской, одинаково во всех видах: докупка по предложению ядра, ждущую смену подарком не отменить,
// блок автоплатежа только при согласии, кнопки автоплатежа несут показанные тариф и сумму, выход в браузере.
const SUB = { card: CardSub, wallet: WalletSub, aura: AuraSub } as const

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  document.querySelectorAll('[role="dialog"]').forEach((d) => d.closest('.layer')?.remove())
  window.location.hash = ''
})

async function show(style: keyof typeof SUB, me: MeResponse, over: Record<string, unknown> = {}, ctx: Record<string, unknown> = {}, screen = SUB[style]) {
  const ep = {
    connect: vi.fn(async () => golden<ConnectResponse>('connect')),
    devices: vi.fn(async () => ({ devices: [] })),
    recurringOff: vi.fn(async () => ({})),
    recurringConfirm: vi.fn(async (..._a: unknown[]) => ({})),
    ...over,
  }
  const f = fakeApp(me, ep as never, { style, ...ctx })
  await f.loader.reload()
  const dict = { 'app.sub_add_traffic': '+{gb} ГБ', 'app.money': '{amount} ₽', 'app.wallet_addon_q': '{what} за {price}?' }
  const r = render(screen, {}, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { root: r.root, ep }
}

const text = (root: HTMLElement) => root.textContent?.replace(/\s+/g, ' ') ?? ''
const press = (root: HTMLElement, label: string) => {
  const b = [...root.querySelectorAll<HTMLElement>('button, [role=button]')].find((x) => text(x as HTMLElement).includes(label))
  expect(b, label).toBeDefined()
  b!.click()
  flushSync()
}

const addons = golden<MeResponse>('me_addons')
const queued = golden<MeResponse>('me_plan_queued')
const active = golden<RecurringView>('recurring_active')
const withSub = golden<MeResponse>('me_with_sub')

describe.each(Object.keys(SUB) as (keyof typeof SUB)[])('подписка в виде %s', (style) => {
  it('докупка по предложению ядра: нет предложения (пробная, без лимитов), нет и строк', async () => {
    const offer = await show(style, addons)
    expect(text(offer.root)).toContain('app.sub_add_device')
    stop?.()
    const none = await show(style, { ...addons, addons: { traffic: [], device_price: 0 } })
    expect(text(none.root)).not.toContain('app.sub_add_device')
  })

  it('устройство докупается по показанной цене; цена изменилась: главная перечитана, на экране новая цена', async () => {
    const changed = new ApiError(409, { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' })
    let current = addons
    const buyDevice = vi.fn(async (..._a: unknown[]) => {
      current = { ...addons, addons: { ...addons.addons, device_price: 30000 } } // цену подняли до нажатия
      throw changed
    })
    const me = createLoader(async () => current)
    await me.reload()
    const r = await show(style, addons, { buyDevice }, { me })
    press(r.root, 'app.sub_add_device')
    const sheet = () => document.querySelector<HTMLElement>('[role="dialog"]')
    if (style === 'wallet') press(sheet()!, 'app.trial_pay')
    await vi.waitFor(() => expect(buyDevice).toHaveBeenCalledWith(10000, expect.any(String)))
    await vi.waitFor(() => expect(text(r.root)).toContain('300 ₽'))
    if (style === 'wallet') expect(text(sheet()!)).toContain('app.sub_add_device за 300 ₽?')
  })

  it('пакет трафика докупается по показанной цене; цена изменилась: главная перечитана, на экране новая цена', async () => {
    const changed = new ApiError(409, { ...golden<ErrorBody>('error_not_found'), code: 'E3016', text: 'Цена изменилась' })
    let current = addons
    const buyTraffic = vi.fn(async (..._a: unknown[]) => {
      const traffic = addons.addons.traffic.map((p) => (p.gb === 10 ? { ...p, price: 45000 } : p)) // цену подняли до нажатия
      current = { ...addons, addons: { ...addons.addons, traffic } }
      throw changed
    })
    const me = createLoader(async () => current)
    await me.reload()
    const r = await show(style, addons, { buyTraffic }, { me })
    press(r.root, '+10 ГБ')
    const sheet = () => document.querySelector<HTMLElement>('[role="dialog"]')
    if (style === 'wallet') press(sheet()!, 'app.trial_pay')
    await vi.waitFor(() => expect(buyTraffic).toHaveBeenCalledWith(10, 15000, expect.any(String)))
    await vi.waitFor(() => expect(text(r.root)).toContain('450 ₽'))
    if (style === 'wallet') expect(text(sheet()!)).toContain('+10 ГБ за 450 ₽?')
  })

  it('ждущую смену можно отменить, смену подарком нельзя', async () => {
    const own = await show(style, queued)
    expect(text(own.root)).toContain('app.sub_next')
    expect([...own.root.querySelectorAll('button')].some((b) => text(b).includes('app.sub_cancel'))).toBe(true)
    stop?.()
    const gift = await show(style, { ...queued, sub: { ...queued.sub!, next: { ...queued.sub!.next!, gift: true } } })
    expect(text(gift.root)).toContain('app.sub_next_gift')
    expect([...gift.root.querySelectorAll('button')].some((b) => text(b).includes('app.sub_cancel'))).toBe(false)
  })

  it('автоплатёж: без согласия блока нет, с согласием «Отключить», на паузе по цене подтверждение с тарифом и суммой', async () => {
    const none = await show(style, { ...withSub, recurring: { ...active, consent: null } })
    expect(text(none.root)).not.toContain('app.autopay_off')
    stop?.()
    const on = await show(style, { ...withSub, recurring: active })
    press(on.root, 'app.autopay_off')
    await vi.waitFor(() => expect(on.ep.recurringOff).toHaveBeenCalledOnce())
    stop?.()
    const proposal = { tariff_id: 7, tariff: 'Месяц', days: 30, amount: 30000 }
    const consent = { ...active.consent!, status: 'paused', why: 'price', can_confirm: true, proposal }
    const paused = await show(style, { ...withSub, recurring: { ...active, consent } })
    press(paused.root, 'app.autopay_confirm')
    await vi.waitFor(() => expect(paused.ep.recurringConfirm).toHaveBeenCalledWith(7, 30000))
  })

  it('в браузере «Выйти» выходит на этом устройстве, в Telegram кнопки нет', async () => {
    const logout = vi.fn(async () => {})
    // У «Кошелька» выход на экране «Ещё», у остальных на экране подписки.
    const screen = style === 'wallet' ? (WalletMore as typeof CardSub) : SUB[style]
    const web = await show(style, withSub, {}, { session: { logout } }, screen)
    const out = [...web.root.querySelectorAll<HTMLElement>('button, [role=button]')].find((b) => text(b).trim() === 'app.logout')
    expect(out).toBeDefined()
    out!.click()
    expect(logout).toHaveBeenCalledWith(false)
    stop?.()
    const tg = await show(style, withSub, {}, { session: { logout }, tg: { openTelegramLink: vi.fn() } }, screen)
    expect([...tg.root.querySelectorAll('button')].some((b) => text(b).trim() === 'app.logout')).toBe(false)
  })

  it('без подписки в браузере тоже есть «Выйти» и «Выйти на всех устройствах» с подтверждением', async () => {
    const logout = vi.fn(async () => {})
    const screen = style === 'wallet' ? (WalletMore as typeof CardSub) : SUB[style]
    const web = await show(style, golden<MeResponse>('me_no_sub'), {}, { session: { logout } }, screen)
    const exact = (label: string) => [...document.querySelectorAll<HTMLElement>('button, [role=button]')].filter((b) => text(b).trim() === label)
    expect(exact('app.logout')).toHaveLength(1)
    exact('app.logout')[0]!.click()
    expect(logout).toHaveBeenCalledWith(false)
    const all = exact('app.logout_all')
    expect(all).toHaveLength(1)
    all[0]!.click()
    flushSync()
    // Подтверждение: шторка с той же кнопкой или кнопка «Точно выйти везде?» на месте прежней.
    const sure = [...exact('app.logout_all'), ...exact('app.logout_all_confirm')].find((b) => b !== all[0])
    expect(sure).toBeDefined()
    sure!.click()
    expect(logout).toHaveBeenCalledWith(true)
  })
})
