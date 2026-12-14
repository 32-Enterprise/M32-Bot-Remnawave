import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushSync, fakeApp, render } from '../../../lib/testing/mountTexts'
import { golden } from '../../../lib/testing/golden'
import type { DevicesResponse, HistoryResponse, MeResponse, SubView, TariffsResponse } from '../../../lib/types.gen'
import Home from './Home.svelte'

const dict = {
  'app.days_forms': 'день|дня|дней',
  'app.home_until': 'до {date}',
  'app.home_ended': 'закончилась {date}',
  'app.home_status_expired': 'Закончилась',
  'app.home_status_none': 'Нет подписки',
  'app.home_connect': 'Подключить',
  'app.home_renew': 'Продлить',
  'app.home_buy': 'Купить',
  'app.home_topup': 'Пополнить',
  'app.home_trial': 'Попробовать бесплатно',
  'app.home_balance': 'Баланс',
  'app.home_devices_of': '{n} из {max}',
  'app.money': '{amount} ₽',
  'app.card_gift': 'Подарить',
  'app.card_ending': 'Скоро закончится',
  'app.card_ending_devices': 'Потом VPN остановится на {n|устройстве|устройствах|устройствах}',
  'app.card_ended': 'Подписка закончилась',
  'app.card_free': 'Бесплатно',
  'app.card_plans_from': 'Тарифы от {price}',
  'app.card_pick_plan': 'Выбрать тариф',
  'app.tile_devices': 'Устройства',
  'app.tile_history': 'История',
  'app.tile_support': 'Поддержка',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const withSub = (over: Partial<SubView> = {}, me: Partial<MeResponse> = {}): MeResponse => {
  const base = golden<MeResponse>('me_with_sub')
  return { ...base, app_name: 'Север VPN', ...me, sub: { ...base.sub!, ...over } }
}

function endpoints(over: Record<string, unknown> = {}) {
  return {
    devices: vi.fn(async () => golden<DevicesResponse>('devices')),
    history: vi.fn(async () => golden<HistoryResponse>('history')),
    tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    trial: vi.fn(async () => ({})),
    ...over,
  }
}

async function show(me: MeResponse, ep = endpoints()) {
  const f = fakeApp(me, ep as never)
  await f.loader.reload()
  const r = render(Home, {}, dict, f.extra)
  stop = r.unmount
  return { ...r, ...f, ep }
}

const acts = (root: HTMLElement) => [...root.querySelectorAll('.actions button')].map((b) => b.textContent?.trim())
const press = (root: HTMLElement, text: string) => {
  const b = [...root.querySelectorAll<HTMLElement>('button')].find((x) => x.textContent?.trim() === text)
  expect(b, text).toBeDefined()
  b!.click()
  flushSync()
}

describe('главная вида «Карта»', () => {
  it('подписка идёт: карта с названием, тарифом, днями и датой, четыре действия, без строки внимания', async () => {
    const { root } = await show(withSub())
    const front = root.querySelector('.front')!
    expect(front.textContent).toContain('Север VPN')
    expect(front.querySelector('.mark')?.textContent).toBe('С')
    expect(front.querySelector('.tier')?.textContent).toBe('Месяц')
    expect(front.querySelector('.days')?.textContent).toBe('28дней')
    expect(front.querySelector('.until')?.textContent).toBe('до 9 апреля')
    expect(front.querySelector('.term')).not.toBeNull()
    expect(root.querySelector('.back')?.textContent).toContain('750 ₽')
    expect(acts(root)).toEqual(['Подключить', 'Продлить', 'Пополнить', 'Подарить'])
    expect(root.querySelector('[role=status]')).toBeNull()
  })

  it('устройства лентой «N из M» и последние движения баланса', async () => {
    const { root } = await show(withSub())
    await vi.waitFor(() => expect(root.textContent).toContain('2 из 3'))
    expect(root.querySelectorAll('.c-row').length).toBeGreaterThanOrEqual(5)
    await vi.waitFor(() => expect(root.textContent).toContain('История'))
    expect(root.textContent).toMatch(/\+1\s000\s₽/)
    expect(root.textContent).toContain('−250 ₽')
  })

  it('скоро закончится: строка внимания со сроком устройств и «Продлить»', async () => {
    const { root } = await show(withSub({ ending: true, days_left: 3 }))
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('остановится на 2 устройствах'))
    expect(root.querySelector('[role=status]')?.textContent).toContain('Скоро закончится')
    expect(root.querySelector('.front')?.className).toContain('warn')
  })

  it('закончилась: карта без срока, «Продлить» первым, устройств нет', async () => {
    const { root, ep } = await show(withSub({ state: 'expired', days_left: 0, expires_at: '2026-03-01T12:00:00Z' }))
    expect(root.querySelector('.front .word')?.textContent).toBe('Закончилась')
    expect(root.querySelector('.front .until')?.textContent).toBe('закончилась 1 марта')
    expect(root.querySelector('.front .term')).toBeNull()
    expect(acts(root)[0]).toBe('Продлить')
    expect(acts(root)).not.toContain('Подключить')
    expect(root.querySelector('[role=status]')?.textContent).toContain('Подписка закончилась')
    await vi.waitFor(() => expect(ep.devices).toHaveBeenCalled())
    expect(root.textContent).not.toContain('Устройства')
  })

  it('пробная подписка: вместо «Продлить» «Купить»', async () => {
    const { root } = await show(withSub({ trial: true, tariff: '' }))
    expect(acts(root)).toEqual(['Подключить', 'Купить', 'Пополнить', 'Подарить'])
    expect(root.querySelector('.tier')?.textContent).toBe('app.sub_trial')
  })

  it('выключенные разделы: нет баланса, подарков, устройств и истории', async () => {
    const ep = endpoints()
    const { root } = await show(withSub({}, { features: ['app'] }), ep)
    expect(acts(root)).toEqual(['Подключить', 'Продлить'])
    expect(root.querySelector('.back')).toBeNull()
    expect(root.textContent).not.toContain('Устройства')
    expect(root.textContent).not.toContain('История')
    expect(ep.devices).not.toHaveBeenCalled()
    expect(ep.history).not.toHaveBeenCalled()
  })

  it('кнопки ведут на свои экраны', async () => {
    const { root } = await show(withSub())
    const ways: [string, string][] = [
      ['Подключить', '#/connect'],
      ['Продлить', '#/buy'],
      ['Пополнить', '#/topup'],
      ['Подарить', '#/gift'],
    ]
    for (const [text, hash] of ways) {
      press(root, text)
      expect(window.location.hash).toBe(hash)
    }
    root.querySelector<HTMLElement>('.back')?.click()
    flushSync()
    expect(window.location.hash).toBe('#/topup')
    await vi.waitFor(() => expect(root.textContent).toContain('2 из 3'))
    press(root, '2 из 3')
    expect(window.location.hash).toBe('#/devices')
  })

  it('нет подписки, есть пробный: карта «Бесплатно», запуск пробного, тарифы от самой низкой цены', async () => {
    const { root, ep } = await show({ ...golden<MeResponse>('me_no_sub'), app_name: 'Север VPN' })
    expect(root.querySelector('.word')?.textContent).toBe('Бесплатно')
    expect(acts(root)[0]).toBe('Попробовать бесплатно')
    await vi.waitFor(() => expect(root.textContent).toContain('Тарифы от 250 ₽'))
    expect(root.textContent).toContain('Поддержка')
    press(root, 'Попробовать бесплатно')
    await vi.waitFor(() => expect(ep.trial).toHaveBeenCalled())
    press(root, 'Выбрать тариф')
    expect(window.location.hash).toBe('#/buy')
  })

  it('нет подписки и пробного: главная кнопка «Купить», заготовка карты', async () => {
    const { root } = await show({ ...golden<MeResponse>('me_no_sub'), trial_available: false, features: ['app'] })
    expect(acts(root)).toEqual(['Купить'])
    expect(root.querySelector('.word')?.textContent).toBe('Нет подписки')
    expect(root.textContent).not.toContain('Поддержка')
    expect(root.textContent).not.toContain('app.card_promo_row')
  })

  it('пока главная грузится, скелет колоды', async () => {
    const f = fakeApp(withSub(), endpoints() as never)
    const r = render(Home, {}, dict, f.extra)
    stop = r.unmount
    expect(r.root.querySelector('.front')).toBeNull()
    expect(r.root.querySelector('[aria-busy=true], [role=status]')).not.toBeNull()
  })
})

describe('услуги на своём сайте на главной «Карта»', () => {
  const extDict = {
    ...dict,
    'app.ext_title': 'Ещё у вас на сайте',
    'app.ext_open': 'Открыть',
    'app.ext_until': 'до {date}',
    'app.ext_promo_title': 'На сайте',
    'app.ext_promo_row': 'Личный кабинет',
    'app.ext_promo_hint': 'AmneziaWG и WireGuard',
  }
  async function showExt(me: MeResponse, win: Window = window) {
    const f = fakeApp(me, endpoints() as never, { win })
    await f.loader.reload()
    const r = render(Home, {}, extDict, f.extra)
    stop = r.unmount
    return r
  }

  it('услуги строками со сроком, «Открыть» ведёт на сайт', async () => {
    const open = vi.fn()
    const win = { ...window, open } as unknown as Window
    const { root } = await showExt(
      withSub({}, { ext: [{ title: 'AWG Германия', expires_at: '2026-04-20T10:00:00Z' }], ext_url: 'https://cabinet.example/' }),
      win,
    )
    expect(root.textContent).toContain('Ещё у вас на сайте')
    const row = [...root.querySelectorAll('.c-row')].find((x) => x.textContent?.includes('AWG Германия'))
    expect(row?.textContent).toContain('до 20 апреля')
    press(root, 'Открыть')
    expect(open).toHaveBeenCalledWith('https://cabinet.example/', '_blank', 'noopener,noreferrer')
  })

  it('без адреса сайта строки есть, кнопки нет', async () => {
    const { root } = await showExt(withSub({}, { ext: [{ title: 'AWG Германия', expires_at: '2026-04-20T10:00:00Z' }] }))
    expect(root.textContent).toContain('AWG Германия')
    expect([...root.querySelectorAll('button')].some((b) => b.textContent?.trim() === 'Открыть')).toBe(false)
  })

  it('услуг нет, адреса нет: блока нет', async () => {
    const { root } = await showExt(withSub({}, { ext: [] }))
    expect(root.textContent).not.toContain('Ещё у вас на сайте')
    expect(root.textContent).not.toContain('Личный кабинет')
  })

  it('услуг нет, адрес есть: строка ведёт на сайт', async () => {
    const open = vi.fn()
    const win = { ...window, open } as unknown as Window
    const { root } = await showExt(withSub({}, { ext: [], ext_url: 'https://cabinet.example/' }), win)
    expect(root.textContent).not.toContain('Ещё у вас на сайте')
    expect(root.textContent).toContain('На сайте')
    const row = [...root.querySelectorAll<HTMLElement>('.c-row')].find((x) => x.textContent?.includes('Личный кабинет'))
    expect(row?.textContent).toContain('AmneziaWG и WireGuard')
    row?.click()
    expect(open).toHaveBeenCalledWith('https://cabinet.example/', '_blank', 'noopener,noreferrer')
  })
})
