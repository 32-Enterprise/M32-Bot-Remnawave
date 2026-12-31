// Модель для моста своего дизайна (app/design): дизайн зовёт те же потоки и загрузчики, что встроенные виды,
// а ошибку получает кодом ядра и текстом, как её прислал сервер. Потоки пишут ошибку текстом для экрана, поэтому
// мост даёт им зависимости, которые запоминают последний отказ запроса, и роутер, который никуда не ведёт.
import { derived, get, readable } from 'svelte/store'
import { ApiError } from '../../lib/api'
import type { Router } from '../../lib/router'
import type { Translate } from '../../lib/texts'
import type { MeResponse } from '../../lib/types.gen'
import type { Loader, View } from '../../lib/view'
import type { FallbackReason } from '../design/host'
import { BRIDGE_KEYS, type BridgeError } from '../design/protocol'
import type { Session } from '../session'
import type { ModelDeps } from './deps'

/** Отказ моста кодом и текстом: его ответом получает дизайн. */
export class BridgeFail extends Error {
  readonly e: BridgeError

  constructor(e: BridgeError) {
    super(e.code)
    this.e = e
  }
}

/** Ошибка для дизайна: отказ моста как есть, отказ сервера кодом и текстом, остальное E7009 «Нет связи с сервером». */
export function bridgeError(err: unknown, t: Translate): BridgeError {
  if (err instanceof BridgeFail) return err.e
  if (err instanceof ApiError) {
    const out: BridgeError = { code: err.code, text: err.message }
    if (err.money) out.money = { price: err.money.price, balance: err.money.balance, missing: err.money.missing }
    if (err.channel) out.channel = { url: err.channel.url }
    return out
  }
  return bridgeFail('E7009', t).e
}

/** Отказ моста своим кодом и текстом по ключу err.bridge_*. */
export function bridgeFail(code: string, t: Translate): BridgeFail {
  const key = BRIDGE_KEYS[code] ?? 'err.internal'
  return new BridgeFail({ code, text: t(key) })
}

/** Роутер, который запоминает, куда поток хотел перейти: экраны дизайна рисует дизайн, а не кабинет. */
export function recordingRouter(): Router & { last(): string } {
  let to = ''
  return {
    path: readable('/'),
    go: (p) => void (to = p),
    replace: (p) => void (to = p),
    back() {},
    canBack: () => false,
    last: () => to,
  }
}

/** Зависимости потока, которые запоминают последний отказ запроса. failure() отдаёт его для ответа дизайну. */
export function watched(d: ModelDeps): { d: ModelDeps & { router: ReturnType<typeof recordingRouter> }; failure(): BridgeFail } {
  let last: unknown = null
  const ep = Object.fromEntries(
    Object.entries(d.ep).map(([name, call]) => [
      name,
      (...args: unknown[]) =>
        (call as (...a: unknown[]) => Promise<unknown>)(...args).catch((e: unknown) => {
          last = e
          throw e
        }),
    ]),
  ) as ModelDeps['ep']
  const router = recordingRouter()
  return { d: { ...d, ep, router }, failure: () => new BridgeFail(bridgeError(last, get(d.t))) }
}

/** Свежие данные загрузчика: старше maxAge мс перечитываются тихо. Отказ: BridgeFail с кодом сервера. */
export function freshRead<T>(loader: Loader<T>, t: Translate, now: () => number, maxAge: number): () => Promise<T> {
  let at = -Infinity
  return async () => {
    const v = get(loader)
    if (v.status !== 'ready' || now() - at > maxAge) {
      await loader.refresh()
      at = now()
    }
    const after = get(loader)
    if (after.status === 'ready') return after.data
    if (after.status === 'error') throw new BridgeFail({ code: after.code, text: after.text })
    throw bridgeFail('E7009', t)
  }
}

/** Кабинет откатился на «Карту»: сервер пишет сбой в журнал. Ответ не нужен, обрыв связи не ошибка. */
export function designFailed(d: Pick<ModelDeps, 'ep'>, reason: FallbackReason): void {
  d.ep.designLog(reason).catch(() => {})
}

/** Ошибки JS дизайна в журнал сервера: первая за жизнь страницы, остальные нет. Сервер тоже пишет одну на сессию. */
export function designErrors(d: Pick<ModelDeps, 'ep'>): (message: string) => void {
  let sent = false
  return (message) => {
    if (sent) return
    sent = true
    d.ep.designLog('error', message).catch(() => {})
  }
}

/** Главная текущей сессии. Вход заново (сессия кончилась в Telegram) создаёт новый загрузчик: этот идёт за ним,
 * поэтому мост, созданный один раз, видит свежую главную. */
export function sessionMe(session: Pick<Session, 'state' | 'revision' | 'me'>): Loader<MeResponse> {
  const current = derived([session.state, session.revision], () => session.me)
  const view = derived<typeof current, View<MeResponse>>(current, (me, set) => (me ? me.subscribe(set) : set({ status: 'loading' })))
  return {
    subscribe: view.subscribe,
    reload: () => session.me?.reload() ?? Promise.resolve(),
    refresh: () => session.me?.refresh() ?? Promise.resolve(),
  }
}
