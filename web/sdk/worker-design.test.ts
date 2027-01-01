import { readFileSync } from 'node:fs'
import path from 'node:path'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createHost, type Host, type HostOptions } from '../src/app/design/host'
import { METHODS, type BridgeError, type MethodName } from '../src/app/design/protocol'
import { golden } from '../src/lib/testing/golden'
import type { AdminMe, MeResponse, TariffsResponse } from '../src/lib/types.gen'
import { SAMPLE_PALETTE } from './sample'
import { connect, DesignError, type Design } from './worker-design'

const me = golden<MeResponse>('me_en')
/** Тексты кабинета по умолчанию, как их отдаёт сервер (golden из api). */
const readTexts = (lang: string): Record<string, string> =>
  (JSON.parse(readFileSync(path.resolve(process.cwd(), `../api/testdata/texts_${lang}_app.json`), 'utf8')) as { texts: Record<string, string> }).texts
const flush = () => new Promise((r) => setTimeout(r, 0))
/** Ждёт, пока сообщение дойдёт: у порта своя очередь, одного тика ему может не хватить. */
const until = (check: () => void) => vi.waitFor(check, { interval: 5 })

type Listener = (e: MessageEvent) => void
/** Окно со слушателями по типу события; postMessage доставляет message от from с источником origin. */
function fakeWindow(origin: string) {
  const listeners = new Map<string, Set<Listener>>()
  const of = (type: string) => listeners.get(type) ?? listeners.set(type, new Set()).get(type)!
  const w = {
    parent: null as unknown,
    document,
    from: null as unknown,
    addEventListener: (type: string, f: Listener) => void of(type).add(f),
    removeEventListener: (type: string, f: Listener) => void of(type).delete(f),
    postMessage(data: unknown, _target: string, transfer: Transferable[] = []) {
      const e = { data, source: w.from, origin, ports: transfer } as unknown as MessageEvent
      setTimeout(() => of('message').forEach((f) => f(e)))
    },
    /** Событие окна, например error или unhandledrejection. */
    fire: (type: string, e: object) => of(type).forEach((f) => f(e as MessageEvent)),
  }
  return w
}

let host: Host | null = null
afterEach(() => {
  host?.stop()
  host = null
  for (const el of document.querySelectorAll('worker-design-sample')) el.remove()
  document.documentElement.removeAttribute('data-theme')
  document.documentElement.removeAttribute('style')
  vi.restoreAllMocks()
})

/** Страница кабинета с хостом моста и фрейм дизайна, в котором работает SDK. opened: когда абонент вошёл. */
function framed(methods: HostOptions['methods'], caps: MethodName[], opened: Promise<void> = Promise.resolve()) {
  const page = fakeWindow('null') // сообщения странице приходят из песочницы
  const frame = fakeWindow('https://bot.example.org')
  frame.parent = page
  frame.from = page
  page.from = frame
  host = createHost({
    frame: { contentWindow: frame },
    origin: 'null',
    win: page as unknown as HostOptions['win'],
    methods,
    caps: () => caps,
    init: () => opened.then(() => ({ mode: 'live', platform: 'ios', tg: { in: true, version: '8.0' }, lang: 'en', scheme: 'light', palette: me.palette, texts: { 'app.days': '{n|day|days}' }, insets: { top: 10, right: 0, bottom: 20, left: 0 }, viewport: { width: 390, height: 844 }, me })),
    fail: (code) => ({ code, text: 'мост ' + code }),
    error: (e) => (e as { e: BridgeError }).e,
    onFallback: () => {},
  })
  return { win: frame as unknown as Window, host }
}

describe('SDK против хоста кабинета', () => {
  it('рукопожатие, init, методы и ошибки кодом ядра', async () => {
    const tariffs = golden<TariffsResponse>('tariffs')
    const { win } = framed(
      {
        me: async () => me,
        tariffs: async (p?: { gift?: boolean }) => (p?.gift ? { tariffs: [] } : tariffs),
        promo: async () => Promise.reject({ e: { code: 'E5001', text: 'No such code' } }),
      },
      ['me', 'tariffs', 'promo'],
    )
    const wd = await connect({ window: win })
    expect(wd.mode).toBe('live')
    expect(wd.state.me).toEqual(me)
    expect(wd.state.insets.bottom).toBe(20)
    expect(wd.has('promo')).toBe(true)
    expect(wd.has('buy')).toBe(false)
    expect(await wd.tariffs()).toEqual(tariffs)
    expect(await wd.tariffs({ gift: true })).toEqual({ tariffs: [] })
    const err = await wd.promo({ code: 'NOPE' }).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(DesignError)
    expect(err).toMatchObject({ code: 'E5001', text: 'No such code' })
    expect(await wd.buy({ tariff_id: 1, days: 30 }).catch((e: DesignError) => e.code)).toBe('E7001')
    expect(wd.t('app.days', { n: 3 })).toBe('3 days')
    expect(wd.t('app.nope')).toBe('app.nope')
  })

  it('события обновляют состояние раньше подписчиков, тема ложится на корень', async () => {
    const { win, host } = framed({}, [])
    const wd = await connect({ window: win })
    const root = document.documentElement
    expect(root.dataset.theme).toBe('light')
    expect(root.style.getPropertyValue('--wd-bg')).toBe(me.palette.light.bg)
    expect(root.style.getPropertyValue('--wd-inset-top')).toBe('10px')
    const seen: boolean[] = []
    const off = wd.on('visible', () => seen.push(wd.state.visible))
    host.emit('visible', { visible: false })
    host.emit('theme', { scheme: 'dark', palette: me.palette })
    await until(() => expect(root.dataset.theme).toBe('dark'))
    expect(seen).toEqual([false])
    expect(root.style.getPropertyValue('--wd-accent')).toBe(me.palette.dark.accent)
    off()
    host.emit('visible', { visible: true })
    await until(() => expect(wd.state.visible).toBe(true))
    expect(seen).toEqual([false])
  })

  it('ошибки JS страницы уходят кабинету reportError: не чаще раза в секунду и не больше 20 за страницу', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    try {
      const got: { message: string; stack?: string }[] = []
      const { win } = framed({ reportError: async (p: never) => (got.push(p), null) }, ['reportError'])
      await connect({ window: win })
      const fw = win as unknown as ReturnType<typeof fakeWindow>
      const boom = new Error('boom')
      fw.fire('error', { message: 'Uncaught Error: boom', error: boom })
      fw.fire('error', { message: 'second' })
      await until(() => expect(got).toEqual([{ message: 'boom', stack: boom.stack!.slice(0, 2048) }]))
      vi.setSystemTime(Date.now() + 1_001)
      fw.fire('unhandledrejection', { reason: 'x'.repeat(5_000) })
      await until(() => expect(got[1]).toEqual({ message: 'x'.repeat(1024) }))
      for (let i = 0; i < 30; i++) {
        vi.setSystemTime(Date.now() + 1_001)
        fw.fire('error', { message: 'again ' + i })
      }
      await until(() => expect(got).toHaveLength(20))
      await flush()
      expect(got).toHaveLength(20)
    } finally {
      vi.useRealTimers()
    }
  })

  it('вход дольше предела: кабинет ответил на hello, connect ждёт init до входа абонента', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    try {
      let enter = () => {}
      const { win } = framed({}, [], new Promise((r) => (enter = r)))
      const answer = connect({ window: win }).catch((e: unknown) => e)
      await vi.advanceTimersByTimeAsync(5 * 60_000)
      enter()
      expect(await answer).toMatchObject({ mode: 'live', state: { lang: 'en' } })
    } finally {
      vi.useRealTimers()
    }
  })

  it('кабинет не знает версию протокола: отказ E7006 сразу, без ожидания', async () => {
    const page = fakeWindow('null')
    const frame = fakeWindow('https://bot.example.org')
    frame.parent = page
    frame.from = page
    // Кабинет понимает только версию 2: на hello версии 1 отвечает отказом.
    page.postMessage = () => frame.postMessage({ wd: 'refuse', v: 2, e: { code: 'E7006', text: 'мост E7006' } }, '*')
    const started = Date.now()
    const err = await connect({ window: frame as unknown as Window, timeoutMs: 3_000 }).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(DesignError)
    expect(err).toMatchObject({ code: 'E7006', text: 'мост E7006' })
    expect(Date.now() - started).toBeLessThan(1_000)
  })

  it('во фрейме без кабинета: отказ E7010 с текстом Worker по языку браузера, пример не включается', async () => {
    const page = fakeWindow('null')
    const frame = fakeWindow('https://other.example.org')
    frame.parent = page
    const texts = { ru: readTexts('ru'), en: readTexts('en') }
    const ru = Object.assign(frame, { navigator: { language: 'ru-RU' } })
    await expect(connect({ window: ru as unknown as Window, timeoutMs: 20 })).rejects.toMatchObject({ code: 'E7010', text: texts.ru['err.bridge_no_host'] })
    const en = Object.assign(frame, { navigator: { language: 'de' } })
    await expect(connect({ window: en as unknown as Window, timeoutMs: 20 })).rejects.toMatchObject({ code: 'E7010', text: texts.en['err.bridge_no_host'] })
    expect(document.querySelector('worker-design-sample')).toBeNull()
  })
})

describe('режим примера в верхнем окне', () => {
  async function sample(): Promise<Design> {
    expect(window.parent).toBe(window)
    return connect()
  }

  it('данные примера без запросов к серверу, плашка состояний и темы', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch')
    vi.spyOn(window, 'matchMedia').mockReturnValue({ matches: false } as MediaQueryList)
    const wd = await sample()
    expect(wd.mode).toBe('sample')
    expect(wd.state.me.sub?.state).toBe('active')
    expect(wd.has('haptic')).toBe(false)
    const plate = document.querySelector('worker-design-sample')!.shadowRoot!
    const press = (label: string) => [...plate.querySelectorAll('button')].find((b) => b.textContent === label)!.click()
    const kinds: (string | null)[] = []
    wd.on('me', (m) => kinds.push(m.sub ? (m.sub.ending ? 'ending' : m.sub.state) : null))
    press('Кончается')
    press('Кончилась')
    press('Нет подписки')
    press('Тёмная')
    await flush()
    expect(kinds).toEqual(['ending', 'expired', null])
    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(document.documentElement.style.getPropertyValue('--wd-bg')).toBe(SAMPLE_PALETTE.dark.bg)
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('покупка на примере: цена из набора, событие pay; параметры проверяются как в кабинете', async () => {
    const wd = await sample()
    const tariff = (await wd.tariffs()).tariffs[0]!
    const period = tariff.periods[0]!
    expect((await wd.quote({ tariff_id: tariff.id, days: period.days })).price).toBe(period.price)
    const pays: string[] = []
    wd.on('pay', (r) => pays.push(r.status))
    expect(await wd.buy({ tariff_id: tariff.id, days: period.days })).toEqual({ action: 'buy', status: 'paid' })
    await flush()
    expect(pays).toEqual(['paid'])
    expect(await wd.call('buy', { tariff_id: 1, days: 30, price: 100 } as never).catch((e: DesignError) => e.code)).toBe('E7002')
    expect(await wd.openLink({ url: 'javascript:alert(1)' }).catch((e: DesignError) => e.code)).toBe('E7002')
    await wd.storage.set('k', 'v')
    expect(await wd.storage.get('k')).toBe('v')
  })

  it('тексты Worker по умолчанию: wd.t и ошибки примера те же, что отдаёт сервер', async () => {
    const ru = readTexts('ru')
    const wd = await sample()
    expect(wd.state.lang).toBe('ru')
    expect(wd.t('app.home_connect')).toBe(ru['app.home_connect'])
    expect(wd.t('app.buy_days', { days: 3 })).toBe('3 дня')
    const fail = (p: Promise<unknown>) => p.catch((e: DesignError) => ({ code: e.code, text: e.text }))
    expect(await fail(wd.promo({ code: 'NOPE' }))).toEqual({ code: 'E5001', text: ru['err.promo_not_found'] })
    expect(await fail(wd.quote({ tariff_id: 999, days: 1 }))).toEqual({ code: 'E1001', text: ru['err.not_found'] })
    expect(await fail(wd.giftShow({ id: 1 }))).toEqual({ code: 'E7007', text: ru['err.bridge_preview'] })
    expect(await fail(wd.openLink({ url: 'http://x.example' }))).toEqual({ code: 'E7002', text: ru['err.bridge_bad_params'] })
    expect(await fail(wd.call('nope' as never))).toEqual({ code: 'E7001', text: ru['err.bridge_no_method'] })
    expect(await fail(wd.haptic({ kind: 'light' }))).toEqual({ code: 'E7001', text: ru['err.bridge_no_method'] })
  })

  it('у каждого метода без точки своя функция', async () => {
    const wd = await sample()
    for (const m of Object.keys(METHODS).filter((x) => !x.includes('.'))) expect(typeof (wd as unknown as Record<string, unknown>)[m], m).toBe('function')
  })

  it('палитра примера это forest из ядра', () => {
    expect(SAMPLE_PALETTE).toEqual(golden<AdminMe>('admin_me_owner').palette)
  })
})
