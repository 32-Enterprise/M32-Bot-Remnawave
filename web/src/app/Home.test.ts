import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api'
import { flushSync, fakeApp, render } from '../lib/testing/mountTexts'
import { golden } from '../lib/testing/golden'
import type { ConnectResponse, DevicesResponse, ErrorBody, MeResponse, SubView, TariffsResponse } from '../lib/types.gen'
import Home from './Home.svelte'

const dict = {
  'app.home_status_active': 'Активна',
  'app.home_status_trial': 'Пробная',
  'app.home_status_expired': 'Истекла',
  'app.home_status_none': 'Нет подписки',
  'app.home_status_grace': 'Ограниченный доступ',
  'app.home_until': 'до {date}',
  'app.days_forms': 'день|дня|дней',
  'app.home_connect': 'Подключить',
  'app.home_trial': 'Попробовать бесплатно',
  'app.home_buy': 'Купить',
  'app.home_renew': 'Продлить',
  'app.home_balance': 'Баланс',
  'app.money': '{amount} ₽',
  'app.tile_support': 'Поддержка',
  'app.home_link': 'Ссылка подписки',
  'app.home_copy': 'Скопировать',
  'app.connect_copied': 'Скопировано',
  'app.home_devices_of': '{n} из {max}',
  'app.home_price_from': 'от {price}',
  'app.buy_days': '{days|день|дня|дней}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(me: MeResponse, ep: Record<string, unknown> = {}) {
  const f = fakeApp(me, ep as never)
  await f.loader.reload()
  const r = render(Home, {}, dict, f.extra)
  stop = r.unmount
  return { ...r, ...f }
}

const buttons = (root: HTMLElement) => [...root.querySelectorAll('button')].map((b) => b.textContent?.trim() ?? '')

describe('Home', () => {
  it('активная подписка: статус, дни, дата и «Подключить»', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(root.textContent).toContain('Активна')
    expect(root.querySelector('.days b')?.textContent).toBe('28')
    expect(root.textContent).toContain('до 09.04.2026 · Месяц')
    expect(root.textContent).toContain('750 ₽')
    expect(buttons(root)).toContain('Подключить')
    expect(buttons(root)).not.toContain('Попробовать бесплатно')
  })

  it('выключенные разделы: нет их строк, шкалы устройств, баланса и поддержки', async () => {
    const devices = vi.fn(async () => golden<DevicesResponse>('devices'))
    const me = { ...golden<MeResponse>('me_with_sub'), features: ['app', 'trial'] }
    const { root } = await show(me, { devices })
    const b = buttons(root)
    for (const key of ['app.tile_ref', 'app.tile_history', 'Поддержка']) {
      expect(b).not.toContain(key)
    }
    expect(root.textContent).not.toContain('app.sub_devices')
    expect(devices).not.toHaveBeenCalled()
    expect(root.querySelector('.wallet')).toBeNull()
  })

  it('всё включено: строки разделов, баланс, трафик и устройства', async () => {
    const devices = vi.fn(async () => golden<DevicesResponse>('devices'))
    const { root } = await show(golden<MeResponse>('me_with_sub'), { devices })
    const b = buttons(root)
    for (const key of ['app.tile_ref', 'app.tile_history', 'Поддержка']) {
      expect(b).toContain(key)
    }
    expect(root.querySelector('.wallet')?.textContent).toContain('750 ₽')
    expect(root.textContent).toContain('app.sub_traffic')
    // Устройства шкалой: занято 2 из 3, по отрезку на устройство.
    await vi.waitFor(() => expect(root.querySelector('[role=meter]')?.getAttribute('aria-valuenow')).toBe('2'))
    expect(root.textContent).toContain('2 из 3')
    expect(root.querySelectorAll('[role=meter] i')).toHaveLength(3)
    expect(root.querySelectorAll('[role=meter] i.on')).toHaveLength(2)
  })

  it('иконка и название сервиса в герое', async () => {
    const { root } = await show({ ...golden<MeResponse>('me_with_sub'), app_name: 'Север VPN' })
    expect(root.querySelector('img')?.getAttribute('src')).toBe('/app/icon.png')
    expect(root.querySelector('.hero')?.textContent).toContain('Север VPN')
  })

  it('ссылка подписки копируется в буфер', async () => {
    const connect = vi.fn(async () => golden<ConnectResponse>('connect'))
    const writeText = vi.fn(async () => {})
    const f = fakeApp(golden<MeResponse>('me_with_sub'), { connect } as never, { win: { navigator: { clipboard: { writeText } } } as unknown as Window })
    await f.loader.reload()
    const r = render(Home, {}, dict, f.extra)
    stop = r.unmount
    await vi.waitFor(() => expect(r.root.textContent).toContain('sub.test/ref-1/0'))
    ;[...r.root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Скопировать')?.click()
    await vi.waitFor(() => expect(r.root.textContent).toContain('Скопировано'))
    expect(writeText).toHaveBeenCalledWith('https://sub.test/ref-1/0')
  })

  it('«Продлить» с ценой короткого срока своего тарифа ведёт на покупку этого тарифа', async () => {
    const tariffs = vi.fn(async () => golden<TariffsResponse>('tariffs'))
    const { root } = await show(golden<MeResponse>('me_with_sub'), { tariffs })
    await vi.waitFor(() => expect(root.querySelector('.strip')?.textContent).toContain('250 ₽'))
    expect(root.querySelector('.strip')?.textContent).toContain('Месяц · 30 дней')
    root.querySelector<HTMLButtonElement>('.strip')?.click()
    flushSync()
    expect(window.location.hash).toBe('#/buy/1')
  })

  it('«Подключить» ведёт на подключение', async () => {
    const { root, router } = await show(golden<MeResponse>('me_with_sub'))
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Подключить')?.click()
    flushSync()
    expect(window.location.hash).toBe('#/connect')
    expect(router.canBack()).toBe(true)
  })

  it('нет подписки, пробный доступен: «Попробовать бесплатно» и полоса «Купить» с ценой «от»', async () => {
    const tariffs = vi.fn(async () => golden<TariffsResponse>('tariffs'))
    const { root } = await show(golden<MeResponse>('me_no_sub'), { tariffs })
    expect(root.textContent).toContain('Нет подписки')
    const b = buttons(root)
    expect(b).toContain('Попробовать бесплатно')
    expect(b).not.toContain('Подключить')
    expect(root.querySelector('.days')).toBeNull()
    await vi.waitFor(() => expect(root.querySelector('.strip')?.textContent).toContain('от 250 ₽'))
    expect(root.querySelector('.strip')?.textContent).toContain('Купить')
    root.querySelector<HTMLButtonElement>('.strip')?.click()
    flushSync()
    expect(window.location.hash).toBe('#/buy')
  })

  it('нет подписки и пробный уже был: только «Купить» главной кнопкой', async () => {
    const me = { ...golden<MeResponse>('me_no_sub'), trial_available: false }
    const { root } = await show(me)
    const b = buttons(root)
    expect(b).toContain('Купить')
    expect(b).not.toContain('Попробовать бесплатно')
    expect(root.querySelector('.strip')).toBeNull()
  })

  it('истёкшая подписка: «Продлить», дней нет', async () => {
    const base = golden<MeResponse>('me_with_sub')
    const sub = { ...(base.sub as SubView), state: 'expired', days_left: 0 }
    const { root } = await show({ ...base, sub })
    expect(root.textContent).toContain('Истекла')
    expect(buttons(root)).toContain('Продлить')
    expect(buttons(root)).not.toContain('Подключить')
    expect(root.querySelector('.days')).toBeNull()
  })

  it('мягкий доступ: статус, дата конца, «Подключить» и полоса «Продлить»', async () => {
    const base = golden<MeResponse>('me_grace')
    const { root } = await show(base)
    expect(root.textContent).toContain('Ограниченный доступ')
    expect(buttons(root)).toContain('Подключить')
    expect(root.querySelector('.strip')?.textContent).toContain('Продлить')
    expect(root.querySelector('.days')?.textContent).toContain('2')
  })

  it('полоса срока: деление на день ближайших 30 дней', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(root.querySelectorAll('.term i')).toHaveLength(30)
    expect(root.querySelectorAll('.term i.on')).toHaveLength(28)
    expect(root.querySelector('.days')?.textContent).toContain('дней')
  })

  it('пробный: вызывает API, обновляет главную и ведёт на подключение', async () => {
    const trial = vi.fn(async () => golden<SubView>('trial'))
    const { root, loader } = await show(golden<MeResponse>('me_no_sub'), { trial })
    const refresh = vi.spyOn(loader, 'refresh')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Попробовать бесплатно')?.click()
    await vi.waitFor(() => expect(window.location.hash).toBe('#/connect'))
    expect(trial).toHaveBeenCalledTimes(1)
    expect(refresh).toHaveBeenCalled()
  })

  it('пробный не выдан: текст ошибки с кодом, на подключение не переходит', async () => {
    const e = golden<ErrorBody>('error_not_found')
    const trial = vi.fn(async () => Promise.reject(new ApiError(409, { ...e, code: 'E3005', text: 'Пробный период уже был' })))
    const { root } = await show(golden<MeResponse>('me_no_sub'), { trial })
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Попробовать бесплатно')?.click()
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E3005'))
    expect(window.location.hash).not.toBe('#/connect')
  })

  it('поддержка открывает чат бота', async () => {
    const open = vi.fn()
    const f = fakeApp(golden<MeResponse>('me_with_sub'), {}, { win: { open } as unknown as Window })
    await f.loader.reload()
    const r = render(Home, {}, dict, f.extra)
    stop = r.unmount
    ;[...r.root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'Поддержка')?.click()
    expect(open).toHaveBeenCalledWith('https://t.me/worker_bot', '_blank', 'noopener,noreferrer')
  })
})
