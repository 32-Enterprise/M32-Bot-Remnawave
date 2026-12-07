import { describe, expect, it } from 'vitest'
import Buy from '../Buy.svelte'
import Home from '../Home.svelte'
import { applyStyle, pageStyle, STYLE_NAMES, styleName, styleOf } from '.'
import { HOME as auraHome, SCREEN as auraScreen } from './aura'

const main = import.meta.glob<string>('../main.ts', { query: '?raw', import: 'default', eager: true })['../main.ts'] ?? ''
const readme = import.meta.glob<string>('./*/README.md', { query: '?raw', import: 'default', eager: true })

function page(content: string | null): Document {
  const doc = document.implementation.createHTMLDocument('')
  if (content !== null) {
    const m = doc.createElement('meta')
    m.name = 'worker-style'
    m.content = content
    doc.head.append(m)
  }
  return doc
}

describe('виды кабинета', () => {
  it('имя вида: свои три, остальное в вид по умолчанию', () => {
    expect(STYLE_NAMES).toEqual(['card', 'wallet', 'aura'])
    for (const n of STYLE_NAMES) expect(styleName(n)).toBe(n)
    for (const v of ['neon', '', 'Card', null, undefined]) expect(styleName(v)).toBe('card')
  })

  it('вид из метатега страницы', () => {
    expect(pageStyle(page('aura'))).toBe('aura')
    expect(pageStyle(page('wallet'))).toBe('wallet')
    expect(pageStyle(page('<b>'))).toBe('card')
    expect(pageStyle(page(null))).toBe('card')
  })

  it('вид ставится на корень атрибутом data-style', () => {
    const root = document.createElement('html')
    applyStyle(root, 'wallet')
    expect(root.getAttribute('data-style')).toBe('wallet')
  })

  it('главная и выбор тарифа свои у вида «Свет», у остальных общие', () => {
    for (const n of STYLE_NAMES) {
      const s = styleOf(n)
      expect(s.name).toBe(n)
      expect(s.home).toBe(n === 'aura' ? auraHome : Home)
      expect(s.buy).toBe(n === 'aura' ? auraScreen : Buy)
    }
    expect(styleOf('neon').name).toBe('card')
  })

  it('вкладки по виду: тарифы отдельной вкладкой только у кошелька', () => {
    const tabs = (n: string) => styleOf(n).tabs.map((t) => t.to)
    expect(tabs('card')).toEqual(['/', '/devices', '/more'])
    expect(tabs('wallet')).toEqual(['/', '/buy', '/devices', '/more'])
    expect(tabs('aura')).toEqual(['/', '/devices', '/more'])
  })

  it('вид ставится до Telegram и до первой отрисовки', () => {
    const at = (s: string) => {
      const i = main.indexOf(s)
      expect(i, s).toBeGreaterThan(-1)
      return i
    }
    const apply = at('applyStyle(root, style)')
    expect(apply).toBeLessThan(at('await loadTelegram('))
    expect(apply).toBeLessThan(at('mount(App'))
  })

  it('у каждого вида папка с описанием', () => {
    for (const n of STYLE_NAMES) {
      const text = readme[`./${n}/README.md`] ?? ''
      expect(text, n).not.toBe('')
      expect(text.trim().split('\n').length, n).toBeLessThanOrEqual(5)
    }
  })
})
