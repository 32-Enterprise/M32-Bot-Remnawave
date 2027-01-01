// Типы моста wd версии 1 без кода: их берут хост (protocol.ts, host.ts) и SDK своего дизайна (web/sdk), из них
// собирается worker-design.d.ts для разработчика дизайна. Поля в ответах и событиях только добавляются.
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

export type HapticKind = 'light' | 'success' | 'error' | 'warning'

/** Параметры методов. Метод без параметров: p нет или пустой объект. */
export interface MethodParams {
  me: void
  /** Тарифы себе: продаваемые и тариф своей подписки, даже скрытый. gift: только продаваемые, из них выбирают подарок. */
  tariffs: { gift?: boolean }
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
  /** Заявка на вывод денег за друзей: сумма в копейках и реквизиты до 200 знаков. */
  withdraw: { amount: number; details: string }
  withdrawCancel: { id: number }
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
  /** Ошибка JS страницы: текст и стек. SDK шлёт её сам по window error и unhandledrejection. */
  reportError: { message: string; stack?: string }
  'storage.get': { key: string }
  'storage.set': { key: string; value: string | null }
}

export type MethodName = keyof MethodParams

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
  withdraw: RefResponse
  withdrawCancel: RefResponse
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
  reportError: null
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
  /** Пробному нужна подписка на канал: ссылка на канал, её можно открыть через openLink. */
  channel?: { url: string }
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

/** Отказ на hello: кабинет не знает ни одной версии из hello, ошибка E7006. Порта нет. */
export interface Refuse {
  wd: 'refuse'
  /** Версия протокола, которую знает кабинет. */
  v: number
  e: BridgeError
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
