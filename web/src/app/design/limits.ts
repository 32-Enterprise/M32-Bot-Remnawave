// Пределы моста своего дизайна: частота сообщений, ждущие запросы, рукопожатия. Дизайн, который шлёт запросы
// циклом, получает отказ частоты, а страница и сессия абонента работают дальше.

export const RATE = { perSecond: 30, burst: 60 }
export const MAX_PENDING = 16
export const HANDSHAKES = { max: 5, windowMs: 60_000 }

/** Ведро жетонов: perSecond в секунду, не больше burst сразу. */
export function bucket(perSecond: number, burst: number, now: () => number) {
  let tokens = burst
  let at = now()
  return {
    take(): boolean {
      const t = now()
      tokens = Math.min(burst, tokens + ((t - at) / 1000) * perSecond)
      at = t
      if (tokens < 1) return false
      tokens -= 1
      return true
    },
  }
}

/** Не больше max событий за последние windowMs мс. */
export function windowed(max: number, windowMs: number, now: () => number) {
  const hits: number[] = []
  return {
    take(): boolean {
      const t = now()
      while (hits.length > 0 && t - hits[0]! >= windowMs) hits.shift()
      if (hits.length >= max) return false
      hits.push(t)
      return true
    },
  }
}
