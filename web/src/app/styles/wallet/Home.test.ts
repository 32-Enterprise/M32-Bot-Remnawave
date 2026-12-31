import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { ConnectResponse, DevicesResponse, ErrorBody, HistoryResponse, MeResponse, RefResponse, SubView, TariffsResponse } from '../../../lib/types.gen'
import { loadStyle } from '..'
import { HOME } from '.'
import Home from './Home.svelte'

const dict = {
  'app.days_forms': 'день|дня|дней',
  'app.money': '{amount} ₽',
  'app.home_until': 'до {date}',
  'app.home_ended': 'закончилась {date}',
  'app.wallet_of': 'из {max}',
  'app.wallet_per': 'за {days|день|дня|дней}',
  'app.wallet_balance_short': 'Не хватает {amount}',
  'app.home_trial_paid': 'Попробовать за {price}',
  'app.notice_ending': 'Осталось {n|день|дня|дней}',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

const sub = (over: Partial<SubView> = {}): MeResponse => {
  const me = golden<MeResponse>('me_with_sub')
  return { ...me, sub: { ...(me.sub as SubView), ...over } }
}

function api(over: Record<string, unknown> = {}) {
  return {
    tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    devices: vi.fn(async () => golden<DevicesResponse>('devices')),
    connect: vi.fn(async () => golden<ConnectResponse>('connect')),
    history: vi.fn(async () => golden<HistoryResponse>('history')),
    ref: vi.fn(async (): Promise<RefResponse> => ({ link: 'https://t.me/x', invited: 4, bought: 2, earned: 28000, reward: 'money', days: 0, earned_days: 0, withdraw: null })),
    trial: vi.fn(async () => golden<SubView>('trial')),
    ...over,
  }
}

async function show(me: MeResponse, ep = api()) {
  const f = fakeApp(me, ep as never, { style: 'wallet' })
  await f.loader.reload()
  const r = render(Home, {}, dict, f.extra)
  stop = r.unmount
  for (let i = 0; i < 3; i++) await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { ...r, ...f, ep }
}

const text = (root: HTMLElement, sel: string) => root.querySelector(sel)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const acts = (root: HTMLElement) => [...root.querySelectorAll('.act')].map((b) => b.textContent?.trim())
const click = (root: HTMLElement, label: string) => {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.includes(label) || x.getAttribute('aria-label') === label)
  expect(b, label).toBeDefined()
  b?.click()
  flushSync()
}

describe('главная «Кошелька»', () => {
  it('строка друзей по режиму бонуса: в днях полученные дни, пока никого нет, дни за друга', async () => {
    const days = (invited: number): RefResponse => ({ link: 'https://t.me/x', invited, bought: 0, earned: 0, reward: 'days', days: 7, earned_days: 7, withdraw: null })
    const { root } = await show(sub(), api({ ref: vi.fn(async () => days(2)) }))
    expect(root.textContent).toContain('app.wallet_ref_stats_days')
    expect(root.textContent).not.toContain('app.wallet_ref_stats ')
    stop?.()
    const none = await show(sub(), api({ ref: vi.fn(async () => days(0)) }))
    expect(none.root.textContent).toContain('app.wallet_ref_hint_days')
  })

  it('вид wallet берёт свою главную', async () => {
    expect((await loadStyle('wallet')).home).toBe(HOME)
    expect(HOME).toBe(Home)
  })

  it('подписка идёт: дни, дата, четыре действия и блоки листа', async () => {
    const { root } = await show(sub())
    expect(text(root, '.label')).toBe('app.wallet_active')
    expect(text(root, '.figure .w-sr')).toBe('28 дней')
    expect(text(root, '.chip')).toMatch(/^до 9 /)
    expect(acts(root)).toEqual(['app.home_renew', 'app.home_connect', 'app.home_topup', 'app.wallet_gift'])
    expect(root.textContent).toContain('app.wallet_ref_stats')
    expect(text(root, '.w-tile')).toContain('2 из 3')
    expect(root.querySelectorAll('.w-meter i.on')).toHaveLength(2)
    expect(root.textContent).toContain('750 ₽')
    expect(root.textContent).toContain('app.wallet_balance_enough')
    expect(root.textContent).toContain('Месяц')
    expect(root.textContent).toContain('250 ₽')
    expect(root.textContent).toContain('за 30 дней')
    expect(root.querySelector('[aria-label="app.home_copy"]')).not.toBeNull()
    expect(root.querySelectorAll('.w-op')).toHaveLength(3)
    expect(root.textContent).toContain('app.reason_topup')
  })

  it('баланс: хватит ли на следующее продление тем же сроком, сумму называет сервер', async () => {
    // Куплено 90 дней за 800 ₽, на балансе 750 ₽: на продление не хватает 50 ₽.
    const { root } = await show(sub({ renew_amount: 80000 }))
    expect(root.textContent).toContain('Не хватает 50 ₽')
    expect(root.textContent).not.toContain('app.wallet_balance_enough')
  })

  it('действия ведут куда надо: продление на свой тариф, подключение, пополнение, подарок, все операции', async () => {
    const want: [string, string][] = [
      ['app.home_renew', '#/buy/1'],
      ['app.home_connect', '#/connect'],
      ['app.home_topup', '#/topup'],
      ['app.wallet_gift', '#/gift'],
      ['app.wallet_all', '#/history'],
      ['app.tile_ref', '#/ref'],
    ]
    for (const [label, hash] of want) {
      const { root } = await show(sub())
      click(root, label)
      expect(window.location.hash, label).toBe(hash)
      stop?.()
      window.location.hash = ''
    }
  })

  it('скоро кончится: другая подпись, не только цвет', async () => {
    const { root } = await show(sub({ days_left: 3, ending: true }))
    expect(text(root, '.label')).toBe('app.wallet_ending')
    expect(root.querySelector('.hero.ending')).not.toBeNull()
    expect(text(root, '.figure .w-sr')).toBe('3 дня')
  })

  it('кончилась: ноль дней, дата конца, большая кнопка продления без ссылки подписки и устройств', async () => {
    const ep = api()
    const { root } = await show(sub({ state: 'expired', days_left: 0 }), ep)
    expect(text(root, '.label')).toBe('app.wallet_expired')
    expect(text(root, '.chip')).toMatch(/^закончилась 9 /)
    expect(acts(root)).toEqual([])
    expect(text(root, '.cta .w-btn')).toBe('app.home_renew')
    expect(root.querySelector('[aria-label="app.home_copy"]')).toBeNull()
    expect(ep.devices).not.toHaveBeenCalled()
    expect(ep.connect).not.toHaveBeenCalled()
    click(root, 'app.home_renew')
    expect(window.location.hash).toBe('#/buy')
  })

  it('нет подписки, есть пробный: слово вместо числа, пробный сразу, тарифы и без цифр срока', async () => {
    const ep = api()
    const { root } = await show(golden<MeResponse>('me_no_sub'), ep)
    expect(text(root, '.label')).toBe('app.trial_title')
    expect(text(root, '.figure')).toBe('app.wallet_free')
    expect(root.querySelector('.w-tile')).toBeNull()
    expect(root.textContent).toContain('app.wallet_none_free')
    expect(root.textContent).toContain('Перевод по реквизитам')
    expect(root.textContent).toContain('Месяц')
    click(root, 'app.home_trial')
    await new Promise((res) => setTimeout(res, 0))
    expect(ep.trial).toHaveBeenCalledOnce()
  })

  it('пробный ждёт подписки на канал: под отказом ссылка на канал', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const refuse = vi.fn(async () => Promise.reject(new ApiError(409, golden<ErrorBody>('trial_channel'))))
    const { root } = await show(golden<MeResponse>('me_no_sub'), api({ trial: refuse }))
    click(root, 'app.home_trial')
    await vi.waitFor(() => expect(text(root, '.fail')).toContain('E3011'))
    click(root, 'app.trial_channel')
    expect(open).toHaveBeenCalledWith('https://t.me/news', '_blank', 'noopener,noreferrer')
    open.mockRestore()
  })

  it('нет подписки, только платный пробный: дни пробного и цена на кнопке', async () => {
    const me = { ...golden<MeResponse>('me_no_sub'), paid_trial: { price: 100, days: 3, free_too: false } }
    const { root } = await show(me)
    expect(text(root, '.figure .w-sr')).toBe('3 дня')
    expect(text(root, '.cta .w-btn')).toBe('Попробовать за 1 ₽')
    click(root, 'Попробовать за 1 ₽')
    expect(window.location.hash).toBe('#/trial')
  })

  it('нет подписки и пробного: «Выберите тариф» и «Купить»', async () => {
    const { root } = await show({ ...golden<MeResponse>('me_no_sub'), trial_available: false })
    expect(text(root, '.label')).toBe('app.home_status_none')
    expect(text(root, '.figure')).toBe('app.wallet_pick')
    expect(text(root, '.cta .w-btn')).toBe('app.home_buy')
    expect(root.querySelector('.cta-link')).toBeNull()
    expect(root.textContent).not.toContain('app.wallet_none_free')
  })

  it('выключенные разделы пропадают отовсюду', async () => {
    const ep = api()
    const { root } = await show({ ...sub(), features: ['app'], bot_link: '' }, ep)
    expect(acts(root)).toEqual(['app.home_renew', 'app.home_connect'])
    expect(root.querySelector('.w-tile')).toBeNull()
    expect(root.textContent).not.toContain('app.tile_ref')
    expect(root.textContent).not.toContain('app.wallet_ops')
    expect(root.querySelector('[aria-label="app.tile_support"]')).toBeNull()
    expect(ep.ref).not.toHaveBeenCalled()
    expect(ep.history).not.toHaveBeenCalled()
    expect(ep.devices).not.toHaveBeenCalled()
  })

  it('пока главная грузится, скелет в форме главной', async () => {
    const f = fakeApp(golden<MeResponse>('me_with_sub'), api() as never, { style: 'wallet' })
    const r = render(Home, {}, dict, f.extra)
    stop = r.unmount
    expect(r.root.querySelector('[role="status"] .hero')).not.toBeNull()
    expect(r.root.querySelectorAll('.disc')).toHaveLength(4)
  })

  describe('плашка предупреждения', () => {
    it('скоро кончится: тон предупреждения, дни, устройства и продление на покупку', async () => {
      const { root, ep } = await show(sub({ days_left: 3, ending: true }))
      const n = root.querySelector<HTMLElement>('.notice')
      expect(n?.classList.contains('warn')).toBe(true)
      expect(text(root, '.notice b')).toBe('Осталось 3 дня')
      expect(n?.textContent).toContain('app.notice_ending_devices')
      expect(ep.devices).toHaveBeenCalledTimes(1)
      n?.querySelector('button')?.click()
      expect(window.location.hash).toBe('#/buy')
    })

    it('подписка идёт без устройств: совет цветом бренда и подключение', async () => {
      const { root } = await show(sub(), api({ devices: vi.fn(async (): Promise<DevicesResponse> => ({ devices: [] })) }))
      const n = root.querySelector<HTMLElement>('.notice')
      expect(n?.classList.contains('accent')).toBe(true)
      expect(n?.textContent).toContain('app.notice_no_devices')
      n?.querySelector('button')?.click()
      expect(window.location.hash).toBe('#/connect')
    })

    it('всё в порядке: плашки нет', async () => {
      const { root } = await show(sub())
      expect(root.querySelector('.notice')).toBeNull()
    })
  })
})
