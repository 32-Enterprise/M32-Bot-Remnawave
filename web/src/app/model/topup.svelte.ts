// Пополнение: своя сумма, кассы, счёт и согласие на автоплатёж. Stars видны только внутри Telegram.
import { get } from 'svelte/store'
import { ApiError } from '../../lib/api'
import { closePopup, finishPopup, openInvoice, openPopup } from '../../lib/telegram'
import { money } from '../../lib/texts'
import type { GatewayView, MeResponse, TopupResponse } from '../../lib/types.gen'
import type { ModelDeps } from './deps'
import { failText, langOf } from './fail'

/** Предел своей суммы в рублях, как на сервере. */
export const MAX_RUB = 1_000_000

/** Своя сумма из поля в копейках: целые рубли от 1 до MAX_RUB без лишних знаков, иначе 0. */
export function ownAmount(own: string): number {
  const n = Number(own)
  return Number.isInteger(n) && n >= 1 && n <= MAX_RUB && own.trim() === String(n) ? n * 100 : 0
}

/** Кассы, которые видит абонент: Stars только в Telegram. */
export function visibleGateways(me: MeResponse, inTelegram: boolean): GatewayView[] {
  return me.gateways.filter((g) => g.name !== 'stars' || inTelegram)
}

/** Запомненный выбор тарифа для автоплатежа: галка предлагается, если автоплатёж включён и у него есть кассы. */
export function autopayChoice(me: MeResponse | null) {
  const rec = me?.recurring
  return rec?.enabled && rec.gateways.length > 0 ? rec.pending : null
}

export class TopupFlow {
  busy = $state(false)
  failure = $state('')
  /** Наименьшая сумма кассы из отказа сервера, копейки. 0: отказ был не о сумме. */
  min = $state(0)
  /** Ручная касса: реквизиты на экране. */
  manual = $state<TopupResponse | null>(null)
  /** Согласие на автоплатёж и условия, которые абонент видит до оплаты. */
  agree = $state(false)
  terms = $state('')
  /** Сумма списания из условий: уходит с согласием, сервер сверяет её с текущей. 0: условий ещё нет. */
  termsAmount = $state(0)
  #d: ModelDeps

  constructor(d: ModelDeps) {
    this.#d = d
  }

  /** Условия автоплатежа для выбора тарифа; без выбора условий нет. */
  loadTerms(choice: { tariff_id: number; days: number } | null): void {
    this.terms = ''
    this.termsAmount = 0
    if (!choice) return
    this.#d.ep.recurringTerms(choice.tariff_id, choice.days).then(
      (r) => {
        this.terms = r.text
        this.termsAmount = r.amount
      },
      () => {},
    )
  }

  /** Касса недоступна: идёт запрос или галка автоплатежа стоит, а касса его не умеет. */
  gatewayOff(me: MeResponse, name: string): boolean {
    return this.busy || (this.agree && !me.recurring.gateways.includes(name))
  }

  /** Счёт в кассе на amount копеек. В браузере окно оплаты открывается тут же, до ответа сервера, иначе его
   * блокирует Safari. Stars открываются окном Telegram, ручная касса показывает реквизиты. */
  async create(gateway: string, amount: number, choice: { tariff_id: number; days: number; trial: boolean } | null): Promise<void> {
    const { ep, router, tg, win } = this.#d
    this.busy = true
    this.failure = ''
    this.min = 0
    const popup = openPopup(tg, win)
    let used = false
    try {
      const auto = this.agree && choice && this.termsAmount > 0 ? { agree: true, amount: this.termsAmount, tariff_id: choice.tariff_id, days: choice.days, trial: choice.trial } : undefined
      const r = auto ? await ep.topup(gateway, amount, auto) : await ep.topup(gateway, amount)
      if (r.invoice_link && tg) {
        const status = await openInvoice(tg, r.invoice_link)
        if (status === 'paid' || status === 'pending') router.go(`/pay/${r.payment_id}`)
        else if (status === 'failed') this.failure = get(this.#d.t)('app.pay_failed')
      } else if (r.url) {
        used = true
        finishPopup(popup, tg, win, r.url)
        router.go(`/pay/${r.payment_id}`)
      } else if (r.details) {
        this.manual = r
      } else {
        router.go(`/pay/${r.payment_id}`)
      }
    } catch (e) {
      this.failure = this.#text(e)
      if (e instanceof ApiError && e.limit) this.min = e.limit.min
    } finally {
      if (!used) closePopup(popup)
      this.busy = false
    }
  }

  #text(e: unknown): string {
    const t = get(this.#d.t)
    if (e instanceof ApiError && e.limit) {
      const lang = langOf(get(this.#d.me))
      return t('app.topup_limits', { min: money(t, e.limit.min, lang), max: e.limit.max > 0 ? money(t, e.limit.max, lang) : t('app.unlimited') })
    }
    return failText(e, t)
  }
}
