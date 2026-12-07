// Устройства: подписи строки и действия над списком. Удаление одного и сброс всех просят второе нажатие,
// список перечитывается после ответа сервера.
import { get } from 'svelte/store'
import type { Translate } from '../../lib/texts'
import type { DeviceView, DevicesResponse, MeResponse } from '../../lib/types.gen'
import type { Loader, View } from '../../lib/view'
import type { ModelDeps } from './deps'
import { failText } from './fail'

/** Заголовок строки: своё имя, модель или платформа. */
export function deviceTitle(d: DeviceView): string {
  return d.name || d.model || d.platform || '?'
}

/** Когда подключалось: сегодня, вчера или N дней назад; пусто, если панель не сказала. */
export function deviceSeen(d: DeviceView, t: Translate): string {
  if (d.seen_days === null) return ''
  if (d.seen_days === 0) return t('app.devices_seen_today')
  if (d.seen_days === 1) return t('app.devices_seen_yesterday')
  return t('app.devices_seen_days', { n: d.seen_days })
}

/** Подпись под заголовком: платформа (если её нет в заголовке), приложение и когда подключалось. */
export function deviceDetails(d: DeviceView, t: Translate): string {
  return [d.platform !== deviceTitle(d) ? d.platform : '', d.app, deviceSeen(d, t)].filter(Boolean).join(' · ')
}

/** Предел устройств подписки; 0 без подписки или без лимита. */
export function deviceLimit(me: View<MeResponse>): number {
  return me.status === 'ready' && me.data.sub ? me.data.sub.devices : 0
}

/** Действия над списком устройств. Что ждёт второго нажатия: hwid устройства, 'all' для сброса или ничего. */
export class DevicesFlow {
  asking = $state('')
  /** Устройство, которому сейчас задают имя, и набранный текст. */
  editing = $state('')
  draft = $state('')
  busy = $state(false)
  failure = $state('')
  #d: ModelDeps
  #list: Loader<DevicesResponse>

  constructor(d: ModelDeps, list: Loader<DevicesResponse>) {
    this.#d = d
    this.#list = list
  }

  /** Спросить подтверждение удаления: hwid или 'all'. Правка имени закрывается. */
  ask(what: string): void {
    this.asking = what
    this.editing = ''
  }

  rename(d: DeviceView): void {
    this.editing = d.hwid
    this.draft = d.name
    this.asking = ''
  }

  cancelRename(): void {
    this.editing = ''
  }

  remove(hwid: string): Promise<void> {
    return this.#run(() => this.#d.ep.deleteDevice(hwid))
  }

  resetAll(): Promise<void> {
    return this.#run(() => this.#d.ep.resetDevices())
  }

  saveName(hwid: string): Promise<void> {
    return this.#run(async () => {
      await this.#d.ep.renameDevice(hwid, this.draft)
      this.editing = ''
    })
  }

  async #run(action: () => Promise<unknown>): Promise<void> {
    this.busy = true
    this.failure = ''
    try {
      await action()
      this.asking = ''
      await this.#list.refresh()
    } catch (e) {
      this.failure = failText(e, get(this.#d.t))
    } finally {
      this.busy = false
    }
  }
}
