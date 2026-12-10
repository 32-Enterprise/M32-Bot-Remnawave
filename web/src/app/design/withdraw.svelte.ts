// Лист Worker для заявки на вывод из своего дизайна. Дизайн называет сумму и реквизиты, а Worker сам спрашивает
// «Вывести N на •••• 1234?»: заявка уходит только из нажатия «Вывести» в листе. Ответ на запрос приходит, когда
// лист закрылся: после заявки ничего, до неё отказ E7005, после отказа сервера этот отказ.
import { get } from 'svelte/store'
import { bridgeFail, BridgeFail, watched } from '../model/bridge'
import type { ModelDeps } from '../model/deps'
import { WithdrawFlow } from '../model/withdraw.svelte'
import type { MethodParams } from './protocol'

export type WithdrawAsk = MethodParams['withdraw']

export class WithdrawSheet {
  ask = $state<WithdrawAsk | null>(null)
  busy = $state(false)
  failure = $state('')
  #d: ModelDeps
  #w: ReturnType<typeof watched> | null = null
  #flow: WithdrawFlow | null = null
  #shown: BridgeFail | null = null
  #done: ((r: BridgeFail | null) => void) | null = null

  constructor(d: ModelDeps) {
    this.#d = d
  }

  #fail(code: string) {
    return bridgeFail(code, get(this.#d.t))
  }

  /** Открыть лист. Уже открыт: E7003; кабинет не открыт: E7004. */
  open(ask: WithdrawAsk): Promise<void> {
    if (this.ask || get(this.#d.me).status !== 'ready') return Promise.reject(this.#fail(this.ask ? 'E7003' : 'E7004'))
    const w = (this.#w = watched(this.#d))
    this.#flow = new WithdrawFlow(w.d)
    this.#shown = null
    Object.assign(this, { ask, busy: false, failure: '' })
    return new Promise((resolve, reject) => {
      this.#done = (r) => (r ? reject(r) : resolve())
    })
  }

  /** Нажатие «Вывести»: заявка с ключом повтора. Отказ сервера остаётся в листе текстом с кодом. */
  async confirm(): Promise<void> {
    const ask = this.ask
    const w = this.#w
    const flow = this.#flow
    if (!ask || !w || !flow || this.busy) return
    this.busy = true
    this.failure = ''
    await flow.request(ask.amount, ask.details)
    if (this.#w !== w) return
    this.busy = false
    if (!flow.failure) return this.#close(null)
    this.#shown = w.failure()
    this.failure = flow.failure
  }

  /** Закрыть лист кнопкой или фоном: до заявки E7005, после отказа сервера этот отказ. */
  close(): void {
    if (this.ask && !this.busy) this.#close(this.#shown ?? this.#fail('E7005'))
  }

  #close(r: BridgeFail | null) {
    const done = this.#done
    Object.assign(this, { ask: null, busy: false, failure: '' })
    this.#done = null
    this.#w = null
    this.#flow = null
    done?.(r)
  }

  /** Страница уходит: ответ дизайну отказом отмены. */
  stop(): void {
    if (this.ask) this.#close(this.#fail('E7005'))
  }
}
