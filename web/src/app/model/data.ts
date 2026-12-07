// Чтение для экранов видов: тарифы, устройства, ссылка подписки, история, друзья, подарки. Вид не зовёт API сам,
// а берёт загрузчик отсюда. on=false: раздел выключен или данных быть не может, запроса нет, ответ пустой.
import type { ConnectResponse, DevicesResponse, GiftsResponse, HistoryResponse, RefResponse, TariffsResponse } from '../../lib/types.gen'
import { createLoader, type Loader } from '../../lib/view'
import type { ModelDeps } from './deps'

type Deps = Pick<ModelDeps, 'ep'>

const quiet = <T>(on: boolean, call: () => Promise<T>, empty: T): Loader<T> => createLoader(() => (on ? call() : Promise.resolve(empty)))

export const tariffsLoader = (d: Deps): Loader<TariffsResponse> => createLoader(() => d.ep.tariffs())

export const devicesLoader = (d: Deps, on = true): Loader<DevicesResponse> => quiet(on, () => d.ep.devices(), { devices: [] })

export const connectLoader = (d: Deps, on = true): Loader<ConnectResponse> => quiet(on, () => d.ep.connect(), { sub_url: '', apps: [] })

export const historyLoader = (d: Deps, on = true): Loader<HistoryResponse> => quiet(on, () => d.ep.history(), { items: [] })

export const refLoader = (d: Deps, on = true): Loader<RefResponse> => quiet(on, () => d.ep.ref(), { link: '', invited: 0, bought: 0, earned: 0 })

export const giftsLoader = (d: Deps, on = true): Loader<GiftsResponse> => quiet(on, () => d.ep.gifts(), { gifts: [] })
