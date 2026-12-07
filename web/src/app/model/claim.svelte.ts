// Получение подарка: ссылка или код из сообщения друга, без пробелов по краям. После успеха главная перечитывается.
import { get } from 'svelte/store'
import type { GiftClaimResponse } from '../../lib/types.gen'
import type { ModelDeps } from './deps'
import { failText } from './fail'

export class ClaimFlow {
  code = $state('')
  busy = $state(false)
  failure = $state('')
  result = $state<GiftClaimResponse | null>(null)
  #d: Pick<ModelDeps, 'ep' | 'me' | 't'>

  constructor(d: Pick<ModelDeps, 'ep' | 'me' | 't'>) {
    this.#d = d
  }

  /** Можно отправить: поле не пустое и запрос не идёт. */
  get ready(): boolean {
    return !this.busy && this.code.trim() !== ''
  }

  async claim(): Promise<void> {
    if (!this.ready) return
    this.busy = true
    this.failure = ''
    try {
      this.result = await this.#d.ep.giftClaim(this.code.trim())
      this.code = ''
      await this.#d.me.refresh()
    } catch (e) {
      this.failure = failText(e, get(this.#d.t))
    } finally {
      this.busy = false
    }
  }
}
