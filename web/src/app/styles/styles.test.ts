import { describe, expect, it } from 'vitest'
import { applyStyle, BUY_ROUTES, loadDesign, loadStyle, pageDesign, pageStyle, SCREEN_ROUTES, STYLE_NAMES, styleName } from '.'
import { HOME as auraHome, SCREEN as auraScreen } from './aura'

const main = import.meta.glob<string>('../main.ts', { query: '?raw', import: 'default', eager: true })['../main.ts'] ?? ''
const registry = import.meta.glob<string>('./index.ts', { query: '?raw', import: 'default', eager: true })['./index.ts'] ?? ''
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

function metas(tags: Record<string, string>): Document {
  const doc = document.implementation.createHTMLDocument('')
  for (const [name, content] of Object.entries(tags)) {
    const m = doc.createElement('meta')
    m.name = name
    m.content = content
    doc.head.append(m)
  }
  return doc
}

describe('вид «Свой»', () => {
  const sha = 'a1'.repeat(32)
  const archive = { 'worker-style': 'custom', 'worker-design-source': 'archive', 'worker-design-url': `/design/${sha}/index.html` }

  it('архив и свой хостинг из метатегов, источник фрейма для рукопожатия', () => {
    expect(pageDesign(metas(archive))).toEqual({ source: 'archive', url: `/design/${sha}/index.html`, origin: 'null' })
    expect(pageDesign(metas({ 'worker-style': 'custom', 'worker-design-source': 'url', 'worker-design-url': 'https://design.example.org/app/' }))).toEqual({
      source: 'url',
      url: 'https://design.example.org/app/',
      origin: 'https://design.example.org',
    })
    // Встроенный вид при своём дизайне: «Карта», её экраны Worker рисует поверх дизайна.
    expect(pageStyle(metas(archive))).toBe('card')
  })

  it('не «Свой» или адрес не тот: встроенный вид', () => {
    for (const tags of [
      { ...archive, 'worker-style': 'card' },
      { ...archive, 'worker-design-url': '/design/xyz/index.html' },
      { ...archive, 'worker-design-url': `https://evil.example/design/${sha}/index.html` },
      { ...archive, 'worker-design-source': 'url', 'worker-design-url': 'http://design.example.org/' },
      { ...archive, 'worker-design-source': 'url', 'worker-design-url': 'https://u:p@design.example.org/' },
      { ...archive, 'worker-design-source': 'url', 'worker-design-url': 'javascript:alert(1)' },
      { ...archive, 'worker-design-source': 'zip' },
      { 'worker-style': 'custom' },
    ]) {
      expect(pageDesign(metas(tags)), JSON.stringify(tags)).toBeNull()
    }
  })

  it('оболочка моста своим куском', async () => {
    expect(await loadDesign()).toBeTypeOf('function')
    expect(registry).toContain("import('../design')")
  })
})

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

  it('вид грузится по имени: главная, выбор тарифа и экран на каждый маршрут; неизвестное имя: «Карта»', async () => {
    for (const n of STYLE_NAMES) {
      const s = await loadStyle(n)
      expect(s.name).toBe(n)
      expect(s.home).toBeTypeOf('function')
      expect(s.buy).toBeTypeOf('function')
      for (const p of SCREEN_ROUTES) expect(s.screens[p], `${n} ${p}`).toBeTypeOf('function')
    }
    expect((await loadStyle('aura')).home).toBe(auraHome)
    expect((await loadStyle('aura')).buy).toBe(auraScreen)
    expect((await loadStyle('neon')).name).toBe('card')
    expect((await loadStyle(undefined)).name).toBe('card')
  })

  it('маршруты видов: выбор тарифа и экраны без повторов, /gift/claim раньше /gift/:tariff', () => {
    const all = [...BUY_ROUTES, ...SCREEN_ROUTES]
    expect(new Set(all).size).toBe(all.length)
    expect(SCREEN_ROUTES.indexOf('/gift/claim')).toBeLessThan(SCREEN_ROUTES.indexOf('/gift/:tariff'))
  })

  it('вкладки по виду: тарифы отдельной вкладкой только у кошелька', async () => {
    const tabs = async (n: string) => (await loadStyle(n)).tabs.map((t) => t.to)
    expect(await tabs('card')).toEqual(['/', '/devices', '/more'])
    expect(await tabs('wallet')).toEqual(['/', '/buy', '/devices', '/more'])
    expect(await tabs('aura')).toEqual(['/', '/devices', '/more'])
  })

  it('реестр не тянет виды в общий кусок: только динамический import', () => {
    const src = registry
    expect(src).not.toMatch(/^import\s+(?!type\b)[^\n]*from\s+'\.\/(card|wallet|aura)/m)
    for (const n of STYLE_NAMES) expect(src).toContain(`import('./${n}')`)
  })

  it('вид ставится до Telegram и до первой отрисовки', () => {
    const at = (s: string) => {
      const i = main.indexOf(s)
      expect(i, s).toBeGreaterThan(-1)
      return i
    }
    const apply = at('applyStyle(root, style)')
    expect(apply).toBeLessThan(at('loadStyle(style)'))
    expect(at('loadStyle(style)')).toBeLessThan(at('await loadTelegram('))
    expect(apply).toBeLessThan(at('mount(App'))
    // Кабинет монтируется, когда кусок вида уже загружен: первый кадр сразу в своём виде.
    expect(at('await viewLoad')).toBeLessThan(at('mount(App'))
    expect(at('props: { view,')).toBeGreaterThan(at('mount(App'))
  })

  it('у каждого вида папка с описанием', () => {
    for (const n of STYLE_NAMES) {
      const text = readme[`./${n}/README.md`] ?? ''
      expect(text, n).not.toBe('')
      expect(text.trim().split('\n').length, n).toBeLessThanOrEqual(5)
    }
  })
})
