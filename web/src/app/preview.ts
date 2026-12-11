// Кабинет на примере: контекст для макета вида в админке. Абонент, тарифы, устройства, ссылка, история и друзья
// выдуманы и лежат в памяти, данных настоящих абонентов здесь нет. Запросов нет ни одного: чтение отдаёт пример,
// действие, что у абонента идёт на сервер, не завершается, и экран остаётся как был. Роутер стоит на месте, ссылки,
// копирование и выход ничего не делают.
import { readable, writable, type Readable } from 'svelte/store'
import type { Api } from '../lib/api'
import { TEXTS } from '../lib/context'
import type { Router } from '../lib/router'
import type { Translate } from '../lib/texts'
import type {
  ConnectResponse,
  DevicesResponse,
  HistoryResponse,
  MeResponse,
  PaletteView,
  RefResponse,
  SubView,
  TariffsResponse,
} from '../lib/types.gen'
import type { Loader, View } from '../lib/view'
import { APP, type AppCtx } from './context'
import { endpoints } from './endpoints'
import type { HomeKind } from './model/home'
import type { Session } from './session'
import type { StyleName } from './styles/names'

const DAY = 86_400_000
const GB = 1024 ** 3
const FEATURES = ['app', 'balance', 'devices', 'gifts', 'lang', 'promo', 'referrals', 'support', 'trial']

export interface PreviewOptions {
  /** Вид, в котором рисуется пример. */
  style: StyleName
  /** Тексты кабинета. */
  t: Readable<Translate>
  /** Палитра бренда. */
  palette: PaletteView
  /** Название кабинета в герое. */
  appName?: string
  /** Какую главную показать: подписка идёт, скоро кончится, кончилась, нет подписки. */
  state?: HomeKind
  lang?: string
  now?: Date
}

/** Подписка абонента-примера в нужном состоянии. */
function sampleSub(state: HomeKind, now: number): SubView | null {
  if (state === 'none') return null
  const days = state === 'active' ? 18 : state === 'ending' ? 3 : 0
  return {
    state: state === 'expired' ? 'expired' : 'active',
    trial: false,
    imported: false,
    tariff_id: 1,
    tariff: 'Стандарт',
    expires_at: new Date(state === 'expired' ? now - 2 * DAY : now + days * DAY).toISOString(),
    days_left: days,
    ending: state === 'ending',
    grace_until: null,
    auto_renew: false,
    traffic_bytes: 100 * GB,
    devices: 3,
    extra_traffic_bytes: 0,
    extra_devices: 0,
    next: null,
  }
}

/** Ответы для чтения на примере. */
export interface PreviewData {
  me: MeResponse
  tariffs: TariffsResponse
  devices: DevicesResponse
  connect: ConnectResponse
  history: HistoryResponse
  ref: RefResponse
}

/** Движения баланса примера: покупка с пополнением и бонус за друга. Без подписки истории нет. */
function sampleHistory(state: HomeKind, now: number): HistoryResponse {
  if (state === 'none') return { items: [] }
  const at = (days: number) => new Date(now - days * DAY).toISOString()
  return {
    items: [
      { amount: -25_000, reason: 'buy', created_at: at(12) },
      { amount: 30_000, reason: 'topup', created_at: at(12.01) },
      { amount: 5_000, reason: 'referral', created_at: at(20) },
    ],
  }
}

/** Ответы для чтения на примере: главная, тарифы, устройства, ссылка подписки, история и друзья. */
export function previewData(o: PreviewOptions): PreviewData {
  const now = (o.now ?? new Date()).getTime()
  const state = o.state ?? 'active'
  const me: MeResponse = {
    lang: o.lang ?? 'ru',
    username: 'user',
    balance: 45_000,
    maintenance: false,
    features: FEATURES,
    trial_available: state === 'none',
    sub: sampleSub(state, now),
    gateways: [],
    topup_presets: [10_000, 25_000, 50_000],
    addons: { traffic: [], device_price: 0 },
    bot_link: 'https://t.me/example_bot',
    links: [],
    email: '',
    has_telegram: true,
    email_on: false,
    notify_mail: false,
    telegram_name: 'user',
    unlink_until: null,
    mail_off: false,
    palette: o.palette,
    fullscreen: false,
    style: o.style,
    app_name: o.appName ?? '',
    legal: null,
    recurring: { enabled: false, gateways: [], consent: null, pending: null },
    paid_trial: null,
    ext: [],
  }
  const seen = (hwid: string, platform: string, name: string, days: number) => ({
    hwid,
    platform,
    model: '',
    created_at: new Date(now - 40 * DAY).toISOString(),
    name,
    app: '',
    seen_days: days,
  })
  return {
    me,
    tariffs: {
      tariffs: [
        { id: 1, name: 'Стандарт', traffic_bytes: 100 * GB, devices: 3, periods: [{ days: 30, price: 25_000, per_month: 25_000, saving: 0 }, { days: 90, price: 67_500, per_month: 22_500, saving: 10 }, { days: 365, price: 240_000, per_month: 19_700, saving: 21 }] },
        { id: 2, name: 'Семья', traffic_bytes: 0, devices: 6, periods: [{ days: 30, price: 39_000, per_month: 39_000, saving: 0 }, { days: 365, price: 374_400, per_month: 30_800, saving: 21 }] },
      ],
    },
    devices: { devices: [seen('sample-1', 'android', 'Телефон', 0), seen('sample-2', 'windows', 'Ноутбук', 2)] },
    connect: { sub_url: 'https://sub.example.com/sample', apps: [] },
    history: sampleHistory(state, now),
    ref: { link: 'https://t.me/example_bot?start=sample', invited: 3, bought: 1, earned: 5_000, days: 0 },
  }
}

/** API примера: чтение из памяти, запись не завершается. В сеть не ходит ничего. */
function sampleApi(reads: Record<string, unknown>): Api {
  const idle = <T>() => new Promise<T>(() => {})
  return {
    get: <T>(path: string) => (path in reads ? Promise.resolve(structuredClone(reads[path]) as T) : idle<T>()),
    post: <T>() => idle<T>(),
    del: <T>() => idle<T>(),
  }
}

/** Главная примера: готова сразу, название сервиса меняется без перезапуска экрана (поле названия в админке). */
function sampleMe(data: MeResponse): { loader: Loader<MeResponse>; rename(name: string): void } {
  const view = writable<View<MeResponse>>({ status: 'ready', data })
  return {
    loader: { subscribe: view.subscribe, reload: () => Promise.resolve(), refresh: () => Promise.resolve() },
    rename: (name) => view.set({ status: 'ready', data: { ...data, app_name: name } }),
  }
}

/** Роутер на месте: экран всегда главная, переходы ничего не делают. */
function stillRouter(): Router {
  return { path: readable('/'), go() {}, replace() {}, back() {}, canBack: () => false }
}

/** Окно примера: внешние ссылки не открываются, копирование ничего не пишет. */
function quietWindow(): Window {
  const nav = { userAgent: '', clipboard: { writeText: () => Promise.resolve() } }
  return { open: () => null, navigator: nav } as unknown as Window
}

/** Контекст кабинета на примере. context годится для mount(..., { context }), ctx и t для setContext,
 * rename меняет название сервиса на экране примера. */
export function previewApp(o: PreviewOptions): {
  ctx: AppCtx
  t: Readable<Translate>
  context: Map<unknown, unknown>
  rename(name: string): void
} {
  const data = previewData(o)
  const { loader: me, rename } = sampleMe(data.me)
  const idle = () => Promise.resolve()
  const session: Session = {
    state: readable('ready'),
    failure: readable<View<never>>({ status: 'loading' }),
    revision: readable(0),
    me,
    token: () => null,
    expired() {},
    attach() {},
    boot: idle,
    loggedIn: idle,
    logout: idle,
  }
  const ep = endpoints(
    sampleApi({
      '/me': data.me,
      '/tariffs': data.tariffs,
      '/devices': data.devices,
      '/connect': data.connect,
      '/history': data.history,
      '/ref': data.ref,
      '/gifts': { gifts: [] },
    }),
  )
  const ctx: AppCtx = { ep, router: stillRouter(), me, tg: null, win: quietWindow(), session, style: o.style }
  return {
    ctx,
    t: o.t,
    context: new Map<unknown, unknown>([
      [TEXTS, o.t],
      [APP, ctx],
    ]),
    rename,
  }
}
