// Промокод: код без пробелов по краям, результат (деньги или дни) или ошибка с кодом. После успеха главная
// перечитывается: баланс или срок уже другие.
import { get } from 'svelte/store'
import type { PromoResponse } from '../../lib/types.gen'
import type { ModelDeps } from './deps'
import { failText } from './fail'

export class PromoFlow {
  code = $state('')
  busy = $state(false)
  failure = $state('')
  result = $state<PromoResponse | null>(null)
  #d: Pick<ModelDeps, 'ep' | 'me' | 't'>

  constructor(d: Pick<ModelDeps, 'ep' | 'me' | 't'>) {
    this.#d = d
  }

  /** Код можно отправить: не пустой и запрос не идёт. */
  get ready(): boolean {
    return !this.busy && this.code.trim() !== ''
  }

  async apply(): Promise<void> {
    if (!this.ready) return
    this.busy = true
    this.failure = ''
    this.result = null
    try {
      this.result = await this.#d.ep.promo(this.code.trim())
      this.code = ''
      await this.#d.me.refresh()
    } catch (e) {
      this.failure = failText(e, get(this.#d.t))
    } finally {
      this.busy = false
    }
  }
}
