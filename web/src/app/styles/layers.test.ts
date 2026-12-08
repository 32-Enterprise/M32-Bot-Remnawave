import { describe, expect, it } from 'vitest'

// Виды кабинета только рисуют: данные и действия у всех видов одни, через общую модель (app/model), а она через
// ядро. Вид не ходит в API сам, не шлёт запросы и не считает деньги: иначе виды разойдутся по поведению.
// Мост своего дизайна (app/design) под тем же правилом: его методы зовут модель, а не API.
const files = import.meta.glob(['./**/*.svelte', './**/*.ts', '!./**/*.test.ts', '../design/**/*.svelte', '../design/**/*.ts', '!../design/**/*.test.ts'], {
  query: '?raw',
  eager: true,
  import: 'default',
}) as Record<string, string>

const banned: [RegExp, string][] = [
  [/\bep\s*\.\s*\w+\s*\(/, 'вызов API напрямую (ep.…): только через модель'],
  [/\bfetch\s*\(|XMLHttpRequest|sendBeacon/, 'свой запрос к серверу'],
  [/from\s+['"][./]*(?:\.\.\/)+(?:lib\/api|app\/endpoints|endpoints)['"]/, 'импорт клиента API'],
  [/\bep\s*[,}]\s*=\s*useApp\(\)|\{[^}]*\bep\b[^}]*\}\s*=\s*useApp\(\)/, 'вид берёт клиент API из контекста'],
]

describe('виды только рисуют', () => {
  it('в app/styles и app/design нет обращений к API в обход модели', () => {
    for (const [name, src] of Object.entries(files)) {
      for (const [re, why] of banned) expect(re.test(src), `${name}: ${why}`).toBe(false)
    }
  })

  it('сторож ловит обход и пропускает модель', () => {
    const hit = (src: string) => banned.some(([re]) => re.test(src))
    expect(hit('await ep.buy(1, 30)')).toBe(true)
    expect(hit("const r = await fetch('/api/app/me')")).toBe(true)
    expect(hit("import { request } from '../../../lib/api'")).toBe(true)
    expect(hit('const { ep, router } = useApp()')).toBe(true)
    expect(hit('const flow = new BuyFlow({ ...useApp(), t: useT() })')).toBe(false)
    expect(hit('const { router, tg } = useApp()')).toBe(false)
  })

  it('проверка видит файлы видов и моста', () => {
    expect(Object.keys(files).some((n) => n.endsWith('index.ts'))).toBe(true)
    expect(Object.keys(files)).toContain('../design/host.ts')
    expect(Object.keys(files)).toContain('../design/methods.ts')
  })
})
