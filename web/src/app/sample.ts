// Абонент-пример: главная в нужном состоянии, тарифы, устройства, ссылка, история и друзья. Всё выдумано, данных
// настоящих абонентов здесь нет. Набор общий у превью вида в админке (preview.ts) и режима примера SDK своего
// дизайна (web/sdk): дизайн на примере видит то же, что владелец в превью.
import type { ConnectResponse, DevicesResponse, HistoryResponse, MeResponse, PaletteView, RefResponse, SubView, TariffsResponse } from '../lib/types.gen'
import type { HomeKind } from './model/home'

export interface SampleOptions {
  /** Вид кабинета в ответе главной. */
  style: string
  /** Палитра бренда. */
  palette: PaletteView
  /** Название кабинета в герое. */
  appName?: string
  /** Какую главную показать: подписка идёт, скоро кончится, кончилась, нет подписки. */
  state?: HomeKind
  lang?: string
  now?: Date
}

const DAY = 86_400_000
const GB = 1024 ** 3
const FEATURES = ['app', 'balance', 'devices', 'gifts', 'lang', 'promo', 'referrals', 'support', 'trial']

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
    renew_amount: 25_000,
    renew_at: null,
    renew_autopay: false,
  }
}

/** Ответы для чтения на примере. */
export interface SampleData {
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
export function sampleData(o: SampleOptions): SampleData {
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
    ref: { link: 'https://t.me/example_bot?start=sample', invited: 3, bought: 1, earned: 5_000, reward: 'money', days: 0, earned_days: 0, withdraw: null },
  }
}
