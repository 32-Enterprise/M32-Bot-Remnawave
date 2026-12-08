import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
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

  it('отказ подключения есть на обоих языках', () => {
    expect(SDK_TEXTS.ru['err.bridge_no_host']).toBeTruthy()
    expect(SDK_TEXTS.en['err.bridge_no_host']).toBeTruthy()
  })
})
