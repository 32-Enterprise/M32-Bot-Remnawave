// Подписка: автопродление, автоплатёж, отмена ждущей смены тарифа, докупка трафика и устройства, новая ссылка.
// Действие с деньгами идёт с ключом повтора: при обрыве связи нажатие повторяется с тем же ключом. После действия
// главная перечитывается. Не хватает денег: сумма недостачи для «Пополнить на разницу». Цена изменилась (E3016):
// главная перечитывается, на экране новая цена для подтверждения.
import { get } from 'svelte/store'
import { actionKey, withKey, type ActionKey } from '../../lib/actionKey'
import { ApiError } from '../../lib/api'
import type { ModelDeps } from './deps'
import { failText } from './fail'

export class SubActions {
  /** Что ждёт второго нажатия: 'cancel' (отмена смены), 'revoke' (новая ссылка), 'all' (выйти везде). */
  asking = $state('')
  busy = $state(false)
  failure = $state('')
  /** Сколько не хватило на балансе, копейки. */
  missing = $state(0)
  #d: Pick<ModelDeps, 'ep' | 'me' | 't'>
  #keys: Record<string, ActionKey> = {}

  constructor(d: Pick<ModelDeps, 'ep' | 'me' | 't'>) {
    this.#d = d
  }

  autorenew(on: boolean): Promise<void> {
    return this.#run(() => this.#d.ep.autorenew(on))
  }

  confirmAutopay(tariffId: number, amount: number): Promise<void> {
    return this.#run(() => this.#d.ep.recurringConfirm(tariffId, amount))
  }

  autopayOff(): Promise<void> {
    return this.#run(() => this.#d.ep.recurringOff())
  }

  cancelPlan(): Promise<void> {
    return this.#run(() => withKey(this.#key('cancel'), (k) => this.#d.ep.cancelPlan(k)))
  }

  /** Докупка пакета трафика по цене, которую человек видел на экране (addons.traffic). */
  buyTraffic(gb: number, price: number): Promise<void> {
    return this.#run(() => withKey(this.#key('traffic' + gb), (k) => this.#d.ep.buyTraffic(gb, price, k)))
  }

  /** Докупка устройства по цене, которую человек видел на экране (addons.device_price). */
  buyDevice(price: number): Promise<void> {
    return this.#run(() => withKey(this.#key('device'), (k) => this.#d.ep.buyDevice(price, k)))
  }

  revokeLink(): Promise<void> {
    return this.#run(() => this.#d.ep.revokeLink())
  }

  #key(name: string): ActionKey {
    return (this.#keys[name] ??= actionKey())
  }

  async #run(action: () => Promise<unknown>): Promise<void> {
    if (this.busy) return
    this.busy = true
    this.failure = ''
    this.missing = 0
    try {
      await action()
      this.asking = ''
      await this.#d.me.refresh()
    } catch (e) {
      if (e instanceof ApiError && e.money) this.missing = e.money.missing
      this.failure = failText(e, get(this.#d.t))
      if (e instanceof ApiError && e.code === 'E3016') await this.#d.me.refresh()
    } finally {
      this.busy = false
    }
  }
}
