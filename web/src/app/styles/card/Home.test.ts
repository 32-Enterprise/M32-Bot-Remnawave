import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { flushSync, fakeApp, render } from '../../../lib/testing/mountTexts'
import { golden } from '../../../lib/testing/golden'
import type { DevicesResponse, ErrorBody, HistoryResponse, MeResponse, SubView, TariffsResponse } from '../../../lib/types.gen'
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
  'app.notice_ending': 'Осталось {n|день|дня|дней}',
  'app.notice_ending_devices': 'Потом VPN остановится на {n|устройстве|устройствах|устройствах}',
  'app.notice_ended': 'Подписка закончилась',
  'app.notice_no_devices': 'Ни одного устройства',
  'app.card_free': 'Бесплатно',
  'app.card_plans_title': 'Тарифы',
  'app.card_per_month': '{price} за месяц',
  'app.card_promo_row': 'Есть промокод',
  'app.card_all_history': 'Вся история',
  'app.card_device_via': '{app} на {platform}',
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
  it('подписка идёт: карта с названием, тарифом, днями и датой, четыре действия, без строки внимания и выделения', async () => {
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
    expect(root.querySelector('.disc.hot')).toBeNull()
  })

  it('устройства строками без значков с «N из M» и местами, движения баланса выпиской и «Вся история»', async () => {
    const { root } = await show(withSub())
    await vi.waitFor(() => expect(root.textContent).toContain('2 из 3'))
    expect(root.querySelectorAll('.count .seats i')).toHaveLength(3)
    expect(root.querySelectorAll('.count .seats i.on')).toHaveLength(2)
    expect(root.querySelector('.c-row .ico')).toBeNull()
    expect(root.querySelectorAll('.c-row').length).toBeGreaterThanOrEqual(5)
    await vi.waitFor(() => expect(root.textContent).toContain('История'))
    expect(root.textContent).toMatch(/\+1\s000\s₽/)
    expect(root.textContent).toContain('−250 ₽')
    press(root, 'Вся история')
    expect(window.location.hash).toBe('#/history')
  })

  it('скоро закончится: плашка со сроком и устройствами, своя кнопка «Продлить», круг «Продлить» выделен', async () => {
    const { root } = await show(withSub({ ending: true, days_left: 3 }))
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('остановится на 2 устройствах'))
    const notice = root.querySelector('[role=status]')
    expect(notice?.textContent).toContain('Осталось 3 дня')
    expect(notice?.className).toContain('warn')
    expect(notice?.querySelector('button')?.textContent).toBe('Продлить')
    notice?.querySelector('button')?.click()
    expect(window.location.hash).toBe('#/buy')
    expect(root.querySelector('.front')?.className).toContain('warn')
    expect(root.querySelector('.disc.hot')?.closest('button')?.textContent?.trim()).toBe('Продлить')
  })

  it('подписка идёт без устройств: плашка «Подключить» цветом бренда ведёт к подключению', async () => {
    const ep = endpoints({ devices: vi.fn(async () => ({ ...golden<DevicesResponse>('devices'), devices: [] })) })
    const { root } = await show(withSub({}), ep)
    await vi.waitFor(() => expect(root.querySelector('[role=status]')?.textContent).toContain('Ни одного устройства'))
    const notice = root.querySelector('[role=status]')
    expect(notice?.className).toContain('accent')
    notice?.querySelector('button')?.click()
    expect(window.location.hash).toBe('#/connect')
  })

  it('всё в порядке: плашки нет', async () => {
    const { root, ep } = await show(withSub({}))
    await vi.waitFor(() => expect(ep.devices).toHaveBeenCalled())
    await vi.waitFor(() => expect(root.textContent).toContain('Устройства'))
    expect(root.querySelector('[role=status]')).toBeNull()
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

  it('нет подписки, есть пробный: карта «Бесплатно», запуск пробного, тарифы прейскурантом без шагов', async () => {
    const { root, ep } = await show({ ...golden<MeResponse>('me_no_sub'), app_name: 'Север VPN' })
    expect(root.querySelector('.word')?.textContent).toBe('Бесплатно')
    expect(acts(root)[0]).toBe('Попробовать бесплатно')
    await vi.waitFor(() => expect(root.textContent).toContain('250 ₽ за месяц'))
    expect(root.textContent).toContain('Тарифы')
    expect(root.textContent).not.toContain('app.card_how')
    expect(root.textContent).toContain('Поддержка')
    ;[...root.querySelectorAll<HTMLElement>('button.c-row')].find((b) => b.textContent?.includes('250 ₽ за месяц'))?.click()
    expect(window.location.hash).toBe('#/buy/1')
    press(root, 'Попробовать бесплатно')
    await vi.waitFor(() => expect(ep.trial).toHaveBeenCalled())
    press(root, 'Выбрать тариф')
    expect(window.location.hash).toBe('#/buy')
  })

  it('пробный ждёт подписки на канал: под отказом кнопка канала', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const refuse = vi.fn(async () => Promise.reject(new ApiError(409, golden<ErrorBody>('trial_channel'))))
    const { root } = await show({ ...golden<MeResponse>('me_no_sub'), app_name: 'Север VPN' }, endpoints({ trial: refuse }))
    press(root, 'Попробовать бесплатно')
    await vi.waitFor(() => expect(root.querySelector('.error')?.textContent).toContain('E3011'))
    press(root, 'app.trial_channel')
    expect(open).toHaveBeenCalledWith('https://t.me/news', '_blank', 'noopener,noreferrer')
    open.mockRestore()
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
