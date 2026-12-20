// Пример для разработки дизайна: SDK открыт сам по себе, в верхнем окне. Данные из того же набора, что превью вида
// в админке (app/sample.ts), живут в памяти, сервера нет. Ответы идут по такому же каналу, как у кабинета, и с той же
// проверкой параметров, поэтому дизайн, который работает на примере, работает и в кабинете. Плашка внизу страницы
// переключает состояние подписки и тему.
import { BRIDGE_KEYS, httpsUrl, METHODS, parseMessage } from '../src/app/design/protocol'
import type { BridgeError, EventData, EventName, Init, MethodName, MethodParams, PayResult, Scheme } from '../src/app/design/wire'
import type { HomeKind } from '../src/app/model/home'
import { sampleData, type SampleData } from '../src/app/sample'
import type { PaletteView } from '../src/lib/types.gen'
import { SDK_TEXTS } from './texts'

/** Палитра примера: forest, та же, что у кабинета без своей палитры. */
export const SAMPLE_PALETTE: PaletteView = {
  name: 'forest',
  light: { bg: '#f6f5f1', surface: '#ffffff', surface2: '#efede7', text: '#1a1a17', hint: '#63615a', line: '#e5e2da', accent: '#1f6f5c', accent_text: '#ffffff', link: '#1f6f5c', danger: '#b3382c', ok: '#2a792d', warn: '#8f5c12' },
  dark: { bg: '#0e0f11', surface: '#16171a', surface2: '#1d1f23', text: '#ecebe7', hint: '#a3a29c', line: '#2a2c31', accent: '#5fd1a7', accent_text: '#0b1f17', link: '#5fd1a7', danger: '#ff8a7a', ok: '#7ad373', warn: '#e0a85a' },
}

export const SAMPLE_STATES: { kind: HomeKind; label: string }[] = [
  { kind: 'active', label: 'Активна' },
  { kind: 'ending', label: 'Кончается' },
  { kind: 'expired', label: 'Кончилась' },
  { kind: 'none', label: 'Нет подписки' },
]

const DAY = 86_400_000
/** Методов Telegram в браузере нет, как и в кабинете вне Telegram. */
const NO_TG: MethodName[] = ['haptic', 'close']

export interface Sample {
  port: MessagePort
  init: Init
  /** Переключить состояние подписки или тему: дизайн получает события me и theme. */
  set(p: { state?: HomeKind; scheme?: Scheme }): void
  readonly state: HomeKind
  readonly scheme: Scheme
}

/** Отказ примера кодом и текстом Worker по умолчанию: код моста берёт свой ключ err.bridge_*. */
class Fail extends Error {
  readonly e: BridgeError
  constructor(code: string, key = BRIDGE_KEYS[code] ?? '') {
    super(code)
    this.e = { code, text: SDK_TEXTS.ru[key] ?? key }
  }
}

export function sampleHost(win: Window, withPlate = true): Sample {
  let kind: HomeKind = 'active'
  let scheme: Scheme = win.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  const fresh = (): SampleData => sampleData({ style: 'custom', palette: SAMPLE_PALETTE, appName: 'Пример', state: kind, lang: 'ru' })
  let data = fresh()
  const store = new Map<string, string>()
  const ch = new MessageChannel()
  const host = ch.port1
  const emit = <E extends EventName>(ev: E, d: EventData[E]) => host.postMessage({ ev, d })

  function become(k: HomeKind) {
    const balance = data.me.balance
    kind = k
    data = fresh()
    data.me.balance = balance
    emit('me', data.me)
  }

  function pay(action: PayResult['action'], p: { tariff_id?: number; days?: number; amount?: number }): PayResult {
    if (action === 'topup') {
      data.me.balance += p.amount ?? 0
      emit('me', data.me)
    } else if (action !== 'giftBuy') become('active')
    const r: PayResult = { action, status: 'paid' }
    if (action === 'giftBuy') r.gift = { code: 'SAMPLE', link: 'https://t.me/example_bot?start=gift_SAMPLE', expires_at: new Date(Date.now() + 30 * DAY).toISOString(), replayed: false }
    emit('pay', r)
    return r
  }

  async function answer<M extends MethodName>(m: M, p: MethodParams[M]): Promise<unknown> {
    // Параметры уже проверены по схеме метода (parseMessage): каждый метод читает только свои поля.
    const q = p as unknown as { tariff_id: number; days: number; amount: number; on: boolean; hwid: string; name: string; text: string; url: string; key: string; value: string | null }
    switch (m) {
      case 'me':
      case 'trial':
        if (m === 'trial') become('active')
        return data.me
      case 'tariffs':
        return data.tariffs
      case 'quote': {
        const period = data.tariffs.tariffs.find((t) => t.id === q.tariff_id)?.periods.find((x) => x.days === q.days)
        if (!period) throw new Fail('E1001', 'err.not_found')
        return { price: period.price, balance: data.me.balance, missing: Math.max(period.price - data.me.balance, 0), queued: false, starts_at: null }
      }
      case 'devices':
      case 'connect':
      case 'history':
      case 'ref':
        return data[m as 'devices' | 'connect' | 'history' | 'ref']
      case 'gifts':
        return { gifts: [] }
      case 'buy':
      case 'topup':
      case 'trialPaid':
      case 'giftBuy':
        return pay(m, q)
      case 'autorenew':
        if (data.me.sub) {
          // Как на сервере: автопродление с баланса спишет в конце срока, у кончившейся подписки продления нет.
          const s = data.me.sub
          s.auto_renew = q.on
          s.renew_at = q.on && s.state !== 'expired' ? s.expires_at : null
        }
        emit('me', data.me)
        return data.me
      case 'deviceDelete':
        data.devices.devices = data.devices.devices.filter((d) => d.hwid !== q.hwid)
        return data.devices
      case 'deviceRename':
        for (const d of data.devices.devices) if (d.hwid === q.hwid) d.name = q.name
        return data.devices
      case 'devicesReset':
        data.devices.devices = []
        return data.devices
      case 'promo':
        throw new Fail('E5001', 'err.promo_not_found')
      case 'giftShow':
      case 'giftCancel':
      case 'giftClaim':
      case 'withdraw':
      case 'withdrawCancel':
        throw new Fail('E7007')
      case 'openLink':
        if (!httpsUrl(q.url)) throw new Fail('E7002')
        win.open(q.url, '_blank', 'noopener,noreferrer')
        return null
      case 'copy':
        return win.navigator.clipboard?.writeText(q.text).then(
          () => true,
          () => false,
        ) ?? false
      case 'alert':
        win.alert?.(q.text)
        return null
      case 'confirm':
        return win.confirm ? win.confirm(q.text) : true
      case 'storage.get':
        return store.get(q.key) ?? null
      case 'storage.set':
        if (q.value === null) store.delete(q.key)
        else if (store.size >= 50 && !store.has(q.key)) throw new Fail('E7002')
        else store.set(q.key, q.value)
        return null
      default:
        return null // ready, ui, openApp, openSupport, openBot, share, reportError: в примере ничего не делают
    }
  }

  host.onmessage = (e: MessageEvent) => {
    const parsed = parseMessage(e.data)
    if (!parsed.ok) {
      if (parsed.id !== null) host.postMessage({ id: parsed.id, ok: false, e: new Fail(parsed.code).e })
      return
    }
    const { id, m } = parsed.req
    if (NO_TG.includes(m)) return host.postMessage({ id, ok: false, e: new Fail('E7001').e })
    answer(m, (parsed.req.p ?? {}) as never).then(
      (r) => host.postMessage({ id, ok: true, r: r ?? null }),
      (err: unknown) => host.postMessage({ id, ok: false, e: (err instanceof Fail ? err : new Fail('E7009')).e }),
    )
  }

  const init: Init = {
    v: 1,
    caps: (Object.keys(METHODS) as MethodName[]).filter((m) => !NO_TG.includes(m)),
    mode: 'sample',
    platform: 'web',
    tg: { in: false, version: '' },
    lang: 'ru',
    scheme,
    palette: SAMPLE_PALETTE,
    texts: { ...SDK_TEXTS.ru },
    insets: { top: 0, right: 0, bottom: 0, left: 0 },
    viewport: { width: win.innerWidth, height: win.innerHeight },
    me: data.me,
  }
  const sample: Sample = {
    port: ch.port2,
    init,
    set(p) {
      if (p.state && p.state !== kind) become(p.state)
      if (p.scheme && p.scheme !== scheme) {
        scheme = p.scheme
        emit('theme', { scheme, palette: SAMPLE_PALETTE })
      }
    },
    get state() {
      return kind
    },
    get scheme() {
      return scheme
    },
  }
  if (withPlate) plate(win, sample)
  return sample
}

const PLATE_CSS = `
:host { all: initial; position: fixed; left: 12px; right: 12px; bottom: 12px; z-index: 2147483647; display: flex;
  justify-content: center; pointer-events: none; font: 13px/1.2 system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif; }
.bar { display: flex; flex-wrap: wrap; justify-content: center; align-items: center; gap: 4px; padding: 6px;
  border-radius: 10px; background: rgb(0 0 0 / 0.82); color: #fff; pointer-events: auto; }
.name { padding: 0 6px; opacity: 0.7; }
button { min-height: 28px; padding: 0 10px; border: 0; border-radius: 6px; background: transparent; color: inherit;
  font: inherit; cursor: pointer; }
button[aria-pressed='true'] { background: #fff; color: #000; }
button:focus-visible { outline: 2px solid #fff; outline-offset: 1px; }
.sep { width: 1px; height: 18px; margin: 0 2px; background: rgb(255 255 255 / 0.3); }`

/** Плашка примера: состояние подписки и тема. В shadow DOM, чтобы стили дизайна и плашки не мешали друг другу. */
function plate(win: Window, s: Sample) {
  const doc = win.document
  const mount = () => {
    const el = doc.createElement('worker-design-sample')
    const shadow = el.attachShadow({ mode: 'open' })
    const style = doc.createElement('style')
    style.textContent = PLATE_CSS
    const bar = doc.createElement('div')
    bar.className = 'bar'
    bar.setAttribute('role', 'toolbar')
    bar.setAttribute('aria-label', 'Пример Worker')
    const name = doc.createElement('span')
    name.className = 'name'
    name.textContent = 'Пример'
    bar.append(name)
    const buttons: { b: HTMLButtonElement; on: () => boolean }[] = []
    const add = (label: string, on: () => boolean, act: () => void) => {
      const b = doc.createElement('button')
      b.type = 'button'
      b.textContent = label
      b.onclick = () => {
        act()
        for (const x of buttons) x.b.setAttribute('aria-pressed', String(x.on()))
      }
      b.setAttribute('aria-pressed', String(on()))
      buttons.push({ b, on })
      bar.append(b)
    }
    for (const st of SAMPLE_STATES) add(st.label, () => s.state === st.kind, () => s.set({ state: st.kind }))
    const sep = doc.createElement('span')
    sep.className = 'sep'
    bar.append(sep)
    add('Светлая', () => s.scheme === 'light', () => s.set({ scheme: 'light' }))
    add('Тёмная', () => s.scheme === 'dark', () => s.set({ scheme: 'dark' }))
    shadow.append(style, bar)
    doc.body.append(el)
  }
  if (doc.body) mount()
  else doc.addEventListener('DOMContentLoaded', mount, { once: true })
}
