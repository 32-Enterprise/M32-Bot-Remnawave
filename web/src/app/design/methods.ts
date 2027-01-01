// Методы моста: чтение и действия через модель кабинета, ту же, что у встроенных видов, интерфейс через Telegram
// и окно страницы. Деньги (buy, topup, trialPaid, giftBuy) и заявку на вывод ведёт лист Worker: его даёт хост
// страницы (money и withdraw).
import { get } from 'svelte/store'
import { haptic, openChat, openExternal } from '../../lib/telegram'
import type { MeResponse, RefResponse } from '../../lib/types.gen'
import { bridgeFail, freshRead, watched } from '../model/bridge'
import { ClaimFlow } from '../model/claim.svelte'
import { Copier } from '../model/copy.svelte'
import { connectLoader, devicesLoader, giftTariffsLoader, giftsLoader, historyLoader, refLoader, tariffsLoader } from '../model/data'
import type { ModelDeps } from '../model/deps'
import { DevicesFlow } from '../model/devices.svelte'
import { GiftFlow, shareLink } from '../model/gift.svelte'
import { PromoFlow } from '../model/promo.svelte'
import { featureOn, supportLink, supportOn } from '../model/sections'
import { SubActions } from '../model/sub.svelte'
import { FreeTrial } from '../model/trial.svelte'
import { BuyFlow } from '../model/buy.svelte'
import { WithdrawFlow } from '../model/withdraw.svelte'
import type { Methods } from './host'
import { bucket } from './limits'
import { httpsUrl, MONEY, SHEET, type MethodName, type MethodParams, type PayResult } from './protocol'
import type { KeyStore } from './storage'

/** Данные кабинета старше этого перечитываются при запросе дизайна, мс. Свежее отдаются из кэша. */
export const READ_TTL = 30_000

export interface BridgeDeps {
  app: ModelDeps
  /** live: абонент; preview: пример в админке, действия не выполняются (E7007). */
  mode: 'live' | 'preview'
  now(): number
  ready(): void
  ui(p: MethodParams['ui']): void
  /** alert и confirm: окно Telegram или лист Worker в браузере. */
  ask(kind: 'alert' | 'confirm', text: string): Promise<boolean>
  /** Лист Worker с ценой от сервера. Нет листа: денежных методов нет в caps. */
  money?: (action: PayResult['action'], p: Record<string, unknown>) => Promise<PayResult>
  /** Лист Worker «Вывести N на •••• 1234?»: заявка уходит из нажатия в нём, ответ это «Друзья» из ответа заявки.
   * Закрыт без заявки: отказ E7005. */
  withdraw?: (p: MethodParams['withdraw']) => Promise<RefResponse>
  storage: KeyStore
  /** Ошибка JS дизайна: у абонента одна запись в журнал сервера за сессию, в превью журнал превью. */
  report(e: MethodParams['reportError']): void
}

/** Раздел, без которого метода нет. */
const FEATURE: Partial<Record<MethodName, string>> = {
  devices: 'devices', deviceDelete: 'devices', deviceRename: 'devices', devicesReset: 'devices',
  gifts: 'gifts', giftBuy: 'gifts', giftShow: 'gifts', giftCancel: 'gifts', giftClaim: 'gifts',
  promo: 'promo', ref: 'referrals', withdraw: 'referrals', withdrawCancel: 'referrals', history: 'balance', topup: 'balance', trial: 'trial', trialPaid: 'trial', openSupport: 'support',
}
const TG_ONLY: MethodName[] = ['haptic', 'close']
/** Действия на сервере: в превью не выполняются. */
const ACTIONS: MethodName[] = ['trial', 'trialPaid', 'buy', 'topup', 'promo', 'autorenew', 'deviceDelete', 'deviceRename', 'devicesReset', 'giftBuy', 'giftShow', 'giftCancel', 'giftClaim', 'withdraw', 'withdrawCancel']

/** Методы, доступные дизайну сейчас: раздел включён, Telegram есть там, где он нужен, деньги и вывод только с листом. */
export function capsFor(all: MethodName[], me: MeResponse, inTg: boolean, withSheet: boolean): MethodName[] {
  return all.filter((m) => {
    const f = FEATURE[m]
    if (f && !featureOn(me.features, f)) return false
    if (!inTg && TG_ONLY.includes(m)) return false
    return withSheet || !(SHEET as readonly string[]).includes(m)
  })
}

export function bridgeMethods(b: BridgeDeps): Methods {
  const d = b.app
  const t = () => get(d.t)
  const fresh = <T>(l: Parameters<typeof freshRead<T>>[0]) => freshRead(l, t(), b.now, READ_TTL)
  const off = { auto: false }
  const lists = {
    devices: devicesLoader(d, true, off),
    gifts: giftsLoader(d, true, off),
    connect: connectLoader(d, true, off),
    ref: refLoader(d, true, off),
  }
  const read = {
    me: fresh(d.me),
    tariffs: fresh(tariffsLoader(d, off)),
    giftTariffs: fresh(giftTariffsLoader(d, off)),
    devices: fresh(lists.devices),
    connect: fresh(lists.connect),
    history: fresh(historyLoader(d, true, off)),
    ref: fresh(lists.ref),
    gifts: fresh(lists.gifts),
  }
  const meNow = () => get(d.me).status === 'ready' ? Promise.resolve((get(d.me) as { data: MeResponse }).data) : read.me()
  const fail = (code: string) => bridgeFail(code, t())
  const shake = bucket(10, 10, b.now)
  const links = bucket(1, 1, b.now)

  /** Действие потока: ошибка потока уходит дизайну кодом сервера. */
  async function act<F extends { failure: string }, R>(make: (w: ModelDeps) => F, run: (f: F) => Promise<unknown>, out: (f: F) => R | Promise<R>): Promise<R> {
    const w = watched(d)
    const f = make(w.d)
    await run(f)
    if (f.failure) throw w.failure()
    return out(f)
  }

  async function share(p: MethodParams['share']) {
    const me = await meNow()
    if (p.kind === 'ref') {
      if (!featureOn(me.features, 'referrals')) throw fail('E7001')
      return openChat(d.tg, d.win, shareLink((await read.ref()).link))
    }
    if (!featureOn(me.features, 'gifts') || !p.id) throw fail(p.id ? 'E7001' : 'E7002')
    const g = await act((w) => new GiftFlow(w, lists.gifts), (f) => f.again(p.id!), (f) => f.bought)
    if (g?.link) openChat(d.tg, d.win, shareLink(g.link))
  }

  const m: Methods = {
    me: () => read.me(),
    tariffs: (p: MethodParams['tariffs']) => (p.gift ? read.giftTariffs() : read.tariffs()),
    quote: async (p: MethodParams['quote']) => {
      const w = watched(d)
      const f = new BuyFlow(w.d)
      await f.loadQuote(p.tariff_id, p.days)
      if (f.quote.view !== 'ready') throw w.failure()
      return f.quote.q
    },
    devices: () => read.devices(),
    connect: () => read.connect(),
    history: () => read.history(),
    ref: () => read.ref(),
    gifts: () => read.gifts(),
    trial: () => act((w) => new FreeTrial(w), (f) => f.start(), () => read.me()),
    promo: (p: MethodParams['promo']) => act((w) => new PromoFlow(w), (f) => ((f.code = p.code), f.apply()), (f) => f.result),
    autorenew: (p: MethodParams['autorenew']) => act((w) => new SubActions(w), (f) => f.autorenew(p.on), () => read.me()),
    deviceDelete: (p: MethodParams['deviceDelete']) => act((w) => new DevicesFlow(w, lists.devices), (f) => f.remove(p.hwid), () => read.devices()),
    deviceRename: (p: MethodParams['deviceRename']) => act((w) => new DevicesFlow(w, lists.devices), (f) => ((f.draft = p.name), f.saveName(p.hwid)), () => read.devices()),
    devicesReset: () => act((w) => new DevicesFlow(w, lists.devices), (f) => f.resetAll(), () => read.devices()),
    giftShow: (p: MethodParams['giftShow']) => act((w) => new GiftFlow(w, lists.gifts), (f) => f.again(p.id), (f) => f.bought),
    giftCancel: (p: MethodParams['giftCancel']) => act((w) => new GiftFlow(w, lists.gifts), (f) => f.giveBack(p.id), (f) => ({ refunded: f.refunded })),
    giftClaim: (p: MethodParams['giftClaim']) => act((w) => new ClaimFlow(w), (f) => ((f.code = p.code), f.claim()), (f) => f.result),
    // «Друзья» после заявки и отмены берутся из ответа запроса, как во встроенных видах: перечитывание после
    // обрыва связи отдало бы дизайну старых «Друзей» как успех.
    withdraw: async (p: MethodParams['withdraw']) => {
      if (!b.withdraw) throw fail('E7001')
      const ref = await b.withdraw(p)
      lists.ref.set(ref)
      return ref
    },
    withdrawCancel: (p: MethodParams['withdrawCancel']) => {
      let ref: RefResponse | null = null
      const keep = (r: RefResponse) => {
        ref = r
        lists.ref.set(r)
      }
      return act((w) => new WithdrawFlow(w, keep), (f) => f.cancel(p.id), () => ref ?? read.ref())
    },
    ready: async () => (b.ready(), null),
    ui: async (p: MethodParams['ui']) => (b.ui(p), null),
    haptic: async (p: MethodParams['haptic']) => {
      if (shake.take()) haptic(d.tg, p.kind)
      return null
    },
    openLink: async (p: MethodParams['openLink']) => {
      if (!httpsUrl(p.url)) throw fail('E7002')
      if (!links.take()) throw fail('E7008')
      openChat(d.tg, d.win, p.url) // ссылка t.me открывается в Telegram, остальные браузером
      return null
    },
    openApp: async (p: MethodParams['openApp']) => {
      const a = (await read.connect()).apps.find((x) => x.id === p.id)
      if (!a?.open_url) throw fail('E7002')
      openExternal(d.tg, d.win, a.open_url)
      return null
    },
    openSupport: async () => {
      const me = await meNow()
      if (!supportOn(me)) throw fail('E7004')
      openChat(d.tg, d.win, supportLink(me))
      return null
    },
    openBot: async () => {
      const me = await meNow()
      if (!me.bot_link) throw fail('E7004')
      openChat(d.tg, d.win, me.bot_link)
      return null
    },
    share: async (p: MethodParams['share']) => (await share(p), null),
    copy: async (p: MethodParams['copy']) => {
      const c = new Copier(d.win, d.tg)
      await c.copy(p.text)
      return c.copied
    },
    alert: async (p: MethodParams['alert']) => (await b.ask('alert', p.text), null),
    confirm: (p: MethodParams['confirm']) => b.ask('confirm', p.text),
    close: async () => (d.tg?.close?.(), null),
    reportError: async (p: MethodParams['reportError']) => (b.report(p), null),
    'storage.get': async (p: MethodParams['storage.get']) => b.storage.get(p.key),
    'storage.set': async (p: MethodParams['storage.set']) => {
      if (!b.storage.set(p.key, p.value)) throw fail('E7002')
      return null
    },
  }
  const money = b.money
  if (money) for (const action of MONEY) m[action] = (p: Record<string, unknown>) => money(action, p)
  if (b.mode === 'preview') for (const name of ACTIONS) m[name] = () => Promise.reject(fail('E7007'))
  return m
}
