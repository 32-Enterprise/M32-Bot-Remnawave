// Чтение для экранов видов: тарифы, устройства, ссылка подписки, история, друзья, подарки. Вид не зовёт API сам,
// а берёт загрузчик отсюда. on=false: раздел выключен или данных быть не может, запроса нет, ответ пустой.
// auto=false: загрузчик ждёт первого reload (экран сам решает, когда список нужен).
import type { Translate } from '../../lib/texts'
import type { ConnectResponse, DevicesResponse, GiftsResponse, HistoryResponse, RefResponse, TariffsResponse } from '../../lib/types.gen'
import { createLoader, type Loader } from '../../lib/view'
import type { ModelDeps } from './deps'

type Deps = Pick<ModelDeps, 'ep'>
type Opts = { auto?: boolean }

const quiet = <T>(on: boolean, call: () => Promise<T>, empty: T, opts: Opts): Loader<T> => createLoader(() => (on ? call() : Promise.resolve(empty)), opts)

export const tariffsLoader = (d: Deps, opts: Opts = {}): Loader<TariffsResponse> => createLoader(() => d.ep.tariffs(), opts)

export const devicesLoader = (d: Deps, on = true, opts: Opts = {}): Loader<DevicesResponse> => quiet(on, () => d.ep.devices(), { devices: [] }, opts)

export const connectLoader = (d: Deps, on = true, opts: Opts = {}): Loader<ConnectResponse> => quiet(on, () => d.ep.connect(), { sub_url: '', apps: [] }, opts)

export const historyLoader = (d: Deps, on = true, opts: Opts = {}): Loader<HistoryResponse> => quiet(on, () => d.ep.history(), { items: [] }, opts)

export const refLoader = (d: Deps, on = true, opts: Opts = {}): Loader<RefResponse> => quiet(on, () => d.ep.ref(), { link: '', invited: 0, bought: 0, earned: 0, days: 0 }, opts)

/** Подсказка приглашения: о днях подписки, когда за друга они положены (days > 0), иначе о бонусе на баланс. Пока друзья не загрузились, пусто. */
export function refHint(r: RefResponse | null, t: Translate): string {
  if (!r) return ''
  return r.days > 0 ? t('app.ref_hint_days', { days: r.days }) : t('app.ref_hint')
}

export const giftsLoader = (d: Deps, on = true, opts: Opts = {}): Loader<GiftsResponse> => quiet(on, () => d.ep.gifts(), { gifts: [] }, opts)
