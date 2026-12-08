// Мост wd между страницей кабинета и своим дизайном во фрейме, версия 1. Типы и проверку формы берут и хост
// (app/design/host.ts), и SDK (web/sdk): расхождения нет. Рукопожатие hello и welcome идёт через postMessage окна,
// дальше только по своему MessagePort: запрос {id, m, p}, ответ {id, ok, r} или {id, ok: false, e}, событие {ev, d}.
// Поля в ответах и событиях только добавляются; удаление поля это версия 2.
import type {
  ConnectResponse,
  DevicesResponse,
  GiftBuyResponse,
  GiftCancelResponse,
  GiftClaimResponse,
  GiftsResponse,
  HistoryResponse,
  MeResponse,
  PaletteView,
  PromoResponse,
  QuoteResponse,
  RefResponse,
  TariffsResponse,
} from '../../lib/types.gen'
import { isPlain, isRecord, onlyKeys } from './plain'

export const VERSION = 1

/** Номер запроса: целое от 1 до 2^31 - 1, своё у каждого ждущего запроса. */
export const MAX_ID = 2 ** 31 - 1

type Opt = { opt?: boolean }
export type Field =
  | ({ t: 'int'; min: number; max: number } & Opt)
  | ({ t: 'str'; min: number; max: number; re?: RegExp } & Opt)
  | ({ t: 'nstr'; max: number } & Opt)
  | ({ t: 'bool' } & Opt)
  | ({ t: 'enum'; of: readonly string[] } & Opt)
  | ({ t: 'obj'; of: Schema; nullable?: boolean } & Opt)
export type Schema = Readonly<Record<string, Field>>

const int = (min: number, max: number, opt = false): Field => ({ t: 'int', min, max, opt })
const str = (min: number, max: number, opt = false, re?: RegExp): Field => ({ t: 'str', min, max, opt, re })
const bool: Field = { t: 'bool', opt: true }
const ID = int(1, MAX_ID)
const TARIFF = { tariff_id: ID, days: int(1, 3660) }
const KEY = str(1, 64, false, /^[A-Za-z0-9._-]+$/)

export type HapticKind = 'light' | 'success' | 'error' | 'warning'

/** Параметры методов. Метод без параметров: p нет или пустой объект. */
export interface MethodParams {
  me: void
  tariffs: void
  quote: { tariff_id: number; days: number }
  devices: void
  connect: void
  history: void
  ref: void
  gifts: void
  trial: void
  trialPaid: { tariff_id: number; days: number }
  buy: { tariff_id: number; days: number }
  topup: { amount: number; gateway?: string }
  promo: { code: string }
  autorenew: { on: boolean }
  deviceDelete: { hwid: string }
  deviceRename: { hwid: string; name: string }
  devicesReset: void
  giftBuy: { tariff_id: number; days: number }
  giftShow: { id: number }
  giftCancel: { id: number }
  giftClaim: { code: string }
  ready: void
  ui: { back?: boolean; swipeClose?: boolean; main?: { text: string; active?: boolean; progress?: boolean } | null }
  haptic: { kind: HapticKind }
  openLink: { url: string }
  openApp: { id: string }
  openSupport: void
  openBot: void
  share: { kind: 'ref' | 'gift'; id?: number }
  copy: { text: string }
  alert: { text: string }
  confirm: { text: string }
  close: void
  'storage.get': { key: string }
  'storage.set': { key: string; value: string | null }
}

export type MethodName = keyof MethodParams

/** Схема каждого метода. Сервер всё равно проверяет заново: схема отсекает мусор до модели. */
export const METHODS = {
  me: {},
  tariffs: {},
  quote: TARIFF,
  devices: {},
  connect: {},
  history: {},
  ref: {},
  gifts: {},
  trial: {},
  trialPaid: TARIFF,
  buy: TARIFF,
  topup: { amount: int(1, 100_000_000), gateway: str(1, 32, true) },
  promo: { code: str(1, 64) },
  autorenew: { on: { t: 'bool' } },
  deviceDelete: { hwid: str(1, 128) },
  deviceRename: { hwid: str(1, 128), name: str(0, 64) },
  devicesReset: {},
  giftBuy: TARIFF,
  giftShow: { id: ID },
  giftCancel: { id: ID },
  giftClaim: { code: str(1, 200) },
  ready: {},
  ui: { back: bool, swipeClose: bool, main: { t: 'obj', opt: true, nullable: true, of: { text: str(1, 64), active: bool, progress: bool } } },
  haptic: { kind: { t: 'enum', of: ['light', 'success', 'error', 'warning'] } },
  openLink: { url: str(1, 2048) },
  openApp: { id: str(1, 64) },
  openSupport: {},
  openBot: {},
  share: { kind: { t: 'enum', of: ['ref', 'gift'] }, id: int(1, MAX_ID, true) },
  copy: { text: str(1, 2048) },
  alert: { text: str(1, 256) },
  confirm: { text: str(1, 256) },
  close: {},
  'storage.get': { key: KEY },
  'storage.set': { key: KEY, value: { t: 'nstr', max: 2048 } },
} as const satisfies Record<MethodName, Schema>

/** Чтение: данные из кэша кабинета. */
export const READS = ['me', 'tariffs', 'quote', 'devices', 'connect', 'history', 'ref', 'gifts'] as const satisfies readonly MethodName[]
/** Деньги: лист Worker с ценой от сервера, одно действие за раз. */
export const MONEY = ['buy', 'topup', 'trialPaid', 'giftBuy'] as const satisfies readonly MethodName[]

/** Итог денежного действия: ответ на buy, topup, trialPaid, giftBuy и событие pay. */
export interface PayResult {
  action: 'buy' | 'topup' | 'trialPaid' | 'giftBuy'
  /** paid: деньги списаны или пришли; pending: открыта касса, итог придёт событием pay; failed: платёж не прошёл. */
  status: 'paid' | 'pending' | 'failed'
  payment_id?: number
  /** Купленный подарок: ссылка и код для друга. */
  gift?: GiftBuyResponse
}

/** Ответы методов. */
export interface MethodResults {
  me: MeResponse
  tariffs: TariffsResponse
  quote: QuoteResponse
  devices: DevicesResponse
  connect: ConnectResponse
  history: HistoryResponse
  ref: RefResponse
  gifts: GiftsResponse
  trial: MeResponse
  trialPaid: PayResult
  buy: PayResult
  topup: PayResult
  promo: PromoResponse
  autorenew: MeResponse
  deviceDelete: DevicesResponse
  deviceRename: DevicesResponse
  devicesReset: DevicesResponse
  giftBuy: PayResult
  giftShow: GiftBuyResponse
  giftCancel: GiftCancelResponse
  giftClaim: GiftClaimResponse
  ready: null
  ui: null
  haptic: null
  openLink: null
  openApp: null
  openSupport: null
  openBot: null
  share: null
  copy: boolean
  alert: null
  confirm: boolean
  close: null
  'storage.get': string | null
  'storage.set': null
}

export interface Insets {
  top: number
  right: number
  bottom: number
  left: number
}

export interface Viewport {
  width: number
  height: number
}

export type Scheme = 'light' | 'dark'

/** Первое событие по порту: всё, что дизайну нужно для первой отрисовки. */
export interface Init {
  v: number
  /** Методы, которые есть здесь и сейчас: выключенный раздел, нет Telegram. */
  caps: MethodName[]
  /** live: абонент; preview: пример в админке; sample: SDK открыт сам по себе. */
  mode: 'live' | 'preview' | 'sample'
  platform: string
  tg: { in: boolean; version: string }
  lang: string
  scheme: Scheme
  palette: PaletteView
  texts: Record<string, string>
  insets: Insets
  viewport: Viewport
  me: MeResponse
}

/** Данные событий. */
export interface EventData {
  init: Init
  me: MeResponse
  theme: { scheme: Scheme; palette: PaletteView }
  insets: Insets
  viewport: Viewport
  /** Нажата «Назад» Telegram (её показывает ui({back: true})). */
  back: null
  /** Нажата главная кнопка Telegram (ui({main})). */
  main: null
  pay: PayResult
  /** Экран Worker закрыл дизайн (вход, техработы, оферта, оплата) или открыл снова. */
  visible: { visible: boolean }
  texts: { lang: string; texts: Record<string, string> }
}

export type EventName = keyof EventData

/** Ошибка ответа: код ядра или моста и текст на языке абонента. */
export interface BridgeError {
  code: string
  text: string
  /** Не хватает денег: цена, баланс и недостача в копейках. */
  money?: { price: number; balance: number; missing: number }
}

export interface Hello {
  wd: 'hello'
  /** Версии протокола, которые знает дизайн. */
  v: number[]
  sdk?: string
}

export interface Welcome {
  wd: 'welcome'
  v: number
}

export interface Request<M extends MethodName = MethodName> {
  id: number
  m: M
  p?: Record<string, unknown>
}

export type Response = { id: number; ok: true; r: unknown } | { id: number; ok: false; e: BridgeError }

export interface Event<E extends EventName = EventName> {
  ev: E
  d: EventData[E]
}

/** Разбор входящего запроса: принят или код отказа с номером запроса, если номер читается. */
export type Parsed = { ok: true; req: Request } | { ok: false; id: number | null; code: 'E7001' | 'E7002' }

const isId = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v >= 1 && v <= MAX_ID

/** hello дизайна из postMessage окна. Не по форме: null. */
export function parseHello(raw: unknown): Hello | null {
  if (!isPlain(raw) || !isRecord(raw) || !onlyKeys(raw, ['wd', 'v', 'sdk']) || raw.wd !== 'hello') return null
  const { v, sdk } = raw
  if (!Array.isArray(v) || v.length < 1 || v.length > 8 || !v.every((x) => Number.isInteger(x) && x >= 1 && x <= 1000)) return null
  if (sdk !== undefined && (typeof sdk !== 'string' || sdk.length > 32)) return null
  return sdk === undefined ? { wd: 'hello', v: v as number[] } : { wd: 'hello', v: v as number[], sdk }
}

/** Запрос дизайна по порту. Не бросает: всё не по форме отклоняется кодом. */
export function parseMessage(raw: unknown): Parsed {
  if (!isPlain(raw) || !isRecord(raw)) return { ok: false, id: null, code: 'E7002' }
  const id = isId(raw.id) ? raw.id : null
  if (id === null || !onlyKeys(raw, ['id', 'm', 'p'])) return { ok: false, id: null, code: 'E7002' }
  const m = raw.m
  if (typeof m !== 'string' || !Object.hasOwn(METHODS, m)) return { ok: false, id, code: 'E7001' }
  const name = m as MethodName
  if (raw.p !== undefined && !fits(raw.p, METHODS[name])) return { ok: false, id, code: 'E7002' }
  if (raw.p === undefined && !fits({}, METHODS[name])) return { ok: false, id, code: 'E7002' }
  return { ok: true, req: raw.p === undefined ? { id, m: name } : { id, m: name, p: raw.p as Record<string, unknown> } }
}

/** Объект по схеме: все обязательные поля на месте, лишних нет. */
export function fits(v: unknown, schema: Schema): boolean {
  if (!isRecord(v) || !onlyKeys(v, Object.keys(schema))) return false
  return Object.entries(schema).every(([k, f]) => (v[k] === undefined ? !!f.opt && !Object.hasOwn(v, k) : field(v[k], f)))
}

function field(v: unknown, f: Field): boolean {
  switch (f.t) {
    case 'int':
      return typeof v === 'number' && Number.isInteger(v) && v >= f.min && v <= f.max
    case 'str':
      return typeof v === 'string' && v.length >= f.min && v.length <= f.max && (!f.re || f.re.test(v))
    case 'nstr':
      return v === null || (typeof v === 'string' && v.length <= f.max)
    case 'bool':
      return typeof v === 'boolean'
    case 'enum':
      return typeof v === 'string' && f.of.includes(v)
    case 'obj':
      return (v === null && !!f.nullable) || fits(v, f.of)
  }
}
