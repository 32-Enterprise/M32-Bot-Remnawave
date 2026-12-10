import { afterEach, describe, expect, it, vi } from 'vitest'
import { createHost, type HostOptions } from './host'
import { HANDSHAKES, MAX_PENDING } from './limits'
import type { MethodName, Response } from './protocol'

/** Окно фрейма: запоминает, что ему отправила страница. */
function fakeFrameWindow() {
  const sent: { msg: unknown; target: string; ports: MessagePort[] }[] = []
  return {
    sent,
    postMessage(msg: unknown, target: string, transfer?: Transferable[]) {
      sent.push({ msg, target, ports: (transfer ?? []) as MessagePort[] })
    },
  }
}

/** Окно страницы: один слушатель message, тест сам доставляет события. */
function fakeWin() {
  let fn: ((e: MessageEvent) => void) | null = null
  return {
    addEventListener: (_: string, f: (e: MessageEvent) => void) => void (fn = f),
    removeEventListener: () => void (fn = null),
    deliver: (data: unknown, source: unknown, origin: string) => fn?.({ data, source, origin } as MessageEvent),
    get listening() {
      return fn !== null
    },
  }
}

let clock = 0
const opened: MessagePort[] = []
afterEach(() => {
  for (const p of opened.splice(0)) p.close()
  clock = 0
})

function setup(over: Partial<HostOptions> = {}) {
  const frameWin = fakeFrameWindow()
  const win = fakeWin()
  const timers: { fn: () => void; at: number }[] = []
  const fallback = vi.fn()
  const log = vi.fn()
  const calls: [string, unknown][] = []
  const methods: HostOptions['methods'] = {
    me: async () => ({ lang: 'ru' }),
    buy: () => new Promise(() => {}),
    topup: async () => ({ status: 'paid' }),
    promo: async (p: unknown) => {
      calls.push(['promo', p])
      return { kind: 'days', value: 3 }
    },
    tariffs: () => new Promise(() => {}),
  }
  const host = createHost({
    frame: { contentWindow: frameWin },
    origin: 'null',
    win: win as unknown as HostOptions['win'],
    methods,
    caps: () => ['me', 'buy', 'topup', 'promo', 'tariffs'] as MethodName[],
    init: async () => ({ mode: 'live', platform: 'web', tg: { in: false, version: '' }, lang: 'ru', scheme: 'light', palette: {} as never, texts: {}, insets: { top: 0, right: 0, bottom: 0, left: 0 }, viewport: { width: 390, height: 844 }, me: {} as never }),
    fail: (code) => ({ code, text: 'текст ' + code }),
    error: () => ({ code: 'E9999', text: 'сбой' }),
    onFallback: fallback,
    onLog: log,
    now: () => clock,
    timer: {
      set: (fn, ms) => timers.push({ fn, at: clock + ms }) - 1,
      clear: (h) => void (timers[h as number] = { fn: () => {}, at: Infinity }),
    },
    ...over,
  })
  const tick = (ms: number) => {
    clock += ms
    for (const t of timers) if (t.at <= clock) {
      t.at = Infinity
      t.fn()
    }
  }
  /** Рукопожатие от своего фрейма; порт дизайна и первое сообщение по нему (init). */
  async function hello(data: unknown = { wd: 'hello', v: [1], sdk: '1.0.0' }) {
    const before = frameWin.sent.length
    win.deliver(data, frameWin, 'null')
    const got = frameWin.sent[before]
    if (!got) return null
    const port = got.ports[0]!
    opened.push(port)
    const inbox: unknown[] = []
    const waiters: ((v: unknown) => void)[] = []
    port.onmessage = (e) => {
      const w = waiters.shift()
      if (w) w(e.data)
      else inbox.push(e.data)
    }
    const next = () => (inbox.length > 0 ? Promise.resolve(inbox.shift()) : new Promise<unknown>((r) => waiters.push(r)))
    const init = await next()
    return { port, got, next, init, inbox }
  }
  return { host, frameWin, win, fallback, log, tick, hello, calls }
}

const settle = () => new Promise((r) => setTimeout(r, 5))

describe('хост моста: рукопожатие', () => {
  it('hello своего фрейма: welcome с портом и init с возможностями', async () => {
    const s = setup()
    const h = (await s.hello())!
    expect(h.got.msg).toEqual({ wd: 'welcome', v: 1 })
    expect(h.got.target).toBe('*')
    expect(h.init).toMatchObject({ ev: 'init', d: { v: 1, caps: ['me', 'buy', 'topup', 'promo', 'tariffs'], mode: 'live', lang: 'ru' } })
    expect(s.log).toHaveBeenCalledWith('hello', '1.0.0')
  })

  it('чужое окно, чужой источник и чужая форма: ничего не отправлено', () => {
    const s = setup()
    s.win.deliver({ wd: 'hello', v: [1] }, {}, 'null')
    s.win.deliver({ wd: 'hello', v: [1] }, s.frameWin, 'https://evil.example')
    s.win.deliver({ wd: 'hello', v: [1], x: 1 }, s.frameWin, 'null')
    expect(s.frameWin.sent).toEqual([])
  })

  it('чужая версия: отказ E7006 сообщением без порта и сразу откат на «Карту», дальше хост не слушает', () => {
    const s = setup()
    s.win.deliver({ wd: 'hello', v: [2] }, s.frameWin, 'null')
    expect(s.frameWin.sent).toEqual([{ msg: { wd: 'refuse', v: 1, e: { code: 'E7006', text: 'текст E7006' } }, target: '*', ports: [] }])
    expect(s.log).toHaveBeenCalledWith('error', 'E7006')
    expect(s.fallback).toHaveBeenCalledExactlyOnceWith('version')
    expect(s.win.listening).toBe(false)
    s.win.deliver({ wd: 'hello', v: [1] }, s.frameWin, 'null')
    s.tick(60_000)
    expect(s.frameWin.sent).toHaveLength(1)
    expect(s.fallback).toHaveBeenCalledTimes(1)
  })

  it('свой хостинг: hello только с его источника, welcome ровно на него', async () => {
    const s = setup({ origin: 'https://design.example.org' })
    s.win.deliver({ wd: 'hello', v: [1] }, s.frameWin, 'null')
    expect(s.frameWin.sent).toEqual([])
    s.win.deliver({ wd: 'hello', v: [1] }, s.frameWin, 'https://design.example.org')
    expect(s.frameWin.sent[0]?.target).toBe('https://design.example.org')
    opened.push(...s.frameWin.sent[0]!.ports)
  })

  it('повторное рукопожатие закрывает старый порт; больше 5 за минуту не принимаются', async () => {
    const s = setup({ methods: { me: async () => ({ lang: 'ru' }), ready: async () => null }, caps: () => ['me', 'ready'] })
    const first = (await s.hello())!
    first.port.postMessage({ id: 1, m: 'me' })
    const second = (await s.hello())!
    await settle()
    expect(first.inbox).toEqual([])
    second.port.postMessage({ id: 1, m: 'me' })
    expect(await second.next()).toEqual({ id: 1, ok: true, r: { lang: 'ru' } })
    second.port.postMessage({ id: 2, m: 'ready' })
    await second.next()
    for (let i = 2; i < HANDSHAKES.max; i++) expect(await s.hello()).not.toBeNull()
    expect(await s.hello()).toBeNull()
    expect(s.log).toHaveBeenCalledWith('error', 'E7008')
    s.tick(HANDSHAKES.windowMs)
    expect(await s.hello()).not.toBeNull()
  })
})

describe('хост моста: запросы', () => {
  it('ответ метода, отказ по форме и метода нет в возможностях', async () => {
    const s = setup()
    const h = (await s.hello())!
    h.port.postMessage({ id: 1, m: 'promo', p: { code: 'SALE' } })
    expect(await h.next()).toEqual({ id: 1, ok: true, r: { kind: 'days', value: 3 } })
    expect(s.calls).toEqual([['promo', { code: 'SALE' }]])
    h.port.postMessage({ id: 2, m: 'promo', p: { code: '' } })
    expect(await h.next()).toEqual({ id: 2, ok: false, e: { code: 'E7002', text: 'текст E7002' } })
    h.port.postMessage({ id: 3, m: 'devices' })
    expect(await h.next()).toEqual({ id: 3, ok: false, e: { code: 'E7001', text: 'текст E7001' } })
    h.port.postMessage({ id: 4, m: 'openInvoice' })
    expect(await h.next()).toEqual({ id: 4, ok: false, e: { code: 'E7001', text: 'текст E7001' } })
    // Без номера ответить некому: сообщение отброшено, в журнале ошибка.
    h.port.postMessage({ m: 'me' })
    await settle()
    expect(h.inbox).toEqual([])
    expect(s.log).toHaveBeenCalledWith('error', 'E7002')
  })

  it('отказ метода: ошибка ядра как есть', async () => {
    const t = setup({ methods: { me: async () => Promise.reject(new Error('нет')) }, caps: () => ['me'], error: (e) => ({ code: 'E5001', text: (e as Error).message }) })
    const h = (await t.hello())!
    h.port.postMessage({ id: 9, m: 'me' })
    expect(await h.next()).toEqual({ id: 9, ok: false, e: { code: 'E5001', text: 'нет' } })
  })

  it('500 запросов разом: лишние получают отказ частоты, потом мост работает', async () => {
    const s = setup({ methods: { me: async () => 1 }, caps: () => ['me'] })
    const h = (await s.hello())!
    for (let i = 1; i <= 500; i++) h.port.postMessage({ id: i, m: 'me' })
    const got: Response[] = []
    for (let i = 0; i < 500; i++) got.push((await h.next()) as Response)
    // Ведро на 60 сообщений сразу; часть может упереться ещё и в предел ждущих: это тоже отказ частоты.
    const done = got.filter((r) => r.ok).length
    expect(done).toBeGreaterThan(0)
    expect(done).toBeLessThanOrEqual(60)
    expect(got.filter((r) => !r.ok && r.e.code === 'E7008').length).toBe(500 - done)
    s.tick(1000)
    h.port.postMessage({ id: 501, m: 'me' })
    expect(await h.next()).toEqual({ id: 501, ok: true, r: 1 })
  })

  it('ждущих не больше 16, номер не повторяется среди ждущих', async () => {
    const s = setup()
    const h = (await s.hello())!
    for (let i = 1; i <= MAX_PENDING; i++) h.port.postMessage({ id: i, m: 'tariffs' })
    h.port.postMessage({ id: 100, m: 'tariffs' })
    expect(await h.next()).toEqual({ id: 100, ok: false, e: { code: 'E7008', text: 'текст E7008' } })
    s.host.stop()
    const t = setup()
    const g = (await t.hello())!
    g.port.postMessage({ id: 5, m: 'tariffs' })
    g.port.postMessage({ id: 5, m: 'tariffs' })
    expect(await g.next()).toEqual({ id: 5, ok: false, e: { code: 'E7002', text: 'текст E7002' } })
  })

  it('денежное действие одно за раз, заявка на вывод тоже идёт листом', async () => {
    const pending = () => new Promise(() => {})
    const s = setup({ methods: { buy: pending, topup: pending, withdraw: pending }, caps: () => ['buy', 'topup', 'withdraw'] as MethodName[] })
    const h = (await s.hello())!
    h.port.postMessage({ id: 1, m: 'buy', p: { tariff_id: 1, days: 30 } })
    h.port.postMessage({ id: 2, m: 'topup', p: { amount: 10000 } })
    expect(await h.next()).toEqual({ id: 2, ok: false, e: { code: 'E7003', text: 'текст E7003' } })
    h.port.postMessage({ id: 3, m: 'withdraw', p: { amount: 10000, details: 'Карта 0000 0000 0000 1234' } })
    expect(await h.next()).toEqual({ id: 3, ok: false, e: { code: 'E7003', text: 'текст E7003' } })
  })
})

describe('хост моста: журнал', () => {
  it('ready одной записью, запросы именем метода, отказы кодом, методом и текстом', async () => {
    const s = setup({ methods: { ready: async () => null, me: async () => 1, buy: () => Promise.reject(new Error('нет')) }, caps: () => ['ready', 'me', 'buy'], error: () => ({ code: 'E7007', text: 'в превью нельзя' }) })
    const h = (await s.hello())!
    h.port.postMessage({ id: 1, m: 'me' })
    await h.next()
    h.port.postMessage({ id: 2, m: 'ready' })
    await h.next()
    h.port.postMessage({ id: 3, m: 'ready' })
    await h.next()
    h.port.postMessage({ id: 4, m: 'buy', p: { tariff_id: 1, days: 30 } })
    await h.next()
    h.port.postMessage({ id: 5, m: 'devices' })
    await h.next()
    expect(s.log.mock.calls).toEqual([
      ['hello', '1.0.0'],
      ['request', 'me'],
      ['ready', ''],
      ['request', 'buy'],
      ['error', 'E7007', { m: 'buy', text: 'в превью нельзя' }],
      ['error', 'E7001', { m: 'devices', text: 'текст E7001' }],
    ])
  })
})

describe('хост моста: события и откат', () => {
  it('событие уходит только после рукопожатия', async () => {
    const s = setup()
    s.host.emit('visible', { visible: false })
    const h = (await s.hello())!
    s.host.emit('visible', { visible: false })
    expect(await h.next()).toEqual({ ev: 'visible', d: { visible: false } })
  })

  it('нет hello за 15 секунд: откат на «Карту» один раз, слушатель снят', () => {
    const s = setup()
    s.tick(14_999)
    expect(s.fallback).not.toHaveBeenCalled()
    s.tick(1)
    expect(s.fallback).toHaveBeenCalledWith('timeout')
    expect(s.win.listening).toBe(false)
    s.host.failed()
    expect(s.fallback).toHaveBeenCalledTimes(1)
  })

  it('фрейм не загрузился: откат сразу; после hello и ready таймер не срабатывает', async () => {
    const s = setup()
    s.host.failed()
    expect(s.fallback).toHaveBeenCalledWith('load')
    const t = setup({ methods: { ready: async () => null }, caps: () => ['ready'] })
    const h = (await t.hello())!
    h.port.postMessage({ id: 1, m: 'ready' })
    expect(await h.next()).toEqual({ id: 1, ok: true, r: null })
    t.tick(60_000)
    expect(t.fallback).not.toHaveBeenCalled()
  })

  it('hello есть, ready нет за 15 секунд после init: тот же откат один раз', async () => {
    const s = setup({ methods: { ready: async () => null, me: async () => 1 }, caps: () => ['ready', 'me'] })
    const h = (await s.hello())!
    // Другие запросы не считаются готовностью.
    h.port.postMessage({ id: 1, m: 'me' })
    await h.next()
    s.tick(14_999)
    expect(s.fallback).not.toHaveBeenCalled()
    s.tick(1)
    expect(s.fallback).toHaveBeenCalledWith('ready')
    expect(s.win.listening).toBe(false)
    s.tick(60_000)
    s.host.failed()
    expect(s.fallback).toHaveBeenCalledTimes(1)
  })

  it('отсчёт ready идёт от init: пока кабинет не открыт (вход), откат не срабатывает', async () => {
    let open: () => void = () => {}
    const gate = new Promise<void>((r) => (open = r))
    const s = setup({ init: async () => (await gate, { mode: 'live', platform: 'web', tg: { in: false, version: '' }, lang: 'ru', scheme: 'light', palette: {} as never, texts: {}, insets: { top: 0, right: 0, bottom: 0, left: 0 }, viewport: { width: 390, height: 844 }, me: {} as never }) })
    s.win.deliver({ wd: 'hello', v: [1] }, s.frameWin, 'null')
    opened.push(...s.frameWin.sent[0]!.ports)
    s.tick(60_000)
    expect(s.fallback).not.toHaveBeenCalled()
    open()
    await settle()
    s.tick(15_000)
    expect(s.fallback).toHaveBeenCalledWith('ready')
  })
})
