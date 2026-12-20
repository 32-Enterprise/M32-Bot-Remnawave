// Чтение для экранов видов: тарифы, устройства, ссылка подписки, история, друзья, подарки. Вид не зовёт API сам,
// а берёт загрузчик отсюда. on=false: раздел выключен или данных быть не может, запроса нет, ответ пустой.
// auto=false: загрузчик ждёт первого reload (экран сам решает, когда список нужен).
import { money, type Translate } from '../../lib/texts'
import type { ConnectResponse, DevicesResponse, GiftsResponse, HistoryResponse, RefResponse, TariffsResponse } from '../../lib/types.gen'
import { createLoader, type DataLoader, type Loader } from '../../lib/view'
import type { ModelDeps } from './deps'

type Deps = Pick<ModelDeps, 'ep'>
type Opts = { auto?: boolean }

const quiet = <T>(on: boolean, call: () => Promise<T>, empty: T, opts: Opts): DataLoader<T> => createLoader(() => (on ? call() : Promise.resolve(empty)), opts)

/** Тарифы для покупки себе: продаваемые и тариф своей подписки, даже скрытый. */
export const tariffsLoader = (d: Deps, opts: Opts = {}): Loader<TariffsResponse> => createLoader(() => d.ep.tariffs(), opts)

/** Тарифы для подарка: только те, что продаются. */
export const giftTariffsLoader = (d: Deps, opts: Opts = {}): Loader<TariffsResponse> => createLoader(() => d.ep.giftTariffs(), opts)

export const devicesLoader = (d: Deps, on = true, opts: Opts = {}): Loader<DevicesResponse> => quiet(on, () => d.ep.devices(), { devices: [] }, opts)

export const connectLoader = (d: Deps, on = true, opts: Opts = {}): Loader<ConnectResponse> => quiet(on, () => d.ep.connect(), { sub_url: '', apps: [] }, opts)

export const historyLoader = (d: Deps, on = true, opts: Opts = {}): Loader<HistoryResponse> => quiet(on, () => d.ep.history(), { items: [] }, opts)

/** Друзья. После заявки на вывод и отмены экран кладёт сюда ответ действия (set): в нём «Друзья» уже свежие. */
export const refLoader = (d: Deps, on = true, opts: Opts = {}): DataLoader<RefResponse> => quiet(on, () => d.ep.ref(), { link: '', invited: 0, bought: 0, earned: 0, reward: 'money', days: 0, earned_days: 0, withdraw: null }, opts)

/** Текст по режиму бонуса за друга из ключа base: в режиме дней base_days с числом дней (дней ноль: пусто), в режиме
 * денег с включённым выводом base_withdraw, иначе base. Режимы не смешиваются. Пока друзья не загрузились, пусто. */
export function refTile(r: RefResponse | null, t: Translate, base: string): string {
  if (!r) return ''
  if (r.reward === 'days') return r.days > 0 ? t(base + '_days', { days: r.days }) : ''
  return t(r.withdraw?.on ? base + '_withdraw' : base)
}

/** Подсказка приглашения: о днях подписки в режиме дней, о бонусе на баланс в режиме денег, о выводе, если он включён. */
export const refHint = (r: RefResponse | null, t: Translate): string => refTile(r, t, 'app.ref_hint')

/** Сколько получено за друзей по режиму бонуса: дни подписки или деньги на баланс, с подписью цифры. */
export function refGot(r: RefResponse, t: Translate, lang: string): { value: string; label: string } {
  if (r.reward === 'days') return { value: String(r.earned_days), label: t('app.ref_earned_days') }
  return { value: money(t, r.earned, lang), label: t('app.ref_earned') }
}

/** Свои подарки. После возврата подарка поток кладёт сюда список, где подарок уже возвращён (set). */
export const giftsLoader = (d: Deps, on = true, opts: Opts = {}): DataLoader<GiftsResponse> => quiet(on, () => d.ep.gifts(), { gifts: [] }, opts)
