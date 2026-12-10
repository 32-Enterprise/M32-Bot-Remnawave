// Хост моста wd на странице кабинета: принимает hello только от своего фрейма, отдаёт ему отдельный MessagePort
// и дальше слушает только порт. Каждое сообщение проверяется по форме (protocol.ts) и пределам (limits.ts),
// метод зовёт модель кабинета через methods. Нет hello за 15 секунд, нет ready за 15 секунд после init
// или фрейм не загрузился: откат на «Карту».
import { bucket, HANDSHAKES, MAX_PENDING, RATE, windowed } from './limits'
import { parseHello, parseMessage, SHEET, VERSION, type BridgeError, type EventData, type EventName, type Init, type MethodName, type Refuse } from './protocol'

/** Метод моста: параметры уже проверены по схеме. */
export type Method = (p: never) => Promise<unknown>
export type Methods = Partial<Record<MethodName, Method>>

/** Что пишется в журнал моста (превью в админке): рукопожатие, готовность, отказы, запросы дизайна. */
export type LogKind = 'hello' | 'ready' | 'error' | 'request'

/** Подробности записи журнала: метод запроса и текст отказа, когда они известны. */
export interface LogMore {
  m?: MethodName
  text?: string
}

export interface HostOptions {
  /** Фрейм дизайна: hello принимается только от его окна. */
  frame: { readonly contentWindow: unknown }
  /** Источник фрейма: 'null' у архива в песочнице, https://<хост> у своего хостинга. */
  origin: string
  win: Pick<Window, 'addEventListener' | 'removeEventListener'>
  methods: Methods
  /** Методы, доступные сейчас. */
  caps(): MethodName[]
  /** Данные init без версии и возможностей. Ждёт, пока кабинет откроется. */
  init(): Promise<Omit<Init, 'v' | 'caps'>>
  /** Отказ моста кодом E7xxx с текстом на языке абонента. */
  fail(code: string): BridgeError
  /** Отказ метода в ответ дизайну: код ядра как есть. */
  error(e: unknown): BridgeError
  onFallback(reason: FallbackReason): void
  /** init ушёл: дальше события доходят до дизайна. */
  onInit?(): void
  /** Журнал моста: detail это версия SDK у hello, код у error, имя метода у request. */
  onLog?(kind: LogKind, detail: string, more?: LogMore): void
  now?: () => number
  timer?: { set(fn: () => void, ms: number): unknown; clear(h: unknown): void }
  /** Сколько ждать hello и ready после init, мс. */
  timeoutMs?: number
}

export interface Host {
  /** Событие дизайну. До рукопожатия и init никуда не уходит. */
  emit<E extends EventName>(ev: E, d: EventData[E]): void
  /** Фрейм не загрузился. */
  failed(): void
  stop(): void
}

export const HELLO_TIMEOUT = 15_000

/** Почему откат на «Карту»: нет hello, фрейм не загрузился, нет ready после init. */
export type FallbackReason = 'timeout' | 'load' | 'ready' | 'version'

type Port = { postMessage(m: unknown): void; close(): void; onmessage: ((e: MessageEvent) => void) | null }
type FrameWindow = { postMessage(m: unknown, target: string, transfer: Transferable[]): void }

export function createHost(o: HostOptions): Host {
  const now = o.now ?? (() => Date.now())
  const timer = o.timer ?? { set: (fn, ms) => setTimeout(fn, ms), clear: (h) => clearTimeout(h as ReturnType<typeof setTimeout>) }
  const log = (kind: LogKind, detail: string, more?: LogMore) => (more ? o.onLog?.(kind, detail, more) : o.onLog?.(kind, detail))
  const shakes = windowed(HANDSHAKES.max, HANDSHAKES.windowMs, now)
  let port: Port | null = null
  let live = false // init ушёл по текущему порту
  let greeted = false
  let done = false
  let rate = bucket(RATE.perSecond, RATE.burst, now)
  let pending = new Set<number>()
  let money = false
  let ready = false
  let readyDeadline: unknown = null

  const wait = o.timeoutMs ?? HELLO_TIMEOUT
  const deadline = timer.set(() => fallback('timeout'), wait)

  function fallback(reason: FallbackReason) {
    if (done || ready || (greeted && reason !== 'ready')) return
    stop()
    o.onFallback(reason)
  }

  function stop() {
    done = true
    timer.clear(deadline)
    if (readyDeadline !== null) timer.clear(readyDeadline)
    o.win.removeEventListener('message', onWindow)
    port?.close()
    port = null
  }

  function onWindow(e: MessageEvent) {
    if (done || e.source !== o.frame.contentWindow || e.source === null || e.origin !== o.origin) return
    const hello = parseHello(e.data)
    if (!hello) return
    if (!shakes.take()) return log('error', 'E7008')
    const frame = e.source as unknown as FrameWindow
    if (!hello.v.includes(VERSION)) {
      // Чужая версия: понятный отказ, SDK отдаёт его дизайну сразу. Такой дизайн не заработает, абонент сразу
      // видит «Карту», а не ждёт таймаута.
      log('error', 'E7006')
      const refuse: Refuse = { wd: 'refuse', v: VERSION, e: o.fail('E7006') }
      frame.postMessage(refuse, target(), [])
      return fallback('version')
    }
    accept(frame, hello.sdk ?? '')
  }

  /** Куда писать фрейму: архиву в песочнице с непрозрачным источником только '*', своему хостингу ровно его источник. */
  function target() {
    return o.origin === 'null' ? '*' : o.origin
  }

  function accept(frame: FrameWindow, sdk: string) {
    greeted = true
    timer.clear(deadline)
    port?.close()
    const ch = new MessageChannel()
    const mine = ch.port1 as unknown as Port
    port = mine
    live = false
    rate = bucket(RATE.perSecond, RATE.burst, now)
    pending = new Set()
    money = false
    mine.onmessage = (ev) => onPort(mine, ev.data)
    frame.postMessage({ wd: 'welcome', v: VERSION }, target(), [ch.port2])
    log('hello', sdk)
    void o.init().then((d) => {
      if (port !== mine) return
      mine.postMessage({ ev: 'init', d: { v: VERSION, caps: o.caps(), ...d } })
      live = true
      // Отсчёт ready от первого init: SDK отдаёт wd дизайну только после init, а init ждёт входа абонента.
      if (!ready && readyDeadline === null) readyDeadline = timer.set(() => fallback('ready'), wait)
      o.onInit?.()
    })
  }

  function reply(p: Port, id: number, r: { ok: true; r: unknown } | { ok: false; e: BridgeError }) {
    if (port === p) p.postMessage({ id, ...r })
  }

  function refuse(p: Port, id: number, code: string, m?: MethodName) {
    const e = o.fail(code)
    log('error', code, { m, text: e.text })
    reply(p, id, { ok: false, e })
  }

  function onPort(p: Port, raw: unknown) {
    if (port !== p) return
    const parsed = parseMessage(raw)
    if (!parsed.ok) {
      if (parsed.id === null) return log('error', parsed.code)
      return refuse(p, parsed.id, parsed.code)
    }
    const { id, m } = parsed.req
    if (!rate.take() || pending.size >= MAX_PENDING) return refuse(p, id, 'E7008', m)
    if (pending.has(id)) return refuse(p, id, 'E7002', m)
    const call = o.methods[m]
    if (!call || !o.caps().includes(m)) return refuse(p, id, 'E7001', m)
    const isMoney = (SHEET as readonly string[]).includes(m)
    if (isMoney && money) return refuse(p, id, 'E7003', m)
    if (m !== 'ready') log('request', m)
    pending.add(id)
    if (isMoney) money = true
    const finish = () => {
      if (port !== p) return
      pending.delete(id)
      if (isMoney) money = false
    }
    call((parsed.req.p ?? {}) as never).then(
      (r) => {
        finish()
        if (m === 'ready' && !ready) {
          ready = true
          if (readyDeadline !== null) timer.clear(readyDeadline)
          log('ready', '')
        }
        reply(p, id, { ok: true, r: r ?? null })
      },
      (e: unknown) => {
        finish()
        const err = o.error(e)
        log('error', err.code, { m, text: err.text })
        reply(p, id, { ok: false, e: err })
      },
    )
  }

  o.win.addEventListener('message', onWindow)

  return {
    emit(ev, d) {
      if (port && live) port.postMessage({ ev, d })
    },
    failed: () => fallback('load'),
    stop,
  }
}
