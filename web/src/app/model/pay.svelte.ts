// Статус платежа: опрос сервера раз в every мс до limit мс. Сервер сам сверяет платёж с кассой. Обрыв связи
// не останавливает опрос, отказ сервера останавливает.
import { ApiError } from '../../lib/api'
import type { PaymentResponse } from '../../lib/types.gen'
import type { ModelDeps } from './deps'

/** Платёж кончился неудачей: истёк, отклонён или возвращён. */
export function paymentLost(p: PaymentResponse | null): boolean {
  return !!p && (p.status === 'expired' || p.status === 'failed' || p.status === 'refunded')
}

export class PaymentWatch {
  payment = $state<PaymentResponse | null>(null)
  /** Отказ сервера текстом с кодом. */
  failure = $state('')
  /** Ждать больше нечего, а итога нет: ключ текста почему. Предел ожидания вышел или платёж ушёл на проверку. */
  gaveUp = $state<'' | 'app.pay_gave_up' | 'app.pay_review'>('')
  /** Последний опрос не дошёл до сервера. */
  offline = $state(false)
  #d: Pick<ModelDeps, 'ep' | 'me'>
  #id = 0
  #every = 0
  #limit = 0
  #timer: ReturnType<typeof setTimeout> | undefined
  #alive = false
  #startedAt = 0

  constructor(d: Pick<ModelDeps, 'ep' | 'me'>) {
    this.#d = d
  }

  /** Начать опрос платежа id: пауза every мс, предел ожидания limit мс. */
  start(id: number, every: number, limit: number): void {
    this.#id = id
    this.#every = every
    this.#limit = limit
    this.#alive = true
    this.#startedAt = Date.now()
    void this.#poll()
  }

  stop(): void {
    this.#alive = false
    clearTimeout(this.#timer)
  }

  async #poll(): Promise<void> {
    if (!this.#alive) return
    try {
      const p = await this.#d.ep.payment(this.#id)
      this.payment = p
      this.offline = false
      if (p.status === 'paid') {
        void this.#d.me.refresh()
        return
      }
      if (p.status === 'review') this.gaveUp = 'app.pay_review'
      if (p.status !== 'pending') return
    } catch (e) {
      if (e instanceof ApiError) {
        this.failure = `${e.message} (${e.code})`
        return
      }
      this.offline = true
    }
    if (Date.now() - this.#startedAt >= this.#limit) {
      this.gaveUp = 'app.pay_gave_up'
      return
    }
    this.#timer = setTimeout(() => void this.#poll(), this.#every)
  }
}
