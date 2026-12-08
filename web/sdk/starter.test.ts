import { readFileSync } from 'node:fs'
import path from 'node:path'
import ts from 'typescript'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as sdk from './worker-design'

// Шаблон своего дизайна (examples/design-starter) на SDK в режиме примера: как у разработчика, который открыл
// index.html в браузере. Шаблон без сборщика, поэтому app.js запускается как есть с SDK в window.WorkerDesign.
// Тесты идут из web/ (корень Vite), шаблон лежит рядом с ним.
const dir = path.resolve(process.cwd(), '../examples/design-starter')
const appJs = path.join(dir, 'design/app.js')
const flush = async () => {
  for (let i = 0; i < 4; i++) await new Promise((r) => setTimeout(r, 0))
}

let fetchSpy: ReturnType<typeof vi.spyOn>
beforeEach(() => {
  fetchSpy = vi.spyOn(globalThis, 'fetch')
  document.body.innerHTML = '<main id="app"></main>'
  ;(window as unknown as { WorkerDesign: typeof sdk }).WorkerDesign = sdk
})
afterEach(() => {
  document.body.innerHTML = ''
  document.documentElement.removeAttribute('data-theme')
  document.documentElement.removeAttribute('style')
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

async function start() {
  new Function(readFileSync(appJs, 'utf8'))()
  await flush()
  const app = document.getElementById('app')!
  const plate = document.querySelector('worker-design-sample')!.shadowRoot!
  const click = async (root: ParentNode, text: string) => {
    const b = [...root.querySelectorAll('button')].find((x) => x.textContent === text)
    expect(b, text).toBeDefined()
    b!.click()
    await flush()
  }
  return { app, state: (label: string) => click(plate, label), press: (text: string) => click(app, text) }
}

describe('шаблон своего дизайна на примере', () => {
  it('главная во всех состояниях подписки', async () => {
    const s = await start()
    expect(s.app.textContent).toContain('Подписка активна')
    expect(s.app.textContent).toContain('Стандарт')
    await s.state('Кончается')
    expect(s.app.textContent).toContain('Подписка скоро закончится')
    await s.state('Кончилась')
    expect(s.app.textContent).toContain('Подписка закончилась')
    await s.state('Нет подписки')
    expect(s.app.textContent).toContain('Подписки пока нет')
    expect(s.app.textContent).toContain('Попробовать бесплатно')
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('тарифы и покупка, устройства, подключение', async () => {
    const ask = vi.fn(() => true)
    vi.stubGlobal('confirm', ask)
    const s = await start()
    await s.state('Нет подписки')
    await s.press('Тарифы')
    expect(s.app.querySelectorAll('.period').length).toBeGreaterThan(1)
    ;(s.app.querySelector('.period') as HTMLButtonElement).click()
    await flush()
    await s.press('Купить')
    expect(s.app.textContent).toContain('Подписка активна')
    expect(s.app.textContent).toContain('Оплачено')

    await s.press('Устройства')
    expect(s.app.querySelectorAll('.list li')).toHaveLength(2)
    await s.press('Удалить')
    expect(s.app.querySelectorAll('.list li')).toHaveLength(1)
    expect(ask).toHaveBeenCalledTimes(1)

    await s.press('Назад')
    await s.press('Подключение')
    expect((s.app.querySelector('input') as HTMLInputElement).value).toMatch(/^https:\/\//)
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('тексты Worker в примере настоящие: ни одного сырого ключа на всех экранах и во всех состояниях', async () => {
    vi.stubGlobal('confirm', () => true)
    const s = await start()
    const raw = /(^|[^\w.])(app|err)\.[a-z0-9_]+/
    const seen: string[] = []
    const look = () => {
      seen.push(s.app.textContent ?? '')
      expect(s.app.textContent).not.toMatch(raw)
    }
    for (const state of ['Активна', 'Кончается', 'Кончилась', 'Нет подписки']) {
      await s.state(state)
      look()
      for (const screen of ['Тарифы', 'Устройства', 'Подключение']) {
        const b = [...s.app.querySelectorAll('button')].find((x) => x.textContent === screen)
        if (!b) continue
        b.click()
        await flush()
        look()
        await s.press('Назад')
      }
    }
    // Тексты Worker по умолчанию: те же, что во встроенных видах.
    expect(seen.join(' ')).toContain('Подключить')
    expect(seen.join(' ')).toContain('Ссылка подписки')
  })

  it('app.js проходит проверку типов по worker-design.d.ts, как в редакторе', () => {
    const p = ts.createProgram([appJs], {
      allowJs: true,
      checkJs: true,
      noEmit: true,
      strict: true,
      target: ts.ScriptTarget.ES2022,
      module: ts.ModuleKind.ESNext,
      moduleResolution: ts.ModuleResolutionKind.Bundler,
      lib: ['lib.es2022.d.ts', 'lib.dom.d.ts', 'lib.dom.iterable.d.ts'],
      types: [],
    })
    const text = ts.formatDiagnostics(ts.getPreEmitDiagnostics(p), { getCanonicalFileName: (f) => f, getCurrentDirectory: () => dir, getNewLine: () => '\n' })
    expect(text).toBe('')
  })
})
