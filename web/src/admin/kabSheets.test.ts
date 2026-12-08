import { afterEach, describe, expect, it } from 'vitest'
import { frameCss, frameSheets, withSheets } from './kabSheets'

const text = (s: CSSStyleSheet) => [...s.cssRules].map((r) => r.cssText).join('\n')

afterEach(() => {
  for (const el of document.head.querySelectorAll('style[data-test]')) el.remove()
})

function addStyle(css: string): HTMLStyleElement {
  const el = document.createElement('style')
  el.dataset.test = ''
  el.textContent = css
  document.head.append(el)
  return el
}

describe('стили кабинета в рамке телефона', () => {
  it('корень страницы кабинета (:root, html, body) это обёртка .kab', () => {
    const cases: [string, string][] = [
      [':root{--x:1}', '.kab{--x:1}'],
      ["html{background:var(--bg)}body{margin:0}", '.kab{background:var(--bg)}.kab{margin:0}'],
      [":root[data-style='aura'] .btn{color:red}", ".kab[data-style='aura'] .btn{color:red}"],
      [":root[data-style='aura'] body{letter-spacing:0}", ".kab[data-style='aura']{letter-spacing:0}"],
      [':root[data-theme=dark][data-style=aura] .tabbar .tab.on{a:b}', '.kab[data-theme=dark][data-style=aura] .tabbar .tab.on{a:b}'],
      ['@media (min-width:1px){body,.x{a:b}}', '@media (min-width:1px){.kab,.x{a:b}}'],
    ]
    for (const [from, to] of cases) expect(frameCss(from), from).toBe(to)
  })

  it('остальное не трогает: классы с body и html в имени, [data-style] без корня, значения', () => {
    for (const css of [
      '.tbody{a:b}',
      '.body-x .html{a:b}',
      "[data-theme='dark'] [data-style='aura']{--t:1}",
      "[data-style='card'] div.shell{content:'body'}",
    ]) {
      expect(frameCss(css), css).toBe(css)
    }
  })

  it('в тень идут свои тексты по порядку и копии стилей, пришедших с кусками кабинета; стили админки нет', async () => {
    addStyle('.admin{color:red}')
    await withSheets(document, async () => {
      addStyle(':root[data-style=card] .btn{color:blue}')
    })
    const sheets = frameSheets(document, ['body{margin:0}'])
    expect(sheets.map(text)).toEqual(['.kab{margin:0}', '.kab[data-style=card] .btn{color:blue}'].map((x) => text(sheetOf(x))))
    expect(sheets.map(text).join('\n')).not.toContain('admin')
    // Копия одна на стиль: второй вызов отдаёт те же листы.
    expect(frameSheets(document, ['body{margin:0}'])).toEqual(sheets)
  })
})

function sheetOf(css: string): CSSStyleSheet {
  const s = new CSSStyleSheet()
  s.replaceSync(css)
  return s
}
