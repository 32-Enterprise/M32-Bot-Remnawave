// Пробный период: бесплатный берётся сразу с главной, платный оплачивается с баланса за тариф после него.
import { get } from 'svelte/store'
import { actionKey, withKey } from '../../lib/actionKey'
import { ApiError } from '../../lib/api'
import { haptic } from '../../lib/telegram'
import type { ModelDeps } from './deps'
import { failText } from './fail'

/** Бесплатный пробный: запрос, обновлённая главная и экран подключения. Нужна подписка на канал: в channel ссылка
 * на канал, экран показывает её рядом с отказом. */
export class FreeTrial {
  busy = $state(false)
  failure = $state('')
  channel = $state('')
  #d: ModelDeps

  constructor(d: ModelDeps) {
    this.#d = d
  }

  async start(): Promise<void> {
    const { ep, me, router, tg } = this.#d
    this.busy = true
    this.failure = ''
    this.channel = ''
    haptic(tg, 'light')
    try {
      await ep.trial()
      await me.refresh()
      haptic(tg, 'success')
      router.go('/connect')
    } catch (e) {
      haptic(tg, 'error')
      this.failure = failText(e, get(this.#d.t))
      if (e instanceof ApiError && e.channel) this.channel = e.channel.url
    } finally {
      this.busy = false
    }
  }
}

/** Платный пробный: цена из предложения сервера, тариф и срок после него. Не хватает денег: выбор запомнил сервер,
 * главная перечитывается, дальше пополнение на разницу. Цена изменилась: главная перечитывается, на кнопке новая цена. */
export class PaidTrial {
  busy = $state(false)
  failure = $state('')
  #d: ModelDeps
  #key = actionKey()

  constructor(d: ModelDeps) {
    this.#d = d
  }

  async pay(tariffId: number, days: number, price: number): Promise<void> {
    const { ep, me, router } = this.#d
    this.busy = true
    this.failure = ''
    try {
      await withKey(this.#key, (k) => ep.paidTrial(tariffId, days, price, k))
      await me.refresh()
      router.go('/connect')
    } catch (e) {
      if (e instanceof ApiError && e.money) {
        // Выбор запомнил сервер: пополнение берёт его из свежей главной для галки автоплатежа.
        await me.refresh()
        router.go(`/topup/${e.money.missing}`)
      } else {
        this.failure = failText(e, get(this.#d.t))
        if (e instanceof ApiError && e.code === 'E3016') await me.refresh()
      }
    } finally {
      this.busy = false
    }
  }
}
