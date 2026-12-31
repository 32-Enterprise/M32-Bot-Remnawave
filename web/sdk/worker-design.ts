// SDK своего дизайна Mini App Worker. Дизайн во фрейме кабинета зовёт connect(): SDK здоровается с кабинетом,
// получает свой канал и init (подписка, тарифы по запросу, тема, тексты, отступы) и дальше зовёт методы моста
// wd.buy(), wd.devices() и другие. Открытый сам по себе (верхнее окно, не во фрейме) SDK работает на данных
// примера с плашкой состояний и темы, к серверу не ходит. Во фрейме кабинета пример не включается никогда.
import { MAX_ID, METHODS } from '../src/app/design/protocol'
import type { BridgeError, EventData, EventName, Init, Insets, MethodName, MethodParams, MethodResults, Scheme } from '../src/app/design/wire'
import { format } from '../src/lib/format'
import type { MeResponse, PaletteSideView, PaletteView } from '../src/lib/types.gen'
import { sampleHost } from './sample'
import { browserLang, SDK_TEXTS } from './texts'

export type * from '../src/app/design/wire'
export type * from '../src/lib/types.gen'

/** Версия SDK: уходит кабинету в hello, видна в журнале превью. */
export const SDK_VERSION = '1.0.0'

/** Версия протокола моста. */
export const PROTOCOL = 1

/** Ошибка метода: код ядра Worker (E....) или моста (E7xxx) и текст на языке абонента, его можно показать как есть.
 * Не хватает денег: money с ценой, балансом и недостачей в копейках. Пробному нужна подписка на канал (E3011):
 * channel со ссылкой на канал. E7010: кабинет не ответил на connect. */
export class DesignError extends Error {
  readonly code: string
  readonly text: string
  readonly money?: BridgeError['money']
  readonly channel?: BridgeError['channel']

  constructor(e: BridgeError) {
    super(`${e.code}: ${e.text}`)
    this.name = 'DesignError'
    this.code = e.code
    this.text = e.text
    if (e.money) this.money = e.money
    if (e.channel) this.channel = e.channel
  }
}

/** Аргументы метода: без параметров пусто, с необязательными можно не передавать. */
export type ParamsArg<M extends MethodName> = MethodParams[M] extends void ? [] : object extends MethodParams[M] ? [p?: MethodParams[M]] : [p: MethodParams[M]]

/** Метод моста как функция: wd.buy({ tariff_id, days }). storage.get и storage.set живут в wd.storage. */
export type Helpers = { [M in Exclude<MethodName, `${string}.${string}`>]: (...p: ParamsArg<M>) => Promise<MethodResults[M]> }

/** Текущее состояние: обновляется событиями раньше, чем их получат подписчики. */
export interface DesignState {
  me: MeResponse
  scheme: Scheme
  palette: PaletteView
  insets: Insets
  viewport: { width: number; height: number }
  lang: string
  texts: Record<string, string>
  /** false: дизайн закрыт экраном Worker (вход, техработы, оферта, оплата). */
  visible: boolean
}

export interface Design extends Helpers {
  /** live: абонент; preview: пример в админке; sample: SDK открыт сам по себе. */
  readonly mode: Init['mode']
  readonly v: number
  /** Методы, которые есть здесь и сейчас. Метода нет: раздел выключен владельцем или нет Telegram. */
  readonly caps: readonly MethodName[]
  readonly platform: string
  readonly tg: Init['tg']
  readonly state: DesignState
  has(m: MethodName): boolean
  call<M extends MethodName>(m: M, ...p: ParamsArg<M>): Promise<MethodResults[M]>
  /** Подписка на событие; ответ снимает подписку. */
  on<E extends Exclude<EventName, 'init'>>(ev: E, fn: (d: EventData[E]) => void): () => void
  /** Текст Worker по ключу с подстановками {имя}. Ключа нет: сам ключ. */
  t(key: string, vars?: Record<string, string | number>): string
  /** Хранилище дизайна у абонента: до 50 ключей, значение до 2048 знаков, null удаляет. */
  readonly storage: {
    get(key: string): Promise<string | null>
    set(key: string, value: string | null): Promise<null>
  }
}

export interface ConnectOptions {
  /** Сколько ждать ответа кабинета на hello, мс. По умолчанию 10 000. Дальше connect ждёт входа абонента без предела. */
  timeoutMs?: number
  /** Ставить ли тему на корень страницы: data-theme и переменные --wd-*. По умолчанию да. */
  theme?: boolean
  /** Окно дизайна. По умолчанию window. */
  window?: Window
}

type Port = { postMessage(m: unknown): void; onmessage: ((e: MessageEvent) => void) | null; close?(): void }

/** Подключиться к кабинету. Во фрейме кабинета: канал моста; открыт сам по себе: пример. */
export function connect(opts: ConnectOptions = {}): Promise<Design> {
  const win = opts.window ?? window
  if (win.parent === win) {
    const s = sampleHost(win)
    return Promise.resolve(design(s.port, s.init, win, opts))
  }
  return handshake(win, opts.timeoutMs ?? 10_000).then(({ port, init }) => {
    const wd = design(port, init, win, opts)
    watchErrors(wd, win)
    return wd
  })
}

/** Ошибки JS страницы кабинету через reportError: window error и unhandledrejection, не чаще раза в секунду
 * и не больше 20 за страницу. Текст и стек обрезаются до пределов моста. */
function watchErrors(wd: Design, win: Window) {
  if (!wd.has('reportError')) return
  let sent = 0
  let last = -Infinity
  const send = (err: unknown, text: string) => {
    const now = Date.now()
    if (sent >= 20 || now - last < 1000) return
    sent++
    last = now
    const e = err as { message?: unknown; stack?: unknown } | null | undefined
    const message = (typeof e?.message === 'string' && e.message) || text || String(err)
    const p: MethodParams['reportError'] = { message: message.slice(0, 1024) || 'Error' }
    if (typeof e?.stack === 'string' && e.stack) p.stack = e.stack.slice(0, 2048)
    wd.reportError(p).catch(() => {})
  }
  win.addEventListener('error', (e) => send((e as ErrorEvent).error, (e as ErrorEvent).message))
  win.addEventListener('unhandledrejection', (e) => send((e as PromiseRejectionEvent).reason, ''))
}

/** hello кабинету, welcome с портом от него же и первое событие init по порту. Срок только у welcome: init кабинет
 * шлёт после входа абонента, а вход бывает долгим. Кабинет не знает версию: отказ E7006 приходит сразу сообщением
 * refuse. */
function handshake(win: Window, timeoutMs: number): Promise<{ port: MessagePort; init: Init }> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      win.removeEventListener('message', onWelcome)
      reject(new DesignError({ code: 'E7010', text: SDK_TEXTS[browserLang(win)]['err.bridge_no_host']! }))
    }, timeoutMs)
    function onWelcome(e: MessageEvent) {
      const d = e.data as { wd?: unknown; v?: unknown; e?: Partial<BridgeError> } | null
      if (e.source !== win.parent || !d) return
      if (d.wd === 'refuse' && typeof d.e?.code === 'string' && typeof d.e.text === 'string') {
        clearTimeout(timer)
        win.removeEventListener('message', onWelcome)
        reject(new DesignError({ code: d.e.code, text: d.e.text }))
        return
      }
      if (d.wd !== 'welcome' || d.v !== PROTOCOL || !e.ports[0]) return
      clearTimeout(timer)
      win.removeEventListener('message', onWelcome)
      const p = e.ports[0]
      p.onmessage = (m: MessageEvent) => {
        const ev = m.data as { ev?: unknown; d?: Init } | null
        if (ev?.ev !== 'init' || !ev.d) return
        p.onmessage = null
        resolve({ port: p, init: ev.d })
      }
    }
    win.addEventListener('message', onWelcome)
    win.parent.postMessage({ wd: 'hello', v: [PROTOCOL], sdk: SDK_VERSION }, '*')
  })
}

const TOKENS: Record<keyof PaletteSideView, string> = {
  bg: 'bg', surface: 'surface', surface2: 'surface-2', text: 'text', hint: 'hint', line: 'line',
  accent: 'accent', accent_text: 'accent-text', link: 'link', danger: 'danger', ok: 'ok', warn: 'warn',
}

/** Тема на корень: data-theme, color-scheme и токены палитры --wd-bg, --wd-accent и другие; отступы --wd-inset-*. */
function paint(root: HTMLElement, s: DesignState) {
  root.dataset.theme = s.scheme
  root.style.colorScheme = s.scheme
  const side = s.palette[s.scheme]
  for (const [k, name] of Object.entries(TOKENS)) root.style.setProperty(`--wd-${name}`, side[k as keyof PaletteSideView])
  for (const k of ['top', 'right', 'bottom', 'left'] as const) root.style.setProperty(`--wd-inset-${k}`, `${s.insets[k]}px`)
}

function design(port: Port, init: Init, win: Window, opts: ConnectOptions): Design {
  const state: DesignState = { me: init.me, scheme: init.scheme, palette: init.palette, insets: init.insets, viewport: init.viewport, lang: init.lang, texts: init.texts, visible: true }
  const pending = new Map<number, { ok(r: unknown): void; fail(e: DesignError): void }>()
  const listeners = new Map<string, Set<(d: unknown) => void>>()
  const root = win.document?.documentElement
  const themed = opts.theme !== false && !!root
  let next = 0
  if (themed) paint(root, state)

  port.onmessage = (e: MessageEvent) => {
    const m = e.data as { id?: number; ok?: boolean; r?: unknown; e?: BridgeError; ev?: string; d?: unknown } | null
    if (!m) return
    if (typeof m.id === 'number') {
      const p = pending.get(m.id)
      pending.delete(m.id)
      if (m.ok) p?.ok(m.r)
      else p?.fail(new DesignError(m.e ?? { code: 'E7002', text: '' }))
      return
    }
    if (typeof m.ev === 'string') event(m.ev, m.d)
  }

  function event(ev: string, d: unknown) {
    if (ev === 'me') state.me = d as MeResponse
    if (ev === 'theme') Object.assign(state, d as EventData['theme'])
    if (ev === 'insets') state.insets = d as Insets
    if (ev === 'viewport') state.viewport = d as EventData['viewport']
    if (ev === 'texts') Object.assign(state, d as EventData['texts'])
    if (ev === 'visible') state.visible = (d as EventData['visible']).visible
    if (themed && (ev === 'theme' || ev === 'insets')) paint(root, state)
    for (const fn of listeners.get(ev) ?? []) fn(d)
  }

  function call<M extends MethodName>(m: M, ...p: ParamsArg<M>): Promise<MethodResults[M]> {
    do {
      next = next >= MAX_ID ? 1 : next + 1
    } while (pending.has(next))
    const id = next
    return new Promise((ok, fail) => {
      pending.set(id, { ok: ok as (r: unknown) => void, fail })
      port.postMessage(p[0] === undefined ? { id, m } : { id, m, p: p[0] })
    })
  }

  const helpers = Object.fromEntries(
    Object.keys(METHODS)
      .filter((m) => !m.includes('.'))
      .map((m) => [m, (...p: unknown[]) => call(m as MethodName, ...(p as []))]),
  ) as unknown as Helpers

  return {
    ...helpers,
    mode: init.mode,
    v: init.v,
    caps: init.caps,
    platform: init.platform,
    tg: init.tg,
    state,
    has: (m) => init.caps.includes(m),
    call,
    on(ev, fn) {
      const set = listeners.get(ev) ?? new Set()
      listeners.set(ev, set)
      set.add(fn as (d: unknown) => void)
      return () => void set.delete(fn as (d: unknown) => void)
    },
    t: (key, vars) => format(state.texts[key] ?? key, vars),
    storage: {
      get: (key) => call('storage.get', { key }),
      set: (key, value) => call('storage.set', { key, value }),
    },
  }
}
