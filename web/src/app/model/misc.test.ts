import { get } from 'svelte/store'
import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import { golden } from '../../lib/testing/golden'
import type { AppView, ErrorBody, GiftBuyResponse, GiftClaimResponse, GiftsResponse, MeResponse, PromoResponse, SubView, TariffsResponse } from '../../lib/types.gen'
import { createLoader } from '../../lib/view'
import { ClaimFlow } from './claim.svelte'
import { pickApp } from './connect'
import { Copier, shortUrl } from './copy.svelte'
import { failText, langOf } from './fail'
import { GiftFlow, shareLink } from './gift.svelte'
import { PromoFlow } from './promo.svelte'
import { renewOffer } from './renew'
import { HOME_ROWS, MORE_MONEY, supportLink, supportOn, supportPlace, visibleSections } from './sections'
import { SubActions } from './sub.svelte'
import { testDeps } from './testDeps'

const me = golden<MeResponse>('me_with_sub')
const refused = (code: string, extra: Partial<ErrorBody> = {}) => new ApiError(409, { code, text: 'Отказ', ...extra } as ErrorBody)

describe('общее', () => {
  it('ошибка текстом с кодом или «нет связи»; язык главной', () => {
    const t = (k: string) => k
    expect(failText(refused('E1'), t)).toBe('Отказ (E1)')
    expect(failText(new NetworkError(), t)).toBe('app.offline')
    expect(langOf({ status: 'ready', data: { ...me, lang: 'en' } })).toBe('en')
    expect(langOf({ status: 'loading' })).toBe('ru')
  })

  it('разделы: выключенный пропадает, поддержка только с чатом бота', () => {
    expect(visibleSections(HOME_ROWS, ['balance']).map((s) => s.to)).toEqual(['/history'])
    expect(visibleSections(MORE_MONEY, []).map((s) => s.to)).toEqual(['/sub'])
    expect(supportOn({ ...me, bot_link: 'https://t.me/bot', features: ['support'] })).toBe(true)
    expect(supportOn({ ...me, bot_link: '', features: ['support'] })).toBe(false)
    expect(supportOn({ ...me, bot_link: 'https://t.me/bot', features: [] })).toBe(false)
  })

  it('поддержка: контакт из настроек, иначе бот; подпись места только у ссылок в Telegram', () => {
    const bot = 'https://t.me/example_bot'
    const on = { ...me, bot_link: bot, features: ['support'] }
    expect(supportLink({ ...on, support_url: 'https://t.me/example_support' })).toBe('https://t.me/example_support')
    expect(supportLink(on)).toBe(bot)
    expect(supportOn({ ...on, bot_link: '', support_url: 'https://help.example' })).toBe(true)
    expect(supportOn({ ...on, bot_link: '', support_url: '' })).toBe(false)
    expect(supportPlace(on)).toBe('bot')
    expect(supportPlace({ ...on, support_url: 'https://t.me/example_support' })).toBe('tg')
    expect(supportPlace({ ...on, support_url: 'https://help.example' })).toBe('')
    expect(supportPlace({ ...on, bot_link: '', support_url: '' })).toBe('')
  })

  it('приложение для подключения: выбранное, с магазином для устройства, первое', () => {
    const app = (id: string, stores: Record<string, string>) => ({ id, name: id, stores, open_url: '' }) as unknown as AppView
    const apps = [app('a', {}), app('b', { android: 'x' })]
    expect(pickApp(apps, 'a', 'android')?.id).toBe('a')
    expect(pickApp(apps, '', 'android')?.id).toBe('b')
    expect(pickApp(apps, '', 'ios')?.id).toBe('a')
    expect(pickApp([], '', 'ios')).toBeUndefined()
  })

  it('копирование: «скопировано», закрытый буфер не ломает экран', async () => {
    const writeText = vi.fn(async () => {})
    const c = new Copier({ navigator: { clipboard: { writeText } } } as unknown as Window, null)
    await c.copy('https://x')
    expect(c.copied).toBe(true)
    const closed = new Copier({ navigator: { clipboard: { writeText: () => Promise.reject(new Error('нет')) } } } as unknown as Window, null)
    await closed.copy('x')
    expect(closed.copied).toBe(false)
    expect(shortUrl('https://sub.example/abc')).toBe('sub.example/abc')
  })
})

describe('продление на главной', () => {
  const tariffs = golden<TariffsResponse>('tariffs').tariffs

  it('свой тариф: короткий срок; пробная и без подписки: «Купить» от самой низкой цены', () => {
    const sub = { ...(me.sub as SubView), tariff_id: tariffs[0]!.id }
    const own = renewOffer(sub, tariffs)
    expect(own).toMatchObject({ buying: false, from: false, to: `/buy/${tariffs[0]!.id}` })
    expect(own.period?.days).toBe(Math.min(...tariffs[0]!.periods.map((p) => p.days)))
    const none = renewOffer(null, tariffs)
    expect(none).toMatchObject({ buying: true, from: true, to: '/buy' })
    expect(none.period?.price).toBe(Math.min(...tariffs.flatMap((x) => x.periods.map((p) => p.price))))
    const trial = { ...sub, trial: true }
    expect(renewOffer(trial, tariffs)).toMatchObject({ buying: true, from: true, to: '/buy' })
    expect(renewOffer(null, []).period).toBeNull()
  })
})

describe('промокод и получение подарка', () => {
  it('промокод без пробелов по краям, поле очищается, главная перечитана', async () => {
    const promo = vi.fn(async () => golden<PromoResponse>('promo_money'))
    const { d, loader } = testDeps({ promo }, me)
    const f = new PromoFlow(d)
    expect(f.ready).toBe(false)
    f.code = '  SALE  '
    await f.apply()
    expect(promo).toHaveBeenCalledWith('SALE')
    expect([f.code, f.result?.kind]).toEqual(['', 'money'])
    expect(loader.refresh).toHaveBeenCalled()
    const bad = new PromoFlow(testDeps({ promo: vi.fn(async () => Promise.reject(refused('E4001'))) }, me).d)
    bad.code = 'X'
    await bad.apply()
    expect([bad.failure, bad.code]).toEqual(['Отказ (E4001)', 'X'])
  })

  it('подарок по коду; пустое поле не уходит', async () => {
    const giftClaim = vi.fn(async () => golden<GiftClaimResponse>('gift_claim'))
    const f = new ClaimFlow(testDeps({ giftClaim }, me).d)
    f.code = '   '
    await f.claim()
    expect(giftClaim).not.toHaveBeenCalled()
    f.code = ' abc '
    await f.claim()
    expect(giftClaim).toHaveBeenCalledWith('abc')
    expect(f.result).toEqual(golden<GiftClaimResponse>('gift_claim'))
  })
})

describe('подписка и подарок', () => {
  it('докупка с ключом, недостача для пополнения, второе нажатие не уходит, пока идёт первое', async () => {
    const buyTraffic = vi.fn(async (..._a: unknown[]) => Promise.reject(refused('E3001', { money: { missing: 5000 } } as Partial<ErrorBody>)))
    const { d } = testDeps({ buyTraffic }, me)
    const s = new SubActions(d)
    s.asking = 'cancel'
    const first = s.buyTraffic(10, 15000)
    await s.buyTraffic(10, 15000)
    await first
    expect(buyTraffic).toHaveBeenCalledOnce()
    expect([s.failure, s.missing, s.asking]).toEqual(['Отказ (E3001)', 5000, 'cancel'])
    const revokeLink = vi.fn(async () => ({}) as never)
    const ok = new SubActions(testDeps({ revokeLink }, me).d)
    ok.asking = 'revoke'
    await ok.revokeLink()
    expect([ok.asking, ok.failure]).toEqual(['', ''])
  })

  it('подарок: покупка, показ заново, возврат денег текстом', async () => {
    const bought = golden<GiftBuyResponse>('gift_buy')
    const gifts = vi.fn(async () => ({ gifts: [] }))
    const giftBuy = vi.fn(async () => bought)
    const giftCancel = vi.fn(async () => ({ refunded: 25000 }))
    const { d, loader } = testDeps({ giftBuy, giftShow: vi.fn(async () => bought), giftCancel, gifts }, me, { 'app.money': '{amount} ₽' })
    const f = new GiftFlow(d, createLoader(() => d.ep.gifts()))
    await f.pay(1, 30, 25000)
    expect(giftBuy).toHaveBeenCalledWith(1, 30, 25000, expect.any(String))
    expect(f.bought).toEqual(bought)
    await f.giveBack(3)
    expect(f.returned).toBe('250 ₽')
    expect(loader.refresh).toHaveBeenCalledTimes(2)
    expect(shareLink('https://t.me/bot?start=g_1')).toBe('https://t.me/share/url?url=https%3A%2F%2Ft.me%2Fbot%3Fstart%3Dg_1')
    const e = golden<ErrorBody>('gift_need_money')
    const poor = testDeps({ giftBuy: vi.fn(async () => Promise.reject(new ApiError(402, e))), gifts }, me)
    await new GiftFlow(poor.d, createLoader(() => poor.d.ep.gifts())).pay(1, 30, 25000)
    expect(poor.go).toHaveBeenCalledWith(`/topup/${e.money?.missing}`)
  })

  it('возврат подарка: второе нажатие не уходит, пока идёт первое; после возврата подарок сразу возвращён', async () => {
    let done: (r: { refunded: number }) => void = () => {}
    const giftCancel = vi.fn(() => new Promise<{ refunded: number }>((r) => (done = r)))
    // Список отвечает один раз: тихое перечитывание после возврата не кончается, на экране то, что положил поток.
    const gifts = vi.fn().mockResolvedValueOnce(golden<GiftsResponse>('gifts')).mockReturnValue(new Promise(() => {}))
    const { d } = testDeps({ giftCancel, gifts }, me, { 'app.money': '{amount} ₽' })
    const list = createLoader(() => d.ep.gifts(), { auto: false })
    await list.reload()
    const f = new GiftFlow(d, list)
    const a = f.giveBack(1)
    const b = f.giveBack(1)
    expect(giftCancel).toHaveBeenCalledOnce()
    done({ refunded: 25000 })
    await Promise.all([a, b])
    expect([f.failure, f.returned, f.busy]).toEqual(['', '250 ₽', false])
    expect(get(list)).toMatchObject({ status: 'ready', data: { gifts: [{ id: 1, status: 'refunded' }] } })
  })
})
