import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../../lib/api'
import type { TgWebApp } from '../../lib/telegram'
import { golden } from '../../lib/testing/golden'
import type { DevicesResponse, MeResponse, QuoteResponse, RefResponse, TariffsResponse } from '../../lib/types.gen'
import type { Endpoints } from '../endpoints'
import { BridgeFail } from '../model/bridge'
import { testDeps } from '../model/testDeps'
import type { Method } from './host'
import { bridgeMethods, capsFor, READ_TTL, type BridgeDeps } from './methods'
import { httpsUrl, METHODS, SHEET, type MethodName } from './protocol'
import { designStorage, STORE_KEYS } from './storage'

const me = golden<MeResponse>('me_en')
const ALL = Object.keys(METHODS) as MethodName[]

function setup(ep: Partial<Endpoints> = {}, over: Partial<BridgeDeps> = {}, win?: Window, who: MeResponse = me) {
  const { d } = testDeps(ep, who, { 'err.bridge_offline': 'Нет связи с сервером', 'err.bridge_bad_params': 'Не по форме', 'err.bridge_preview': 'Превью' })
  if (win) d.win = win
  let clock = 0
  const b: BridgeDeps = {
    app: d,
    mode: 'live',
    now: () => clock,
    ready: vi.fn(),
    ui: vi.fn(),
    ask: vi.fn(async () => true),
    storage: designStorage(null, 'test'),
    report: vi.fn(),
    ...over,
  }
  const m = bridgeMethods(b)
  const call = (name: MethodName, p: unknown = {}) => (m[name] as Method)(p as never)
  return { m, call, b, tick: (ms: number) => (clock += ms) }
}

async function failOf(p: Promise<unknown>) {
  try {
    await p
  } catch (e) {
    expect(e).toBeInstanceOf(BridgeFail)
    return (e as BridgeFail).e
  }
  throw new Error('ждали отказ')
}

describe('методы моста зовут модель кабинета', () => {
  it('чтение: главная из сессии, тарифы из кэша до READ_TTL', async () => {
    const tariffs = vi.fn(async () => golden<TariffsResponse>('tariffs'))
    const s = setup({ tariffs })
    expect(await s.call('me')).toEqual(me)
    await s.call('tariffs')
    await s.call('tariffs')
    expect(tariffs).toHaveBeenCalledTimes(1)
    s.tick(READ_TTL + 1)
    expect(await s.call('tariffs')).toEqual(golden<TariffsResponse>('tariffs'))
    expect(tariffs).toHaveBeenCalledTimes(2)
  })

  it('тарифы для подарка: только продаваемые, свой скрытый тариф в них не попадает', async () => {
    const own = golden<TariffsResponse>('tariffs')
    const sold: TariffsResponse = { tariffs: own.tariffs.slice(1) }
    const tariffs = vi.fn(async () => own)
    const giftTariffs = vi.fn(async () => sold)
    const s = setup({ tariffs, giftTariffs })
    expect(await s.call('tariffs', { gift: true })).toEqual(sold)
    expect(await s.call('tariffs')).toEqual(own)
    expect(await s.call('tariffs', { gift: false })).toEqual(own)
    expect([giftTariffs.mock.calls.length, tariffs.mock.calls.length]).toEqual([1, 1])
  })

  it('quote: цена от сервера', async () => {
    const q: QuoteResponse = { price: 34_900, balance: 0, missing: 34_900, queued: false, starts_at: null }
    const quote = vi.fn(async () => q)
    const s = setup({ quote })
    expect(await s.call('quote', { tariff_id: 2, days: 30 })).toEqual(q)
    expect(quote).toHaveBeenCalledWith(2, 30)
  })

  it('ошибка ядра: тот же код и текст, что у встроенного вида', async () => {
    const s = setup({ promo: vi.fn(async () => Promise.reject(new ApiError(404, { code: 'E5001', text: 'Промокод не найден' }))) })
    expect(await failOf(s.call('promo', { code: 'NOPE' }))).toEqual({ code: 'E5001', text: 'Промокод не найден' })
  })

  it('нет связи: код моста E7009 и текст по ключу', async () => {
    const s = setup({ promo: vi.fn(async () => Promise.reject(new NetworkError())) })
    expect(await failOf(s.call('promo', { code: 'X' }))).toEqual({ code: 'E7009', text: 'Нет связи с сервером' })
  })

  it('deviceDelete: тот же запрос, что во встроенном виде, в ответ новый список', async () => {
    const after: DevicesResponse = { devices: [] }
    const deleteDevice = vi.fn(async () => ({}))
    const devices = vi.fn(async () => after)
    const s = setup({ deleteDevice, devices })
    expect(await s.call('deviceDelete', { hwid: 'h-1' })).toEqual(after)
    expect(deleteDevice).toHaveBeenCalledWith('h-1')
  })

  it('withdraw: через лист Worker, в ответ «Друзья» из ответа заявки; без листа метода нет; отказ сервера кодом', async () => {
    const after = golden<RefResponse>('ref_withdraw')
    const withdraw = vi.fn(async () => after)
    const ref = vi.fn(async () => after)
    const sheet = vi.fn(async () => after)
    const s = setup({ withdraw, ref }, { withdraw: sheet })
    expect(await s.call('withdraw', { amount: 100000, details: 'Карта 0000 0000 0000 1234' })).toEqual(after)
    expect(sheet).toHaveBeenCalledWith({ amount: 100000, details: 'Карта 0000 0000 0000 1234' })
    expect(ref).not.toHaveBeenCalled()
    expect((await failOf(setup({ withdraw }).call('withdraw', { amount: 1, details: 'x' }))).code).toBe('E7001')
    expect(withdraw).not.toHaveBeenCalled()
    const refused = setup({ withdrawCancel: vi.fn(async () => Promise.reject(new ApiError(409, { code: 'E5094', text: 'Уже решена' }))) })
    expect(await failOf(refused.call('withdrawCancel', { id: 1 }))).toEqual({ code: 'E5094', text: 'Уже решена' })
    const preview = setup({ withdraw }, { mode: 'preview' })
    expect((await failOf(preview.call('withdraw', { amount: 1, details: 'x' }))).code).toBe('E7007')
    expect(capsFor(ALL, { ...me, features: [] }, true, true)).not.toContain('withdraw')
  })

  it('withdrawCancel и withdraw: «Друзья» из ответа запроса, даже если перечитать их не удалось', async () => {
    const before = golden<RefResponse>('ref_withdraw')
    const after: RefResponse = { ...before, withdraw: { ...before.withdraw!, open: null, available: 150_000 } }
    const ref = vi.fn().mockResolvedValueOnce(before).mockRejectedValue(new NetworkError())
    const s = setup({ ref, withdrawCancel: vi.fn(async () => after) })
    expect(await s.call('ref')).toEqual(before)
    s.tick(READ_TTL + 1)
    expect(await s.call('withdrawCancel', { id: 1 })).toEqual(after)
    expect(await s.call('ref')).toEqual(after)

    const made: RefResponse = { ...after, withdraw: { ...after.withdraw!, open: before.withdraw!.open, available: 50_000 } }
    const late = vi.fn().mockResolvedValueOnce(after).mockRejectedValue(new NetworkError())
    // Лист отдаёт ответ заявки: она ушла из нажатия в нём.
    const w = setup({ ref: late }, { withdraw: vi.fn(async () => made) })
    expect(await w.call('ref')).toEqual(after)
    w.tick(READ_TTL + 1)
    expect(await w.call('withdraw', { amount: 100_000, details: 'Карта 0000 0000 0000 1234' })).toEqual(made)
    expect(await w.call('ref')).toEqual(made)
  })

  it('openLink только https: javascript: и http: отказ E7002, ничего не открыто', async () => {
    const open = vi.fn()
    const s = setup({}, {}, { open, navigator: window.navigator } as unknown as Window)
    for (const url of ['javascript:alert(1)', 'http://example.com', 'https://user:pw@example.com', 'data:text/html,x', 'not a url']) {
      expect((await failOf(s.call('openLink', { url }))).code, url).toBe('E7002')
    }
    expect(open).not.toHaveBeenCalled()
    await s.call('openLink', { url: 'https://example.com/help' })
    expect(open).toHaveBeenCalledWith('https://example.com/help', '_blank', 'noopener,noreferrer')
    expect(httpsUrl('https://example.com')).toBe(true)
  })

  it('в Telegram ссылка t.me открывается чатом, остальные браузером; поддержка ведёт на контакт из настроек', async () => {
    const tg = { openLink: vi.fn(), openTelegramLink: vi.fn() }
    const who = { ...me, support_url: 'https://t.me/example_support' }
    const s = setup({}, {}, undefined, who)
    s.b.app.tg = tg as unknown as TgWebApp
    await s.call('openLink', { url: 'https://t.me/example_news' })
    s.tick(1000)
    await s.call('openLink', { url: 'https://example.com/help' })
    await s.call('openSupport')
    expect(tg.openTelegramLink.mock.calls).toEqual([['https://t.me/example_news'], ['https://t.me/example_support']])
    expect(tg.openLink.mock.calls).toEqual([['https://example.com/help']])
  })

  it('превью: действия не выполняются, E7007', async () => {
    const promo = vi.fn()
    const s = setup({ promo }, { mode: 'preview', money: async () => ({ action: 'buy', status: 'paid' }) })
    for (const name of ['promo', 'buy', 'trial', 'deviceDelete'] as MethodName[]) {
      expect((await failOf(s.call(name, {}))).code, name).toBe('E7007')
    }
    expect(promo).not.toHaveBeenCalled()
  })

  it('хранилище дизайна: до 50 ключей, удаление null', async () => {
    const s = setup()
    for (let i = 0; i < STORE_KEYS; i++) await s.call('storage.set', { key: 'k' + i, value: 'v' })
    expect((await failOf(s.call('storage.set', { key: 'extra', value: 'v' }))).code).toBe('E7002')
    await s.call('storage.set', { key: 'k0', value: null })
    await s.call('storage.set', { key: '__proto__', value: 'x' })
    expect(await s.call('storage.get', { key: '__proto__' })).toBe('x')
    expect(await s.call('storage.get', { key: 'k0' })).toBeNull()
  })
})

describe('ошибки JS дизайна', () => {
  it('reportError отдаёт текст и стек колбэку хоста, в живом режиме и в превью', async () => {
    for (const mode of ['live', 'preview'] as const) {
      const report = vi.fn()
      const s = setup({}, { mode, report })
      expect(await s.call('reportError', { message: 'TypeError: x', stack: 'at app.js:1' })).toBeNull()
      expect(report).toHaveBeenCalledWith({ message: 'TypeError: x', stack: 'at app.js:1' })
    }
  })

  it('reportError есть всегда: без разделов, вне Telegram и без листа', () => {
    expect(capsFor(ALL, { ...me, features: [] }, false, false)).toContain('reportError')
  })
})

describe('capsFor: возможности по разделам, Telegram и листу денег', () => {
  it('выключенный раздел убирает его методы', () => {
    const caps = capsFor(ALL, { ...me, features: ['balance'] }, true, true)
    expect(caps).toContain('topup')
    expect(caps).toContain('history')
    for (const m of ['devices', 'deviceDelete', 'gifts', 'giftBuy', 'promo', 'ref', 'trial', 'openSupport']) expect(caps, m).not.toContain(m)
  })

  it('без Telegram нет вибрации и закрытия, без листа нет денег', () => {
    const caps = capsFor(ALL, me, false, false)
    expect(caps).not.toContain('haptic')
    expect(caps).not.toContain('close')
    for (const m of SHEET) expect(caps).not.toContain(m)
    expect(caps).toContain('me')
  })
})
