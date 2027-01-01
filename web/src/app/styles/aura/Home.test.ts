import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../../lib/api'
import { golden } from '../../../lib/testing/golden'
import { fakeApp, flushSync, render } from '../../../lib/testing/mountTexts'
import type { DevicesResponse, ErrorBody, HistoryResponse, MeResponse, RefResponse, SubView, TariffsResponse } from '../../../lib/types.gen'
import { createLoader } from '../../../lib/view'
import Home from './Home.svelte'

const dict = {
  'app.home_status_active': 'Активна',
  'app.home_status_expired': 'Истекла',
  'app.home_status_grace': 'Ограниченный доступ',
  'app.aura_status_ending': 'Скоро закончится',
  'app.aura_status_none': 'Подписки пока нет',
  'app.home_until': 'до {date}',
  'app.home_ended': 'закончилась {date}',
  'app.days_forms': 'день|дня|дней',
  'app.home_connect': 'Подключить',
  'app.home_renew': 'Продлить',
  'app.home_buy': 'Купить',
  'app.home_topup': 'Пополнить',
  'app.aura_gift': 'Подарить',
  'app.tile_support': 'Поддержка',
  'app.home_trial': 'Попробовать бесплатно',
  'app.home_trial_paid': 'Попробовать за {price}',
  'app.aura_pick_plan': 'Выбрать тариф',
  'app.aura_free': 'Бесплатно',
  'app.aura_for_price': 'за {price}',
  'app.aura_from_cap': 'тарифы от',
  'app.home_price_from': 'от {price}',
  'app.money': '{amount} ₽',
  'app.aura_of_devices': 'из {max|устройства|устройств|устройств}',
  'app.aura_devices_count': '{n|устройство|устройства|устройств}',
  'app.aura_traffic_unlim': 'Трафик без лимита',
  'app.aura_for_term': 'за {term}',
  'app.aura_months': '{n|месяц|месяца|месяцев}',
  'app.aura_plans': 'Тарифы',
  'app.tile_ref': 'Пригласить друзей',
  'app.aura_ops': 'Операции',
  'app.aura_all': 'Все',
  'app.buy_days': '{days|день|дня|дней}',
  'app.notice_ending': 'Осталось {n|день|дня|дней}',
  'app.notice_no_devices': 'Ни одного устройства',
  'app.autopay_title': 'Автоплатёж',
  'app.aura_autorenew': 'Автопродление',
  'app.aura_autopay_next': '{date} спишем {amount}',
  'app.aura_autorenew_next': '{date} продлим за {amount} с баланса',
}

const DAY = 86_400_000
let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

function eps(over: Record<string, unknown> = {}) {
  return {
    tariffs: vi.fn(async () => golden<TariffsResponse>('tariffs')),
    devices: vi.fn(async () => golden<DevicesResponse>('devices')),
    history: vi.fn(async () => golden<HistoryResponse>('history')),
    ref: vi.fn(async () => golden<RefResponse>('ref')),
    trial: vi.fn(async () => ({})),
    ...over,
  }
}

async function show(me: MeResponse, ep = eps()) {
  const f = fakeApp(me, ep as never, { style: 'aura' })
  await f.loader.reload()
  const r = render(Home, {}, dict, f.extra)
  stop = r.unmount
  await Promise.resolve()
  await Promise.resolve()
  flushSync()
  return { ...r, ...f, ep }
}

function withSub(over: Partial<SubView>): MeResponse {
  const me = golden<MeResponse>('me_with_sub')
  return { ...me, sub: { ...me.sub!, ...over } }
}

const text = (root: HTMLElement, sel: string) => root.querySelector(sel)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const orbs = (root: HTMLElement) => [...root.querySelectorAll('.actions .act')].map((b) => b.textContent?.trim())
const tone = (root: HTMLElement) => root.querySelector('main')?.getAttribute('data-tone')
function press(root: HTMLElement, label: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === label)
  if (!b) throw new Error(`нет кнопки ${label}`)
  b.click()
  flushSync()
}

describe('главная «Свет»', () => {
  it('подписка идёт: дни и дата на циферблате, пилюля, главное действие первым кругом', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(tone(root)).toBe('ok')
    expect(text(root, '.big')).toBe('28дней')
    expect(root.textContent).toContain('до 9 апреля')
    expect(text(root, '.chip')).toBe('АктивнаМесяц')
    expect(orbs(root)).toEqual(['Подключить', 'Продлить', 'Пополнить', 'Подарить'])
    expect(root.querySelector('.act.lead')?.textContent?.trim()).toBe('Подключить')
    expect(root.querySelector('.bento')).not.toBeNull()
    expect(text(root, '.count')).toBe('2 из 3 устройств')
  })

  it('плитки разные: устройства без подписи сверху, трафик фразой, продление ценой за срок', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    expect(root.querySelector('.bento .tall')?.firstElementChild?.classList.contains('count')).toBe(true)
    expect(root.querySelector('.traffic .gb')).not.toBeNull()
    expect(text(root, '.renew')).toMatch(/^Продлить .+ ₽ за 1 месяц$/)
    stop?.()
    const unlim = await show(withSub({ traffic_bytes: 0 }))
    expect(text(unlim.root, '.traffic')).toBe('Трафик без лимита')
    expect(unlim.root.querySelector('.traffic svg')).not.toBeNull()
    stop?.()
    const any = await show(withSub({ devices: 0 }))
    expect(text(any.root, '.count')).toBe('2 устройства')
  })

  it('плитка продления: сумму и дату следующего продления называет сервер', async () => {
    const consent = { status: 'active', why: '', tariff_id: 1, tariff: 'Месяц', days: 30, amount: 30000, gateway: 'yookassa', created_at: '', can_confirm: false, proposal: null }
    const base = withSub({ expires_at: '2026-12-18T12:00:00Z', renew_amount: 30000, renew_at: '2026-12-16T12:00:00Z', renew_autopay: true })
    const autopay = await show({ ...base, recurring: { ...base.recurring, consent } })
    expect(text(autopay.root, '.auto')).toBe('Автоплатёж 16 декабря спишем 300 ₽')
    stop?.()
    // Куплено 90 дней: продление тем же сроком, а не самым коротким сроком тарифа.
    const quarter = withSub({ auto_renew: true, expires_at: '2026-12-18T12:00:00Z', renew_amount: 80000, renew_at: '2026-12-18T12:00:00Z', renew_autopay: false })
    const balance = await show(quarter)
    expect(text(balance.root, '.auto')).toBe('Автопродление 18 декабря продлим за 800 ₽ с баланса')
    stop?.()
    // Мягкий доступ: с баланса уже не продлить, плитка зовёт продлить самому.
    const me = golden<MeResponse>('me_grace')
    const grace = await show({ ...me, sub: { ...me.sub!, auto_renew: true, renew_at: null, renew_autopay: false } })
    expect(grace.root.querySelector('.auto')).toBeNull()
    expect(text(grace.root, '.renew')).toMatch(/^Продлить /)
  })

  it('кнопки ведут куда нужно', async () => {
    const { root } = await show(golden<MeResponse>('me_with_sub'))
    press(root, 'Подключить')
    expect(window.location.hash).toBe('#/connect')
    press(root, 'Продлить')
    expect(window.location.hash).toBe('#/buy')
    press(root, 'Подарить')
    expect(window.location.hash).toBe('#/gift')
    ;(root.querySelector('.chip') as HTMLButtonElement).click()
    expect(window.location.hash).toBe('#/sub')
    ;(root.querySelector('.bar .pill') as HTMLButtonElement).click()
    expect(window.location.hash).toBe('#/topup')
    ;(root.querySelector('.tall') as HTMLButtonElement).click()
    expect(window.location.hash).toBe('#/devices')
    press(root, 'Все')
    expect(window.location.hash).toBe('#/history')
  })

  it('скоро кончится: своя подпись и тон предупреждения', async () => {
    const until = new Date(Date.now() + 3 * DAY).toISOString()
    const { root } = await show(withSub({ days_left: 3, ending: true, expires_at: until }))
    expect(tone(root)).toBe('warn')
    expect(root.textContent).toContain('Скоро закончится')
    expect(text(root, '.big')).toBe('3дня')
  })

  it('мягкий доступ после конца срока: своя подпись', async () => {
    const { root } = await show(golden<MeResponse>('me_grace'))
    expect(tone(root)).toBe('warn')
    expect(root.textContent).toContain('Ограниченный доступ')
  })

  it('кончилась: ноль, дата конца, «Продлить» главным, тарифы вместо плиток', async () => {
    const { root } = await show(withSub({ state: 'expired', days_left: 0, expires_at: '2026-04-09T12:00:00Z' }))
    expect(tone(root)).toBe('danger')
    expect(text(root, '.big')).toBe('0дней')
    expect(root.textContent).toContain('закончилась 9 апреля')
    expect(root.querySelector('.act.lead')?.textContent?.trim()).toBe('Продлить')
    expect(orbs(root)).toContain('Поддержка')
    expect(root.querySelector('.bento')).toBeNull()
    expect(text(root, '.au-group .au-row .t')).toBe('Месяц')
  })

  it('нет подписки, пробный бесплатно: циферблат, кнопка пробного, тарифы прайсом без шагов', async () => {
    const ep = eps()
    const { root } = await show(golden<MeResponse>('me_no_sub'), ep)
    expect(tone(root)).toBe('idle')
    expect(text(root, '.chip')).toBe('Подписки пока нет')
    expect(text(root, '.word')).toBe('Бесплатно')
    expect(root.querySelector('ol')).toBeNull()
    expect(text(root, '.au-group .au-row .end')).toBe('250 ₽за 1 месяц')
    expect(root.textContent).toContain('от 250 ₽')
    press(root, 'Попробовать бесплатно')
    expect(ep.trial).toHaveBeenCalledOnce()
  })

  it('пробный ждёт подписки на канал: под отказом кнопка канала', async () => {
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const refuse = vi.fn(async () => Promise.reject(new ApiError(409, golden<ErrorBody>('trial_channel'))))
    const { root } = await show(golden<MeResponse>('me_no_sub'), eps({ trial: refuse }))
    press(root, 'Попробовать бесплатно')
    await vi.waitFor(() => expect(text(root, '.error')).toContain('E3011'))
    press(root, 'app.trial_channel')
    expect(open).toHaveBeenCalledWith('https://t.me/news', '_blank', 'noopener,noreferrer')
    open.mockRestore()
  })

  it('нет подписки, пробный платный: дни и цена на циферблате, кнопка ведёт к оплате', async () => {
    const me = { ...golden<MeResponse>('me_no_sub'), paid_trial: { price: 9900, days: 7, free_too: false } }
    const { root } = await show(me)
    expect(text(root, '.big')).toBe('7дней')
    expect(root.textContent).toContain('за 99 ₽')
    expect(root.textContent).toContain('Выбрать тариф')
    press(root, 'Попробовать за 99 ₽')
    expect(window.location.hash).toBe('#/trial')
  })

  it('нет подписки и пробного: цена «от» самого дешёвого срока и «Купить»', async () => {
    const me = { ...golden<MeResponse>('me_no_sub'), trial_available: false }
    const { root } = await show(me)
    expect(root.textContent).toContain('тарифы от')
    expect(text(root, '.price b')).toBe('250')
    press(root, 'Купить')
    expect(window.location.hash).toBe('#/buy')
    expect(root.textContent).not.toContain('Выбрать тариф')
  })

  it('выключенные разделы не видны и не грузятся', async () => {
    const ep = eps()
    const { root } = await show({ ...golden<MeResponse>('me_with_sub'), features: ['app'] }, ep)
    expect(orbs(root)).toEqual(['Подключить', 'Продлить'])
    expect(root.querySelector('.bar .pill')).toBeNull()
    expect(root.querySelector('.tall')).toBeNull()
    expect(root.textContent).not.toContain('Пригласить друзей')
    expect(root.textContent).not.toContain('Операции')
    expect(ep.devices).not.toHaveBeenCalled()
    expect(ep.history).not.toHaveBeenCalled()
    expect(ep.ref).not.toHaveBeenCalled()
  })

  it('строка про друзей говорит о выбранном бонусе: деньги на баланс или дни подписки', async () => {
    const money = await show(golden<MeResponse>('me_with_sub'))
    expect(text(money.root, '.invite .s')).toBe('app.aura_ref_hint')
    stop?.()
    const ref = { ...golden<RefResponse>('ref'), reward: 'days', days: 7 }
    const days = await show(golden<MeResponse>('me_with_sub'), eps({ ref: vi.fn(async () => ref) }))
    expect(text(days.root, '.invite .s')).toBe('app.aura_ref_hint_days')
  })

  it('пока абонент грузится: скелет в форме главной', () => {
    const f = fakeApp(golden<MeResponse>('me_with_sub'), eps() as never, { style: 'aura', me: createLoader(() => new Promise<MeResponse>(() => {})) })
    const r = render(Home, {}, dict, f.extra)
    stop = r.unmount
    expect(r.root.querySelector('main[aria-busy="true"] .dial')).not.toBeNull()
  })

  describe('плашка предупреждения', () => {
    it('скоро кончится: тон предупреждения, дни и продление на покупку', async () => {
      const { root, ep } = await show(withSub({ days_left: 3, ending: true }))
      const n = root.querySelector<HTMLElement>('.notice')
      expect(n?.classList.contains('warn')).toBe(true)
      expect(text(root, '.notice b')).toBe('Осталось 3 дня')
      expect(ep.devices).toHaveBeenCalledTimes(1)
      n?.querySelector('button')?.click()
      expect(window.location.hash).toBe('#/buy')
    })

    it('кончилась: плашка опасности над тарифами, устройства не грузятся', async () => {
      const { root, ep } = await show(withSub({ state: 'expired', days_left: 0 }))
      expect(root.querySelector('.notice.danger')).not.toBeNull()
      expect(ep.devices).not.toHaveBeenCalled()
    })

    it('подписка идёт без устройств: совет цветом бренда и подключение', async () => {
      const { root } = await show(golden<MeResponse>('me_with_sub'), eps({ devices: vi.fn(async (): Promise<DevicesResponse> => ({ devices: [] })) }))
      const n = root.querySelector<HTMLElement>('.notice')
      expect(n?.classList.contains('accent')).toBe(true)
      expect(text(root, '.notice b')).toBe('Ни одного устройства')
      n?.querySelector('button')?.click()
      expect(window.location.hash).toBe('#/connect')
    })

    it('всё в порядке: плашки нет', async () => {
      const { root } = await show(golden<MeResponse>('me_with_sub'))
      expect(root.querySelector('.notice')).toBeNull()
    })
  })
})
