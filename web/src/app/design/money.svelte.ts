// Лист денег Worker для своего дизайна: buy, trialPaid, giftBuy и topup. Дизайн называет только тариф и срок
// (или сумму пополнения), цену лист берёт у сервера и показывает сам; списание и окно оплаты идут из нажатия
// в листе. Ответ на запрос приходит, когда лист закрылся; событие pay, когда платёж дошёл или не прошёл.
import { get } from 'svelte/store'
import type { GatewayView, MeResponse } from '../../lib/types.gen'
import type { Loader } from '../../lib/view'
import { bridgeFail, BridgeFail, watched } from '../model/bridge'
import { BuyFlow, periodOf } from '../model/buy.svelte'
import { giftTariffsLoader, giftsLoader, tariffsLoader } from '../model/data'
import type { ModelDeps } from '../model/deps'
import { GiftFlow } from '../model/gift.svelte'
import { paymentLost, PaymentWatch } from '../model/pay.svelte'
import { autopayChoice, TopupFlow, visibleGateways } from '../model/topup.svelte'
import { PaidTrial } from '../model/trial.svelte'
import type { MethodParams, PayResult } from './protocol'

export type Action = PayResult['action']
export type MoneyAsk = ({ action: 'topup' } & MethodParams['topup']) | ({ action: 'buy' | 'trialPaid' | 'giftBuy' } & MethodParams['buy'])

/** Шаг листа: цена и списание с баланса, выбор кассы (amount: сколько нужно), реквизиты ручной кассы, ожидание платежа. */
export type Step = { kind: 'confirm' } | { kind: 'topup'; amount: number } | { kind: 'manual'; details: string; id: number } | { kind: 'wait'; id: number }

/** Опрос платежа из листа: пауза и предел ожидания, как на экране оплаты встроенного вида. */
export const WAIT = { every: 3000, limit: 10 * 60 * 1000 }

type Watched = ReturnType<typeof watched>
type Flows = { buy: BuyFlow; trial: PaidTrial; gift: GiftFlow; topup: TopupFlow }

export class MoneySheet {
  ask = $state<MoneyAsk | null>(null)
  step = $state<Step>({ kind: 'confirm' })
  /** Цена от сервера, копейки; null: ещё не пришла или её нет. */
  price = $state<number | null>(null)
  balance = $state(0)
  /** Тариф встанет в очередь после текущего: дата начала. */
  queuedAt = $state<string | null>(null)
  /** Название тарифа из списка сервера. */
  title = $state('')
  gateways = $state<GatewayView[]>([])
  gateway = $state('')
  failure = $state('')
  busy = $state(false)
  watch = $state<PaymentWatch | null>(null)
  /** Итог, который уже ушёл событием pay: платёж не прошёл, лист открыт с текстом. */
  result = $state<PayResult | null>(null)
  /** Поток пополнения, как на встроенном экране: галка автоплатежа, условия и счёт с согласием. */
  topupFlow = $state<TopupFlow | null>(null)
  /** Наименьшие суммы касс из отказов сервера, копейки. */
  #mins = $state<Record<string, number>>({})
  #d: ModelDeps
  #onPay: (r: PayResult) => void
  #w: Watched | null = null
  #flows: Flows | null = null
  #done: ((r: PayResult | BridgeFail) => void) | null = null
  #shown: BridgeFail | null = null
  #roots = new Set<() => void>()

  constructor(d: ModelDeps, onPay: (r: PayResult) => void) {
    this.#d = d
    this.#onPay = onPay
  }

  /** Главная абонента: из неё выбор тарифа для автоплатежа, как на встроенном экране пополнения. */
  get me(): Loader<MeResponse> {
    return this.#d.me
  }

  /** Касса для счёта: выбранная, а если при галке автоплатежа она его не умеет, первая, что умеет. */
  get gate(): string {
    const f = this.topupFlow
    const me = get(this.#d.me)
    if (!f || me.status !== 'ready') return this.gateway
    const on = (name: string) => !f.gatewayOff(me.data, name)
    return on(this.gateway) ? this.gateway : (this.gateways.find((g) => on(g.name))?.name ?? '')
  }

  /** Сумма счёта: сколько нужно, а если касса столько не берёт, её минимум. */
  get amount(): number {
    return this.step.kind === 'topup' ? Math.max(this.step.amount, this.#mins[this.gate] ?? 0) : 0
  }

  #fail(code: string) {
    return bridgeFail(code, get(this.#d.t))
  }

  /** Открыть лист. Ответ: итог, когда лист закрылся. Закрыл до оплаты: E7005; закрыл после отказа: этот отказ. */
  open(ask: MoneyAsk): Promise<PayResult> {
    const d = this.#d
    const me = get(d.me)
    if (this.ask || me.status !== 'ready') return Promise.reject(this.#fail(this.ask ? 'E7003' : 'E7004'))
    const gateways = visibleGateways(me.data, !!d.tg)
    if (ask.action === 'trialPaid' && !me.data.paid_trial) return Promise.reject(this.#fail('E7004'))
    if (ask.action === 'topup' && (gateways.length === 0 || (ask.gateway && !gateways.some((g) => g.name === ask.gateway)))) return Promise.reject(this.#fail('E7004'))
    const w = (this.#w = watched(d))
    this.#flows = { buy: new BuyFlow(w.d), trial: new PaidTrial(w.d), gift: new GiftFlow(w.d, giftsLoader(w.d, true, { auto: false })), topup: new TopupFlow(w.d) }
    this.topupFlow = this.#flows.topup
    Object.assign(this, { ask, price: null, queuedAt: null, title: '', failure: '', busy: false, watch: null, result: null })
    this.#shown = null
    this.#mins = {}
    this.gateways = gateways
    this.gateway = (ask.action === 'topup' && ask.gateway) || gateways[0]?.name || ''
    this.balance = me.data.balance
    this.step = ask.action === 'topup' ? { kind: 'topup', amount: ask.amount } : { kind: 'confirm' }
    if (ask.action !== 'topup') void this.#loadPrice(ask)
    return new Promise((resolve, reject) => {
      this.#done = (r) => (r instanceof BridgeFail ? reject(r) : resolve(r))
    })
  }

  /** Цена и название от сервера: расчёт покупки, предложение пробного или цена срока для подарка. */
  async #loadPrice(ask: Exclude<MoneyAsk, { action: 'topup' }>): Promise<void> {
    const w = this.#w!
    const buy = this.#flows!.buy
    // Подарок выбирают из продаваемых тарифов, покупку себе из своих: там и тариф подписки, даже скрытый.
    const tariffs = (ask.action === 'giftBuy' ? giftTariffsLoader : tariffsLoader)(w.d, { auto: false })
    await Promise.all([tariffs.reload(), ask.action === 'buy' ? buy.loadQuote(ask.tariff_id, ask.days) : null])
    if (this.#w !== w) return
    const list = get(tariffs)
    // Список тарифов нужен для названия; цена покупки приходит расчётом, поэтому без списка покупка не стоит.
    if (list.status === 'error' && ask.action !== 'buy') return this.#show(new BridgeFail({ code: list.code, text: list.text }), list.text)
    const tr = list.status === 'ready' ? list.data.tariffs.find((x) => x.id === ask.tariff_id) : undefined
    const me = get(this.#d.me)
    this.title = tr?.name ?? ''
    if (ask.action === 'buy') {
      const q = buy.quote
      if (q.view === 'error') return this.#show(w.failure(), q.text)
      if (q.view !== 'ready') return
      this.price = q.q.price
      this.balance = q.q.balance
      this.queuedAt = q.q.queued ? q.q.starts_at : null
      return
    }
    const offer = me.status === 'ready' ? me.data.paid_trial : null
    const price = ask.action === 'trialPaid' ? (offer?.price ?? null) : tr ? (periodOf(tr, ask.days)?.price ?? null) : null
    if (!tr || price === null) {
      const text = get(this.#d.t)('err.not_found')
      return this.#show(new BridgeFail({ code: 'E1001', text }), text)
    }
    this.price = price
  }

  #show(f: BridgeFail, text: string) {
    this.#shown = f
    this.failure = text
  }

  /** Нажатие «Оплатить»: списание с баланса по цене сервера. Не хватает: шаг пополнения на разницу. */
  async pay(): Promise<void> {
    const ask = this.ask
    const w = this.#w
    const f = this.#flows
    if (!ask || !w || !f || ask.action === 'topup' || this.busy || this.price === null) return
    this.busy = true
    this.failure = ''
    w.d.router.replace('')
    let failure = ''
    if (ask.action === 'buy') {
      await f.buy.pay(ask.tariff_id, ask.days)
      failure = f.buy.failure
      if (f.buy.quote.view === 'ready') this.price = f.buy.quote.q.price
    } else if (ask.action === 'trialPaid') {
      await f.trial.pay(ask.tariff_id, ask.days, this.price)
      failure = f.trial.failure
      const me = get(this.#d.me)
      if (me.status === 'ready' && me.data.paid_trial) this.price = me.data.paid_trial.price
    } else {
      await f.gift.pay(ask.tariff_id, ask.days, this.price)
      failure = f.gift.failure
      if (failure) await this.#loadPrice(ask) // цена могла измениться (E3016): лист показывает ту, что сейчас
    }
    if (this.#w !== w) return
    this.busy = false
    const short = /^\/topup\/(\d+)$/.exec(w.d.router.last())
    if (short) this.step = { kind: 'topup', amount: Number(short[1]) }
    else if (failure) this.#show(w.failure(), failure)
    else this.#final({ action: ask.action, status: 'paid', ...(f.gift.bought ? { gift: f.gift.bought } : {}) })
  }

  /** Счёт в кассе. Зовётся прямо из нажатия: окно оплаты в браузере открывается до ответа сервера. Сумма меньше
   * минимума кассы: лист остаётся на шаге, кнопка предлагает минимум. */
  async topup(): Promise<void> {
    const w = this.#w
    const f = this.#flows
    const gate = this.gate
    if (!w || !f || this.step.kind !== 'topup' || this.busy || !gate) return
    this.busy = true
    this.failure = ''
    w.d.router.replace('')
    const me = get(this.#d.me)
    await f.topup.create(gate, this.amount, autopayChoice(me.status === 'ready' ? me.data : null))
    if (this.#w !== w) return
    this.busy = false
    const paying = /^\/pay\/(\d+)$/.exec(w.d.router.last())
    if (paying) this.#wait(Number(paying[1]))
    else if (f.topup.manual) this.step = { kind: 'manual', details: f.topup.manual.details, id: f.topup.manual.payment_id }
    else if (f.topup.failure) {
      if (f.topup.min > 0) this.#mins[gate] = f.topup.min
      this.#show(w.failure(), f.topup.failure)
    }
  }

  /** Ручная касса: абонент перевёл по реквизитам, дальше ожидание платежа. */
  check(): void {
    if (this.step.kind === 'manual') this.#wait(this.step.id)
  }

  /** Платёж не прошёл: снова выбор кассы на ту же сумму. */
  again(): void {
    const watch = this.watch
    if (this.step.kind !== 'wait' || !watch?.payment) return
    this.result = null
    this.watch = null
    this.step = { kind: 'topup', amount: watch.payment.amount }
  }

  /** Опрос платежа. Итог уходит событием pay и после закрытия листа: опрос живёт до итога или предела.
   * Покупку и платный пробный после пополнения сервер выдаёт сам (выбор запомнен), подарок нет: пополнение
   * приходит итогом topup, а открытый лист возвращается к оплате подарка с баланса. */
  #wait(id: number) {
    const asked = this.ask!.action
    const action = asked === 'giftBuy' ? 'topup' : asked
    const watch = new PaymentWatch(this.#d)
    this.step = { kind: 'wait', id }
    this.watch = watch
    watch.start(id, WAIT.every, WAIT.limit)
    let settled = false
    const root = $effect.root(() => {
      $effect(() => {
        const p = watch.payment
        if (settled || (p?.status !== 'paid' && !paymentLost(p))) return
        settled = true
        const r: PayResult = { action, status: p?.status === 'paid' ? 'paid' : 'failed', payment_id: id }
        queueMicrotask(stop)
        this.#onPay(r)
        if (this.watch !== watch) return
        if (r.status === 'failed') this.result = r
        else if (asked === 'giftBuy') this.#backToGift()
        else this.#close(r)
      })
    })
    const stop = () => {
      root()
      watch.stop()
      this.#roots.delete(stop)
    }
    this.#roots.add(stop)
  }

  /** Пополнение под подарок прошло: снова цена подарка, на балансе уже новые деньги. */
  #backToGift() {
    const w = this.#w
    this.watch = null
    this.step = { kind: 'confirm' }
    void this.#d.me.refresh().then(() => {
      const me = get(this.#d.me)
      if (this.#w === w && me.status === 'ready') this.balance = me.data.balance
    })
  }

  #final(r: PayResult) {
    this.#onPay(r)
    this.#close(r)
  }

  /** Закрыть лист кнопкой, фоном, Escape или «Назад» Telegram. Идёт списание или счёт в кассе: лист не закрывается,
   * иначе дизайн получил бы E7005 при уже списанных деньгах. Идёт ожидание: ответ pending, опрос продолжается до итога. */
  close(): void {
    const ask = this.ask
    if (!ask || this.busy) return
    const step = this.step
    if (this.result) return this.#close(this.result)
    if (step.kind === 'wait') return this.#close({ action: ask.action, status: 'pending', payment_id: step.id })
    this.#close(this.#shown ?? this.#fail('E7005'))
  }

  #close(r: PayResult | BridgeFail) {
    const done = this.#done
    Object.assign(this, { ask: null, watch: null, result: null, busy: false, topupFlow: null })
    this.#done = null
    this.#w = null
    this.#flows = null
    done?.(r)
  }

  /** Страница уходит: опросы и ожидание ответа останавливаются. */
  stop(): void {
    for (const stop of [...this.#roots]) stop()
    if (this.ask) this.#close(this.#fail('E7005'))
  }
}
