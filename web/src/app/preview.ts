// Кабинет на примере: контекст для макета вида в админке. Абонент, тарифы, устройства, ссылка, история и друзья
// выдуманы и лежат в памяти, данных настоящих абонентов здесь нет. Запросов нет ни одного: чтение отдаёт пример,
// действие, что у абонента идёт на сервер, не завершается, и экран остаётся как был. Роутер стоит на месте, ссылки,
// копирование и выход ничего не делают.
import { readable, writable, type Readable } from 'svelte/store'
import type { Api } from '../lib/api'
import { TEXTS } from '../lib/context'
import type { Router } from '../lib/router'
import type { Translate } from '../lib/texts'
import type { MeResponse } from '../lib/types.gen'
import type { Loader, View } from '../lib/view'
import { APP, type AppCtx } from './context'
import { endpoints } from './endpoints'
import { sampleData, type SampleData, type SampleOptions } from './sample'
import type { Session } from './session'
import { styleName, type CUSTOM_STYLE, type StyleName } from './styles/names'

export interface PreviewOptions extends SampleOptions {
  /** Вид, в котором рисуется пример. «Свой» (превью своего дизайна) берёт у кабинета вид по умолчанию, в главной
   * примера вид custom, как у абонента. */
  style: StyleName | typeof CUSTOM_STYLE
  /** Тексты кабинета. */
  t: Readable<Translate>
}

/** Ответы для чтения на примере: набор абонента-примера из sample.ts. */
export type PreviewData = SampleData
export const previewData = (o: PreviewOptions): PreviewData => sampleData(o)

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
      '/gift/tariffs': data.tariffs,
      '/devices': data.devices,
      '/connect': data.connect,
      '/history': data.history,
      '/ref': data.ref,
      '/gifts': { gifts: [] },
    }),
  )
  const ctx: AppCtx = { ep, router: stillRouter(), me, tg: null, win: quietWindow(), session, style: styleName(o.style) }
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
