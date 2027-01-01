import { describe, expect, it } from 'vitest'
import { isPlain, LIMITS } from './plain'
import { METHODS, parseHello, parseMessage, type MethodName, type Schema } from './protocol'

const ok = (raw: unknown) => {
  const r = parseMessage(raw)
  if (!r.ok) throw new Error(`отказ ${r.code} для ${JSON.stringify(raw)}`)
  return r.req
}
const code = (raw: unknown) => {
  const r = parseMessage(raw)
  return r.ok ? 'ok' : r.code
}

/** Объект с ключом в нём самом, а не в прототипе: так приходит JSON.parse и структурный клон. */
const own = (key: string, v: unknown) => JSON.parse(`{${JSON.stringify(key)}: ${JSON.stringify(v)}}`) as Record<string, unknown>

function nest(depth: number): unknown {
  let v: unknown = 1
  for (let i = 0; i < depth; i++) v = { a: v }
  return v
}

describe('isPlain: только простые данные в пределах', () => {
  it('простые значения проходят', () => {
    for (const v of [null, true, 0, -1.5, '', 'x', [], {}, [1, 'a', null], { a: { b: [1, 2] } }, Object.create(null)]) expect(isPlain(v), JSON.stringify(v)).toBe(true)
  })

  it('чужие типы и плохие числа нет', () => {
    class Box {}
    const cyc: Record<string, unknown> = {}
    cyc.self = cyc
    for (const v of [undefined, NaN, Infinity, -Infinity, 1n, Symbol('s'), () => 1, new Date(), new Map(), new Set(), /x/, new Uint8Array(2), new Box(), cyc, [undefined], { a: undefined }]) {
      expect(isPlain(v), String(v)).toBe(false)
    }
  })

  it('глубина до 6 включительно', () => {
    expect(isPlain(nest(LIMITS.depth))).toBe(true)
    expect(isPlain(nest(LIMITS.depth + 1))).toBe(false)
  })

  it('узлов до 2000, строки до 4096, ключи __proto__, constructor, prototype нет', () => {
    expect(isPlain(new Array(LIMITS.nodes - 1).fill(0))).toBe(true)
    expect(isPlain(new Array(LIMITS.nodes).fill(0))).toBe(false)
    expect(isPlain('x'.repeat(LIMITS.string))).toBe(true)
    expect(isPlain('x'.repeat(LIMITS.string + 1))).toBe(false)
    expect(isPlain({ ['k'.repeat(LIMITS.string + 1)]: 1 })).toBe(false)
    for (const k of ['__proto__', 'constructor', 'prototype']) expect(isPlain(own(k, 1)), k).toBe(false)
  })

  it('разреженный массив огромной длины не перебирается', () => {
    const a: unknown[] = []
    a.length = 2 ** 31
    expect(isPlain(a)).toBe(false)
  })

  it('объект, который бросает при чтении, не роняет проверку', () => {
    const trap = new Proxy({}, { getPrototypeOf: () => { throw new Error('ловушка') } })
    expect(isPlain(trap)).toBe(false)
  })
})

describe('parseHello: рукопожатие дизайна', () => {
  it('своя форма с версией 1', () => {
    expect(parseHello({ wd: 'hello', v: [1], sdk: '1.0.0' })).toEqual({ wd: 'hello', v: [1], sdk: '1.0.0' })
    expect(parseHello({ wd: 'hello', v: [2, 1] })).toEqual({ wd: 'hello', v: [2, 1] })
  })

  it('чужое и не по форме: null', () => {
    for (const v of [
      null,
      'hello',
      { wd: 'welcome', v: [1] },
      { wd: 'hello' },
      { wd: 'hello', v: [] },
      { wd: 'hello', v: [1.5] },
      { wd: 'hello', v: '1' },
      { wd: 'hello', v: [1], sdk: 1 },
      { wd: 'hello', v: [1], extra: true },
      { wd: 'hello', v: new Array(9).fill(1) },
      { wd: 'hello', v: [1], sdk: 'x'.repeat(33) },
      { eventType: 'web_app_ready' },
    ]) {
      expect(parseHello(v), JSON.stringify(v)).toBeNull()
    }
  })
})

describe('parseMessage: запрос дизайна по порту', () => {
  it('методы без параметров: p нет или пустой объект', () => {
    expect(ok({ id: 1, m: 'me' })).toEqual({ id: 1, m: 'me' })
    expect(ok({ id: 2, m: 'tariffs', p: {} })).toEqual({ id: 2, m: 'tariffs', p: {} })
    expect(ok({ id: 2, m: 'tariffs', p: { gift: true } }).p).toEqual({ gift: true })
    expect(code({ id: 2, m: 'tariffs', p: { gift: 1 } })).toBe('E7002')
    expect(code({ id: 3, m: 'me', p: { x: 1 } })).toBe('E7002')
  })

  it('схема метода: числа, строки, выбор, вложенный объект', () => {
    expect(ok({ id: 1, m: 'buy', p: { tariff_id: 3, days: 30 } }).p).toEqual({ tariff_id: 3, days: 30 })
    // Срок, заведённый у тарифа, мост пропускает любой: предел срока держит ядро.
    expect(ok({ id: 1, m: 'buy', p: { tariff_id: 3, days: 36500 } }).p).toEqual({ tariff_id: 3, days: 36500 })
    expect(ok({ id: 1, m: 'promo', p: { code: 'SALE' } }).p).toEqual({ code: 'SALE' })
    expect(ok({ id: 1, m: 'deviceRename', p: { hwid: 'h1', name: '' } }).p).toEqual({ hwid: 'h1', name: '' })
    expect(ok({ id: 1, m: 'haptic', p: { kind: 'success' } }).p).toEqual({ kind: 'success' })
    expect(ok({ id: 1, m: 'ui', p: { back: true, main: { text: 'Купить', active: false } } }).p).toEqual({ back: true, main: { text: 'Купить', active: false } })
    expect(ok({ id: 1, m: 'ui', p: { main: null } }).p).toEqual({ main: null })
    expect(ok({ id: 1, m: 'storage.set', p: { key: 'tab', value: null } }).p).toEqual({ key: 'tab', value: null })
    expect(ok({ id: 1, m: 'topup', p: { amount: 50000 } }).p).toEqual({ amount: 50000 })
    expect(ok({ id: 1, m: 'withdraw', p: { amount: 100050, details: 'Карта 0000 0000 0000 1234' } }).p).toEqual({ amount: 100050, details: 'Карта 0000 0000 0000 1234' })
    expect(ok({ id: 1, m: 'withdrawCancel', p: { id: 3 } }).p).toEqual({ id: 3 })
  })

  it('не по схеме: E7002 с номером запроса', () => {
    const cases: unknown[] = [
      { id: 1, m: 'buy', p: { tariff_id: 0, days: 30 } },
      { id: 1, m: 'buy', p: { tariff_id: 1.5, days: 30 } },
      { id: 1, m: 'buy', p: { tariff_id: '1', days: 30 } },
      { id: 1, m: 'buy', p: { tariff_id: 1, days: 0 } },
      { id: 1, m: 'buy', p: { tariff_id: 1 } },
      // Своей цены у покупки нет: её берёт лист Worker у сервера.
      { id: 1, m: 'buy', p: { tariff_id: 1, days: 30, price: 10000 } },
      { id: 1, m: 'promo', p: { code: '' } },
      { id: 1, m: 'promo', p: { code: 'x'.repeat(65) } },
      { id: 1, m: 'haptic', p: { kind: 'heavy' } },
      { id: 1, m: 'ui', p: { main: { text: '' } } },
      { id: 1, m: 'ui', p: { main: { text: 'x', color: '#fff' } } },
      { id: 1, m: 'storage.get', p: { key: 'a b' } },
      { id: 1, m: 'autorenew', p: { on: 'yes' } },
      { id: 1, m: 'withdraw', p: { amount: 0, details: 'x' } },
      { id: 1, m: 'withdraw', p: { amount: 1.5, details: 'x' } },
      { id: 1, m: 'withdraw', p: { amount: 1_000_000_001, details: 'x' } },
      { id: 1, m: 'withdraw', p: { amount: 100, details: '' } },
      { id: 1, m: 'withdraw', p: { amount: 100, details: 'x'.repeat(201) } },
      { id: 1, m: 'withdraw', p: { amount: 100, details: 'x', key: 'k' } },
      { id: 1, m: 'withdrawCancel', p: { id: 0 } },
      { id: 1, m: 'buy', p: [1, 30] },
      { id: 1, m: 'buy', p: null },
    ]
    for (const c of cases) {
      const r = parseMessage(c)
      expect(r, JSON.stringify(c)).toEqual({ ok: false, id: 1, code: 'E7002' })
    }
  })

  it('метода нет: E7001 с номером запроса', () => {
    expect(parseMessage({ id: 7, m: 'openInvoice', p: { url: 'x' } })).toEqual({ ok: false, id: 7, code: 'E7001' })
    expect(parseMessage({ id: 7, m: 'toString' })).toEqual({ ok: false, id: 7, code: 'E7001' })
    expect(parseMessage({ id: 7, m: '__proto__' })).toEqual({ ok: false, id: 7, code: 'E7001' })
    expect(parseMessage({ id: 7 })).toEqual({ ok: false, id: 7, code: 'E7001' })
  })

  it('без номера или с плохим номером: отказ без номера', () => {
    for (const c of [{ m: 'me' }, { id: 0, m: 'me' }, { id: 2 ** 31, m: 'me' }, { id: '1', m: 'me' }, { id: 1.5, m: 'me' }, null, 'me', [1, 'me'], { id: 1, m: 'me', extra: 1 }]) {
      const r = parseMessage(c)
      expect(r.ok, JSON.stringify(c)).toBe(false)
      if (!r.ok) expect(r.id, JSON.stringify(c)).toBeNull()
    }
  })

  it('initData, токен, openInvoice, полный экран и цвета шапки мост не даёт', () => {
    for (const m of ['initData', 'token', 'openInvoice', 'requestFullscreen', 'expand', 'setHeaderColor', 'setBackgroundColor', 'openTelegramLink']) {
      expect(m in METHODS, m).toBe(false)
    }
  })
})

/** Генератор с зерном: один и тот же прогон на каждом запуске, упавший случай повторяется. */
function rng(seed: number) {
  let s = seed >>> 0
  const next = () => {
    s = (s + 0x6d2b79f5) >>> 0
    let t = s
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
  const int = (n: number) => Math.floor(next() * n)
  const pick = <T>(xs: readonly T[]): T => xs[int(xs.length)]!
  return { next, int, pick }
}

const NAMES = Object.keys(METHODS) as MethodName[]
const KEYS = ['id', 'm', 'p', 'tariff_id', 'days', 'code', 'hwid', 'name', 'on', 'kind', 'url', 'text', 'key', 'value', 'main', 'back', 'amount', 'gateway', 'id', '__proto__', 'constructor', 'x']

function gen(r: ReturnType<typeof rng>, depth: number): unknown {
  const k = r.int(depth > 7 ? 9 : 14)
  switch (k) {
    case 0:
      return r.pick([0, 1, -1, 30, 3660, 3661, 2 ** 31, 1.5, NaN, Infinity, -0, Number.MAX_SAFE_INTEGER])
    case 1:
      return r.pick(['', 'me', 'buy', 'x'.repeat(r.int(5000)), 'https://example.com', 'javascript:alert(1)', 'success'])
    case 2:
      return r.pick([true, false, null, undefined])
    case 3:
      return r.pick([1n, Symbol('s'), () => 0, new Date(0), new Map([[1, 2]]), new Set([1]), /x/, new Uint8Array(3)])
    case 4:
      return r.pick(NAMES)
    case 5: {
      const c: Record<string, unknown> = { a: 1 }
      c.b = c
      return c
    }
    case 6:
      return own(r.pick(['__proto__', 'constructor', 'prototype']), r.int(3))
    case 7:
      return Object.assign(Object.create({ inherited: 1 }), { id: 1, m: 'me' })
    case 8: {
      const a: unknown[] = []
      a.length = r.pick([0, 3, 2001, 2 ** 20])
      return a
    }
    case 9:
    case 10: {
      const o: Record<string, unknown> = {}
      for (let i = r.int(5); i > 0; i--) o[r.pick(KEYS)] = gen(r, depth + 1)
      return o
    }
    case 11:
      return Array.from({ length: r.int(4) }, () => gen(r, depth + 1))
    case 12:
      return { id: r.pick([1, 2, 0, 2 ** 31 - 1, -1, 1.5]), m: r.pick(NAMES), p: gen(r, depth + 1) }
    default:
      return valid(r)
  }
}

/** Запрос по схеме: часть прогонов должна проходить, иначе генератор проверяет только отказы. */
function valid(r: ReturnType<typeof rng>): unknown {
  const m = r.pick(NAMES)
  const p: Record<string, unknown> = {}
  for (const [name, f] of Object.entries(METHODS[m] as Schema)) {
    if (f.opt && r.int(2) === 0) continue
    if (f.t === 'int') p[name] = f.min + r.int(Math.min(f.max - f.min + 1, 100))
    else if (f.t === 'str') p[name] = 'a'.repeat(Math.max(f.min, 1))
    else if (f.t === 'bool') p[name] = r.int(2) === 0
    else if (f.t === 'enum') p[name] = r.pick(f.of)
    else if (f.t === 'nstr') p[name] = r.int(2) === 0 ? null : 'v'
    else p[name] = r.int(2) === 0 && f.nullable ? null : { text: 'Купить' }
  }
  return { id: 1 + r.int(1000), m, p }
}

describe('fuzz parseMessage и parseHello', () => {
  it('10 000 случайных значений: не бросает, принятое по схеме', () => {
    const r = rng(20261208)
    let accepted = 0
    for (let i = 0; i < 10_000; i++) {
      const v = gen(r, 0)
      let res: ReturnType<typeof parseMessage>
      try {
        res = parseMessage(v)
        parseHello(v)
      } catch (e) {
        throw new Error(`бросило на прогоне ${i}: ${String(e)}`)
      }
      if (!res.ok) continue
      accepted++
      const { req } = res
      expect(isPlain(req)).toBe(true)
      expect(Object.keys(req).every((k) => ['id', 'm', 'p'].includes(k))).toBe(true)
      expect(Number.isInteger(req.id) && req.id >= 1 && req.id < 2 ** 31).toBe(true)
      expect(NAMES).toContain(req.m)
      for (const key of Object.keys(req.p ?? {})) expect(Object.keys(METHODS[req.m])).toContain(key)
      // Принятое принимается снова тем же: проверка не зависит от того, откуда пришло значение.
      expect(parseMessage(structuredClone(req))).toEqual(res)
    }
    expect(accepted).toBeGreaterThan(500)
  })
})

describe('fuzz параметров заявки на вывод', () => {
  it('5 000 случайных сумм и реквизитов: принято только целое от 1 до 10^9 и строка 1..200', () => {
    const r = rng(20261210)
    const amounts: unknown[] = [0, 1, -1, 1.5, 1e9, 1e9 + 1, Number.NaN, Infinity, '100', null, 2 ** 53]
    const chars = ['a', 'я', ' ', '\n', '\u202e', '\u0000', '😀', '<', '"']
    let accepted = 0
    for (let i = 0; i < 5000; i++) {
      const amount = r.int(3) === 0 ? r.pick(amounts) : r.int(2_000_000_000) - 1000
      const details = r.int(10) === 0 ? r.pick([null, 7, undefined]) : Array.from({ length: r.int(260) }, () => r.pick(chars)).join('')
      const p: Record<string, unknown> = { amount, details }
      const res = parseMessage({ id: 1, m: 'withdraw', p })
      const want = typeof amount === 'number' && Number.isInteger(amount) && amount >= 1 && amount <= 1e9 && typeof details === 'string' && details.length >= 1 && details.length <= 200
      expect(res.ok, JSON.stringify(p)).toBe(want)
      if (res.ok) accepted++
    }
    expect(accepted).toBeGreaterThan(500)
  })
})
