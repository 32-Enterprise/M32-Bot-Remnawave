// Подарок: оплата с баланса по цене с экрана, одноразовая ссылка, показ ссылки незабранного подарка заново и возврат
// денег за него. Ключ повтора оплаты по тарифу, сроку и цене, как у покупки себе.
import { get } from 'svelte/store'
import { actionKey, withKey } from '../../lib/actionKey'
import { ApiError } from '../../lib/api'
import { money } from '../../lib/texts'
import type { GiftBuyResponse, GiftsResponse, TariffsResponse } from '../../lib/types.gen'
import type { DataLoader, Loader } from '../../lib/view'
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
  #gifts: DataLoader<GiftsResponse>
  #tariffs: Loader<TariffsResponse> | null
  #key = actionKey()
  // Тариф, срок и цена, с которыми ушёл текущий ключ: повтор после обрыва идёт с ним, другой выбор с новым.
  #keyFor = ''

  /** tariffs это список, из которого экран берёт цену: после E3016 он перечитывается. */
  constructor(d: ModelDeps, gifts: DataLoader<GiftsResponse>, tariffs: Loader<TariffsResponse> | null = null) {
    this.#d = d
    this.#gifts = gifts
    this.#tariffs = tariffs
  }

  /** Покупка подарка по цене, которую видел абонент. Не хватает денег: пополнение на разницу. Цена изменилась:
   * сервер ничего не списал, список тарифов перечитывается, и экран показывает новую цену. */
  async pay(tariffId: number, days: number, price: number): Promise<void> {
    const { ep, me, router } = this.#d
    const what = `${tariffId}:${days}:${price}`
    if (what !== this.#keyFor) this.#key.reset()
    this.#keyFor = what
    this.busy = true
    this.failure = ''
    try {
      this.bought = await withKey(this.#key, (k) => ep.giftBuy(tariffId, days, price, k))
      await me.refresh()
      void this.#gifts.reload()
    } catch (e) {
      if (e instanceof ApiError && e.money) {
        router.go(`/topup/${e.money.missing}`)
      } else {
        this.failure = failText(e, get(this.#d.t))
        if (e instanceof ApiError && e.code === 'E3016') await this.#tariffs?.refresh()
      }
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

  /** Возврат незабранного подарка: деньги на баланс, ссылка перестаёт работать. Пока идёт возврат, второе нажатие
   * запроса не шлёт. После возврата подарок в списке сразу «вернулся на баланс» и без кнопок, а сам список
   * перечитывается тихо. */
  async giveBack(id: number): Promise<void> {
    if (this.busy) return
    const t = get(this.#d.t)
    this.busy = true
    this.failure = ''
    this.returned = ''
    try {
      const r = await this.#d.ep.giftCancel(id)
      this.refunded = r.refunded
      this.returned = money(t, r.refunded, langOf(get(this.#d.me)))
      this.#markReturned(id)
      await this.#d.me.refresh()
      void this.#gifts.refresh()
    } catch (e) {
      this.failure = failText(e, t)
    } finally {
      this.busy = false
    }
  }

  /** Подарок id в показанном списке становится возвращённым, не дожидаясь, пока список перечитается. */
  #markReturned(id: number): void {
    const v = get(this.#gifts)
    if (v.status !== 'ready') return
    this.#gifts.set({ gifts: v.data.gifts.map((g) => (g.id === id ? { ...g, status: 'refunded' } : g)) })
  }
}
