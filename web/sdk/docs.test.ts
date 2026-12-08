import { readFileSync } from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'
import { METHODS } from '../src/app/design/protocol'
import type { EventName } from '../src/app/design/wire'

// Документ для разработчика своего дизайна (docs/design-sdk.md) описывает все методы, события и коды ошибок моста.
// Тесты идут из web/ (корень Vite), документ лежит в docs/ рядом.
const doc = readFileSync(path.resolve(process.cwd(), '../docs/design-sdk.md'), 'utf8')
const starter = readFileSync(path.resolve(process.cwd(), '../examples/design-starter/README.md'), 'utf8')

/** События дизайну. Новое событие без строки здесь не соберётся: тип требует все имена. */
const EVENTS = { me: 1, theme: 1, insets: 1, viewport: 1, back: 1, main: 1, pay: 1, visible: 1, texts: 1 } satisfies Record<Exclude<EventName, 'init'>, 1>

describe('docs/design-sdk.md', () => {
  it('каждый метод моста описан', () => {
    for (const m of Object.keys(METHODS)) expect(doc, m).toContain('`' + m + '`')
  })

  it('каждое событие описано', () => {
    for (const ev of Object.keys(EVENTS)) expect(doc, ev).toContain('`' + ev + '`')
  })

  it('коды ошибок моста и архива описаны', () => {
    // Коды моста берутся из ядра: новый код E70xx без строки в документе тест не пропустит.
    const core = readFileSync(path.resolve(process.cwd(), '../core/errors_design.go'), 'utf8')
    const bridge = [...core.matchAll(/newErr\("(E70[0-4]\d)"/g)].map((m) => m[1]!)
    expect(bridge).toContain('E7010')
    const codes = [...bridge, 'E7050', 'E7051', 'E7060', 'E7061', 'E7062', 'E7063', 'E7064']
    for (const c of codes) expect(doc, c).toContain('`' + c + '`')
    expect(doc).not.toMatch(/`(no_host|offline)`/)
  })

  // Документ и README шаблона публичные: без длинных тире и без слов, которых владелец не пишет на публике.
  it('публичный текст без длинных тире и запретных слов', () => {
    for (const text of [doc, starter]) {
      expect(text).not.toContain('\u2014')
      expect(text).not.toMatch(/обход\S* блокиров|(^|[^А-Яа-яЁё])РФ([^А-Яа-яЁё]|$)/i)
    }
  })
})
