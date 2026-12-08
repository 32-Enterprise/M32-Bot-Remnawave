import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { BRIDGE_KEYS } from '../src/app/design/protocol'
import { SDK_TEXTS } from './texts'

// Тексты, которые SDK держит у себя, совпадают с текстами кабинета по умолчанию: golden ответа /api/app/texts.
const server = (lang: string): Record<string, string> =>
  (JSON.parse(readFileSync(path.resolve(process.cwd(), `../api/testdata/texts_${lang}_app.json`), 'utf8')) as { texts: Record<string, string> }).texts

describe('тексты SDK', () => {
  it('те же, что отдаёт сервер по умолчанию', () => {
    for (const [lang, dict] of Object.entries(SDK_TEXTS)) {
      const want = server(lang)
      for (const [k, v] of Object.entries(dict)) expect(v, `${lang} ${k}`).toBe(want[k])
    }
  })

  it('каждый ключ wd.t из шаблона и документа есть в наборе примера', () => {
    const files = ['../examples/design-starter/design/app.js', '../docs/design-sdk.md'].map((f) => readFileSync(path.resolve(process.cwd(), f), 'utf8'))
    const keys = files.flatMap((f) => [...f.matchAll(/\bt\('([a-z]+\.[a-z0-9_]+)'/g)].map((m) => m[1]!))
    expect(keys.length).toBeGreaterThan(10)
    for (const k of keys) expect(SDK_TEXTS.ru[k], k).toBeTruthy()
  })

  it('ключи текстов у кодов моста те же, что в ядре', () => {
    const core = readFileSync(path.resolve(process.cwd(), '../core/errors_design.go'), 'utf8')
    const pairs = [...core.matchAll(/newErr\("(E70[0-4]\d)", "([a-z_.]+)"/g)].map((m) => [m[1]!, m[2]!])
    expect(Object.fromEntries(pairs)).toEqual(BRIDGE_KEYS)
  })

  it('отказ подключения есть на обоих языках', () => {
    expect(SDK_TEXTS.ru['err.bridge_no_host']).toBeTruthy()
    expect(SDK_TEXTS.en['err.bridge_no_host']).toBeTruthy()
  })
})
