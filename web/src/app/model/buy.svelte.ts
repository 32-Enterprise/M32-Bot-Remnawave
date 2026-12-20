// Покупка тарифа: расчёт суммы с балансом и оплата. Не хватает денег: выбор запоминает сервер, главная перечитывается,
// дальше пополнение на разницу. Цена изменилась между расчётом и нажатием: сервер ничего не списал, расчёт перечитывается.
import { get } from 'svelte/store'
import { actionKey, withKey } from '../../lib/actionKey'
import { ApiError } from '../../lib/api'
import type { PeriodView, QuoteResponse, TariffView } from '../../lib/types.gen'
import type { ModelDeps } from './deps'
import { failText } from './fail'

export type QuoteState = { view: 'loading' } | { view: 'ready'; q: QuoteResponse } | { view: 'error'; text: string }

/** Самая низкая цена тарифа, копейки: «от» в списке. */
export function cheapest(tr: TariffView): number {
  return Math.min(...tr.periods.map((p) => p.price))
}

/** Самая низкая цена среди всех тарифов, копейки: «Тарифы от …» на главной. Тарифов нет: null. */
export function lowestPrice(tariffs: TariffView[]): number | null {
  return tariffs.length > 0 ? Math.min(...tariffs.map(cheapest)) : null
}

/** Срок тарифа по числу дней. */
export function periodOf(tr: TariffView, days: number): PeriodView | undefined {
  return tr.periods.find((p) => p.days === days)
}

/** Сколько не хватает на балансе, копейки; 0: хватает. */
export function missing(price: number, balance: number): number {
  return Math.max(price - balance, 0)
}

export class BuyFlow {
  quote = $state<QuoteState>({ view: 'loading' })
  busy = $state(false)
  failure = $state('')
  #d: ModelDeps
  #key = actionKey()
  // Тариф, срок и цена, с которыми ушёл текущий ключ: повтор после обрыва идёт с ним, другой выбор с новым.
  #keyFor = ''
  #asked = 0

  constructor(d: ModelDeps) {
    this.#d = d
  }

  /** Расчёт для выбора. Выбор сменили, пока расчёт шёл: на экран попадает ответ последнего запроса, поздний
   * ответ для прежнего тарифа или срока его не перетирает. */
  async loadQuote(tariffId: number, days: number): Promise<void> {
    const n = ++this.#asked
    this.quote = { view: 'loading' }
    try {
      const q = await this.#d.ep.quote(tariffId, days)
      if (n === this.#asked) this.quote = { view: 'ready', q }
    } catch (e) {
      if (n === this.#asked) this.quote = { view: 'error', text: failText(e, get(this.#d.t)) }
    }
  }

  /** Покупка по цене расчёта. Второе нажатие, пока идёт первое, ничего не шлёт. */
  async pay(tariffId: number, days: number): Promise<void> {
    if (this.quote.view !== 'ready' || this.busy) return
    const { ep, me, router } = this.#d
    const price = this.quote.q.price
    const what = `${tariffId}:${days}:${price}`
    if (what !== this.#keyFor) this.#key.reset()
    this.#keyFor = what
    this.busy = true
    this.failure = ''
    try {
      const r = await withKey(this.#key, (k) => ep.buy(tariffId, days, price, k))
      await me.refresh()
      router.go(r.queued ? '/sub' : '/connect')
    } catch (e) {
      if (e instanceof ApiError && e.money) {
        // Выбор запомнил сервер: пополнение берёт его из свежей главной для галки автоплатежа.
        await me.refresh()
        router.go(`/topup/${e.money.missing}`)
      } else {
        const text = failText(e, get(this.#d.t))
        this.failure = text
        if (e instanceof ApiError && e.code === 'E3016') {
          await this.loadQuote(tariffId, days)
          this.failure = text
        }
      }
    } finally {
      this.busy = false
    }
  }
}
