// Копирование в буфер с отметкой «Скопировано» на 2 секунды. С Telegram вибрация: успех или отказ.
import { haptic, type TgWebApp } from '../../lib/telegram'

export class Copier {
  copied = $state(false)
  #win: Window
  #tg: TgWebApp | null
  #ok: 'light' | 'success'

  /** tg null: без вибрации. ok: вибрация удачного копирования. */
  constructor(win: Window, tg: TgWebApp | null, ok: 'light' | 'success' = 'success') {
    this.#win = win
    this.#tg = tg
    this.#ok = ok
  }

  async copy(text: string): Promise<void> {
    try {
      await this.#win.navigator.clipboard.writeText(text)
      haptic(this.#tg, this.#ok)
      this.copied = true
      setTimeout(() => (this.copied = false), 2000)
    } catch {
      this.copied = false // буфер закрыт: текст виден на экране
      haptic(this.#tg, 'error')
    }
  }
}

/** Адрес без схемы для узкой строки. */
export function shortUrl(url: string): string {
  return url.replace(/^https?:\/\//, '')
}
