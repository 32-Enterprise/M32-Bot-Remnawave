// Мост wd между страницей кабинета и своим дизайном во фрейме, версия 1. Типы и проверку формы берут и хост
// (app/design/host.ts), и SDK (web/sdk): расхождения нет. Рукопожатие hello и welcome идёт через postMessage окна,
// дальше только по своему MessagePort: запрос {id, m, p}, ответ {id, ok, r} или {id, ok: false, e}, событие {ev, d}.
// Поля в ответах и событиях только добавляются; удаление поля это версия 2.
import { isPlain, isRecord, onlyKeys } from './plain'
import type { Hello, MethodName, Request } from './wire'

export type { HapticKind, MethodParams, MethodName, PayResult, MethodResults, Insets, Viewport, Scheme, Init, EventData, EventName, BridgeError, Hello, Welcome, Refuse, Request, Response, Event } from './wire'

export const VERSION = 1

/** Ключ текста у кода моста: тексты err.bridge_* те же, что в ядре (core/errors_design.go). */
export const BRIDGE_KEYS: Record<string, string> = {
  E7001: 'err.bridge_no_method',
  E7002: 'err.bridge_bad_params',
  E7003: 'err.bridge_busy',
  E7004: 'err.bridge_unavailable',
  E7005: 'err.bridge_cancelled',
  E7006: 'err.bridge_version',
  E7007: 'err.bridge_preview',
  E7008: 'err.bridge_rate',
  E7009: 'err.bridge_offline',
  E7010: 'err.bridge_no_host',
}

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
// Срок любой, какой есть у тарифа: предел срока держит ядро при сохранении тарифа.
const TARIFF = { tariff_id: ID, days: int(1, MAX_ID) }
const KEY = str(1, 64, false, /^[A-Za-z0-9._-]+$/)

/** Схема каждого метода. Сервер всё равно проверяет заново: схема отсекает мусор до модели. */
export const METHODS = {
  me: {},
  tariffs: { gift: bool },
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
  withdraw: { amount: int(1, 1_000_000_000), details: str(1, 200) },
  withdrawCancel: { id: ID },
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
  reportError: { message: str(1, 1024), stack: str(1, 2048, true) },
  'storage.get': { key: KEY },
  'storage.set': { key: KEY, value: { t: 'nstr', max: 2048 } },
} as const satisfies Record<MethodName, Schema>

/** Чтение: данные из кэша кабинета. */
export const READS = ['me', 'tariffs', 'quote', 'devices', 'connect', 'history', 'ref', 'gifts'] as const satisfies readonly MethodName[]
/** Деньги: лист Worker с ценой от сервера, одно действие за раз. */
export const MONEY = ['buy', 'topup', 'trialPaid', 'giftBuy'] as const satisfies readonly MethodName[]
/** Лист Worker: деньги и заявка на вывод. Без листа этих методов нет, одновременно идёт одно. */
export const SHEET = [...MONEY, 'withdraw'] as const satisfies readonly MethodName[]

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

/** Адрес для openLink: только https с хостом и без логина в адресе. */
export function httpsUrl(s: string): boolean {
  try {
    const u = new URL(s)
    return u.protocol === 'https:' && u.hostname !== '' && !u.username && !u.password
  } catch {
    return false
  }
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
