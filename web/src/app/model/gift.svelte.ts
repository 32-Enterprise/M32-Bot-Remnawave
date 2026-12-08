// Подарок: оплата с баланса, одноразовая ссылка, показ ссылки незабранного подарка заново и возврат денег за него.
import { get } from 'svelte/store'
import { actionKey, withKey } from '../../lib/actionKey'
import { ApiError } from '../../lib/api'
import { money } from '../../lib/texts'
import type { GiftBuyResponse, GiftsResponse } from '../../lib/types.gen'
import type { Loader } from '../../lib/view'
import type { ModelDeps } from './deps'
import { failText, langOf } from './fail'

/** Ссылка на отправку подарка через Telegram. */
export function shareLink(link: string): string {
  return 'https://t.me/share/url?url=' + encodeURIComponent(link)
}

export class GiftFlow {
  busy = $state(false)
  failure = $state('')
  /** Купленный или показанный заново подарок: ссылка и код. */
  bought = $state<GiftBuyResponse | null>(null)
  /** Сколько вернулось на баланс за возвращённый подарок, текстом и в копейках. */
  returned = $state('')
  refunded = $state(0)
  #d: ModelDeps
  #gifts: Loader<GiftsResponse>
  #key = actionKey()

  constructor(d: ModelDeps, gifts: Loader<GiftsResponse>) {
    this.#d = d
    this.#gifts = gifts
  }

  /** Покупка подарка. Не хватает денег: пополнение на разницу. */
  async pay(tariffId: number, days: number): Promise<void> {
    const { ep, me, router } = this.#d
    this.busy = true
    this.failure = ''
    try {
      this.bought = await withKey(this.#key, (k) => ep.giftBuy(tariffId, days, k))
      await me.refresh()
      void this.#gifts.reload()
    } catch (e) {
      if (e instanceof ApiError && e.money) router.go(`/topup/${e.money.missing}`)
      else this.failure = failText(e, get(this.#d.t))
    } finally {
      this.busy = false
    }
  }

  /** Ссылка незабранного подарка показывается заново: код восстанавливает сервер. */
  async again(id: number): Promise<void> {
    this.failure = ''
    try {
      this.bought = await this.#d.ep.giftShow(id)
    } catch (e) {
      this.failure = failText(e, get(this.#d.t))
    }
  }

  /** Возврат незабранного подарка: деньги на баланс, ссылка перестаёт работать. */
  async giveBack(id: number): Promise<void> {
    const t = get(this.#d.t)
    this.failure = ''
    this.returned = ''
    try {
      const r = await this.#d.ep.giftCancel(id)
      this.refunded = r.refunded
      this.returned = money(t, r.refunded, langOf(get(this.#d.me)))
      await this.#d.me.refresh()
      void this.#gifts.reload()
    } catch (e) {
      this.failure = failText(e, t)
    }
  }
}
