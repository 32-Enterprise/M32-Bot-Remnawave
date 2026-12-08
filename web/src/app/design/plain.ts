// Простые данные для моста своего дизайна. Структурный клон пропускает циклы, Map, Date, Blob и объекты классов,
// а мост принимает только JSON-подобное: простые объекты (прототип Object или null), массивы, строки, конечные
// числа, булевы и null. Пределы держат разбор быстрым при любом входе.

export const LIMITS = {
  /** Вложенность объектов и массивов: сообщение это уровень 1. */
  depth: 6,
  /** Значений всего, включая само сообщение. */
  nodes: 2000,
  /** Знаков в строке и в ключе. */
  string: 4096,
} as const

const BAD_KEYS = new Set(['__proto__', 'constructor', 'prototype'])

/** Значение из простых данных в пределах LIMITS. Не бросает: всё, что бросило при чтении, тоже false. */
export function isPlain(v: unknown): boolean {
  let nodes = 0
  const walk = (x: unknown, depth: number): boolean => {
    if (++nodes > LIMITS.nodes) return false
    if (x === null || typeof x === 'boolean') return true
    if (typeof x === 'number') return Number.isFinite(x)
    if (typeof x === 'string') return x.length <= LIMITS.string
    if (typeof x !== 'object' || depth > LIMITS.depth) return false
    if (Array.isArray(x)) {
      if (Object.getPrototypeOf(x) !== Array.prototype || x.length >= LIMITS.nodes) return false
      for (let i = 0; i < x.length; i++) if (!walk(x[i], depth + 1)) return false
      return true
    }
    const proto: unknown = Object.getPrototypeOf(x)
    if (proto !== Object.prototype && proto !== null) return false
    for (const k of Object.keys(x)) {
      if (BAD_KEYS.has(k) || k.length > LIMITS.string || !walk((x as Record<string, unknown>)[k], depth + 1)) return false
    }
    return true
  }
  try {
    return walk(v, 1)
  } catch {
    return false
  }
}

/** Простой объект: не массив и не null. Зовётся после isPlain. */
export function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

/** Ключи объекта только из списка. */
export function onlyKeys(o: Record<string, unknown>, allowed: readonly string[]): boolean {
  return Object.keys(o).every((k) => allowed.includes(k))
}
