// Ключ повтора действия админки. Повтор того же запроса после обрыва связи несёт тот же ключ, и сервер не начислит
// деньги или дни второй раз. Ключ привязан к действию и телу запроса: админ поменял сумму, и это новое действие,
// а не повтор старого. Ответ сервера (успех или отказ) закрывает действие.
import { newKey } from '../lib/actionKey'

export interface RepeatKey {
  /** Ключ для действия с этим телом: тот же, пока сервер на него не ответил. */
  for(action: string, body: unknown): string
  /** Сервер ответил на это действие: следующее такое же нажатие это новое действие. */
  done(action: string, body: unknown): void
}

export function repeatKey(make: () => string = () => newKey()): RepeatKey {
  // Ключи действий без ответа сервера. Их немного: каждое нажатие с ответом своё стирает.
  const open = new Map<string, string>()
  const sig = (action: string, body: unknown) => action + '\n' + JSON.stringify(body)
  return {
    for(action, body) {
      const s = sig(action, body)
      let key = open.get(s)
      if (!key) {
        key = make()
        open.set(s, key)
      }
      return key
    },
    done(action, body) {
      open.delete(sig(action, body))
    },
  }
}
