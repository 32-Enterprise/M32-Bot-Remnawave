// Хранилище своего дизайна: в песочнице у фрейма нет localStorage, поэтому дизайн хранит свои мелочи (выбранная
// вкладка, закрытая подсказка) через мост в localStorage страницы под своим ключом. До 50 ключей по 2 КБ.

export const STORE_KEYS = 50

export interface KeyStore {
  get(key: string): string | null
  /** null удаляет ключ. false: ключей уже STORE_KEYS. */
  set(key: string, value: string | null): boolean
}

type Backing = Pick<Storage, 'getItem' | 'setItem'> | null

/** Хранилище под ключом name (свой у каждого дизайна). Нет localStorage или он полон: живёт в памяти страницы. */
export function designStorage(backing: Backing, name: string): KeyStore {
  // Map, а не объект: ключ __proto__ из дизайна не трогает прототип.
  const data = new Map<string, string>()
  try {
    const raw: unknown = JSON.parse(backing?.getItem(name) ?? '{}')
    if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
      for (const [k, v] of Object.entries(raw)) if (typeof v === 'string' && data.size < STORE_KEYS) data.set(k, v)
    }
  } catch {
    data.clear()
  }
  const save = () => {
    try {
      backing?.setItem(name, JSON.stringify(Object.fromEntries(data)))
    } catch {
      // хранилище закрыто или полно: значения живут до закрытия страницы
    }
  }
  return {
    get: (key) => data.get(key) ?? null,
    set(key, value) {
      if (value === null) data.delete(key)
      else if (!data.has(key) && data.size >= STORE_KEYS) return false
      else data.set(key, value)
      save()
      return true
    },
  }
}
