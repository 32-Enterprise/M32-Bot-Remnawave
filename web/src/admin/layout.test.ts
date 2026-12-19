import { describe, expect, it } from 'vitest'
import { colorProblems } from '../lib/testing/cssColors'
import tokens from './tokens.css?inline'
import base from './style.css?inline'
import controls from './controls.css?inline'
import blocks from './blocks.css?inline'
import tables from './tables.css?inline'
import lists from './lists.css?inline'
import responsive from './responsive.css?inline'
import theme from '../lib/theme.css?inline'

// Стиль админки в файлах в порядке подключения (main.ts): проверки смотрят их вместе.
const css = [base, controls, blocks, tables, lists, responsive].join('\n')

// Исходники экранов и общих блоков читаются как текст: тест проверяет вёрстку, а не запускает экраны.
const files = import.meta.glob(['./*.svelte', './ui/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
const screens = Object.entries(files).map(([name, src]) => ({ name, src }))
const styleOf = (src: string) => [...src.matchAll(/<style>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n')
const rules = (c: string) => [...c.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ sel: (m[1] ?? '').trim(), body: m[2] ?? '' }))

// Каркас, общие части ui/ и переведённые экраны: к ним правила вида строже, чем к старым экранам.
const shellNames = [
  './App.svelte',
  './Search.svelte',
  './SearchList.svelte',
  './Overview.svelte',
  './Attention.svelte',
  './BarChart.svelte',
  './LastPayments.svelte',
  './Users.svelte',
  './UserCard.svelte',
  './UserActs.svelte',
  './UserOverview.svelte',
  './UserPayments.svelte',
  './UserDevices.svelte',
  './UserLog.svelte',
  './ui/Toolbar.svelte',
  './ui/MoreMenu.svelte',
  './Payments.svelte',
  './PayTable.svelte',
  './PayCounts.svelte',
  './PayActions.svelte',
  './Gateways.svelte',
  './Settings.svelte',
  './SettingsGroup.svelte',
  './SettingRow.svelte',
  './SettingEdit.svelte',
  './SettingsDanger.svelte',
  './ui/Toggle.svelte',
  './Setup.svelte',
]
const parts = Object.keys(files).filter((n) => n.startsWith('./ui/') && !shellNames.includes(n))
const shell = [{ name: 'css', src: [tokens, css].join('\n') }, ...[...shellNames, ...parts].map((name) => ({ name, src: styleOf(files[name] ?? '') }))]

// Превью Telegram рисует чужой интерфейс цветами Telegram, а не админки: свои цвета там законны.
const ownColors = screens.filter((s) => s.name !== './RichPreview.svelte')

describe('цвета только из палитры', () => {
  const defined = new Set([...[theme, tokens].join('\n').matchAll(/--([a-z0-9-]+):/g)].map((m) => m[1]))

  it('без атрибута style в разметке: CSP админки его не пускает, стиль классом или style:свойство', () => {
    for (const { name, src } of screens) expect(src, name).not.toMatch(/\sstyle="/)
  })

  it('свои переменные админки только в tokens.css', () => {
    expect(css).not.toMatch(/--[a-z0-9-]+\s*:/)
    for (const { name, src } of screens) expect(styleOf(src), name).not.toMatch(/--[a-z0-9-]+\s*:/)
  })

  it('каждая переменная в админке есть в theme.css или tokens.css', () => {
    for (const { name, src } of [{ name: 'css', src: css }, ...screens]) {
      for (const m of src.matchAll(/var\(--([a-z0-9-]+)/g)) expect(defined.has(m[1]), `${name}: --${m[1]}`).toBe(true)
    }
  })

  // Свои hex только у шкалы серых и цветов статусов в tokens.css, остальное из токенов.
  it('каждый цвет из токена или выведен из него, свои цвета только у шкалы, статусов и превью Telegram', () => {
    const own = /^\s*--(n\d+|ok|warn|danger)(-fg)?:\s*#[0-9a-f]{6};$/gm
    expect(colorProblems([tokens.replace(own, ''), css].join('\n'), 'css')).toEqual([])
    for (const { name, src } of ownColors) expect(colorProblems(src, 'svelte'), name).toEqual([])
  })

  it('без стекла и эмодзи', () => {
    for (const { name, src } of [{ name: 'css', src: [tokens, css].join('\n') }, ...screens]) {
      expect(src, name).not.toMatch(/backdrop-filter|background-clip:\s*text/)
      expect(src, name).not.toMatch(/\p{Emoji_Presentation}/u)
    }
  })

  // На заливке (--fill-*, мягкие тона, --tint) подсказка падала до 4 к 1: там --ink-3-fill, она ближе к тексту.
  it('подсказка не лежит на surface-2 и заливках: ядро держит её контраст только к фону и поверхности', () => {
    for (const { name, src } of [{ name: 'css', src: css }, ...screens]) {
      for (const r of rules(styleOf(src) || src)) {
        const under = /background:\s*var\(--(surface-2|fill-[123]|soft-\w+|tint)\)/.test(r.body)
        expect(under && /(^|[\s;])color:\s*var\(--(hint|ink-3)\)/.test(r.body), `${name} ${r.sel}`).toBe(false)
      }
    }
    expect(tokens).toMatch(/--ink-3-fill:\s*color-mix\(in srgb, var\(--hint\) 80%, var\(--text\)\)/)
    expect(css).toMatch(/\.seg button\s*{[^}]*color:\s*var\(--ink-3-fill\)/)
  })

  // Надпись на главной кнопке читается, потому что ядро держит accent-text к accent; своя заливка клавиши поверх
  // акцента светлила фон, и на синем #3b82f6 контраст падал до 3.7.
  it('клавиша на главной кнопке без своей заливки', () => {
    for (const name of ['./SettingEdit.svelte', './StylePick.svelte']) {
      const kbd = rules(styleOf(files[name] ?? '')).find((r) => r.sel === '.kbd')
      expect(kbd?.body, name).toMatch(/background:\s*none/)
    }
  })
})

describe('вид', () => {
  it('страница прямо на фоне: лист без рамки и своего фона, всплывающее светлее карточки в тёмной', () => {
    expect(base).toMatch(/body\s*{[^}]*background:\s*var\(--bg\)/)
    const sheet = rules(base).find((r) => r.sel === '.sheet')
    expect(sheet?.body).toBeDefined()
    expect(sheet?.body).not.toMatch(/border|background|margin/)
    expect(tokens).toMatch(/--n2:\s*var\(--bg\)/)
    expect(tokens).toMatch(/--sheet:\s*var\(--n1\)/)
    expect(tokens).toMatch(/\[data-theme='dark'\]\s*{[^}]*--pop:\s*var\(--n3\)/)
  })

  // Карточка как в кабинете Kivic: белая на тёплом фоне, радиус 16, тонкая линия и мягкая тень.
  const boxes: [string, string][] = [
    ['./ui/Card.svelte', '.card'],
    ['./ui/Stat.svelte', '.stat-card'],
    ['./ui/DataTable.svelte', '.dt-box'],
    ['./SettingsGroup.svelte', '.box'],
    ['./PayTable.svelte', '.box'],
    ['./Gateways.svelte', '.list'],
    ['blocks', 'section.box'],
    ['blocks', '.stats'],
    ['tables', '.tbox'],
  ]
  const CARD_SEL = /^(\.card|\.stat-card|\.dt-box|\.box|\.list|section\.box|\.stats|\.tbox|\.danger-zone|\.dz)$/

  it('карточки и блоки: поверхность, радиус 16, линия и мягкая тень', () => {
    expect(tokens).toMatch(/--r-m:\s*16px/)
    for (const [name, sel] of boxes) {
      const src = name === 'blocks' ? blocks : name === 'tables' ? tables : styleOf(files[name] ?? '')
      const r = rules(src).find((x) => x.sel === sel)
      expect(r?.body, `${name} ${sel}`).toMatch(/border-radius:\s*var\(--r-m\)/)
      expect(r?.body, `${name} ${sel}`).toMatch(/background:\s*var\(--(surface|sheet)\)/)
      expect(r?.body, `${name} ${sel}`).toMatch(/box-shadow:\s*var\(--card-shadow\)/)
    }
  })

  it('поля радиус 12', () => {
    const field = rules(controls).find((r) => r.sel.startsWith('input,\nselect,\ntextarea') && /border-radius/.test(r.body))
    expect(field?.body).toMatch(/border-radius:\s*var\(--r-l\)/)
  })

  it('кнопки, выбор файла и сегменты таблетками', () => {
    expect(tokens).toMatch(/--r-pill:\s*999px/)
    const at = (sel: string) => rules(controls).find((r) => r.sel === sel)?.body
    expect(at('button,\n.btn')).toMatch(/border-radius:\s*var\(--r-pill\)/)
    expect(at("input[type='file']::file-selector-button")).toMatch(/border-radius:\s*var\(--r-pill\)/)
    for (const sel of ['.seg', '.seg button']) expect(at(sel), sel).toMatch(/border-radius:\s*var\(--r-pill\)/)
  })

  it('тени токенами: --card-shadow у карточек, --pop-shadow у всплывающего, своя только линией и в точку', () => {
    for (const { name, src } of shell) {
      for (const r of rules(src)) {
        const m = r.body.match(/box-shadow:\s*([^;]+)/)
        if (!m) continue
        const v = m[1]!.trim()
        if (/--pop-shadow/.test(v)) expect(r.sel, name).toMatch(/pop|tip|cmdk/)
        if (/--card-shadow/.test(v)) expect(r.sel, name).toMatch(CARD_SEL)
        // Своя тень только линией (0 0 0 1px), подсветкой сверху (inset) или в 1-2 точки у выбранного сегмента.
        for (const part of v.split(/,(?![^(]*\))/)) {
          const p = part.trim()
          if (p.startsWith('var(') || p === 'none' || p.startsWith('inset') || p.startsWith('-1px -1px 0')) continue
          expect(p, `${name} ${r.sel}`).toMatch(/^0 (0 0 1px|1px 2px) /)
        }
      }
    }
  })

  it('шрифт: подпись 12, таблица 13, текст 14, раздел 15, крупнее только заголовок страницы и цифры', () => {
    for (const { name, src } of shell) {
      for (const m of src.matchAll(/font(?:-size)?:[^;]*?(\d+(?:\.\d+)?)px/g)) {
        const px = Number(m[1])
        expect([12, 13, 14, 15, 20].includes(px) || px >= 24, `${name}: ${m[0]}`).toBe(true)
      }
    }
  })

  it('заголовок страницы 32 со строкой статуса 15 под ним', () => {
    const head = rules(styleOf(files['./ui/PageHeader.svelte'] ?? ''))
    expect(head.find((r) => r.sel === 'h1')?.body).toMatch(/font-size:\s*32px/)
    expect(head.find((r) => r.sel === '.desc')?.body).toMatch(/color:\s*var\(--ink-2\);[^}]*font-size:\s*15px/)
  })

  it('начертания только 400, 500 и 600', () => {
    for (const { name, src } of shell) {
      for (const m of src.matchAll(/font(?:-weight)?:\s*(\d{3})\b/g)) expect(['400', '500', '600'], `${name}: ${m[0]}`).toContain(m[1])
    }
  })

  it('фокус виден', () => {
    expect(base).toMatch(/:focus-visible\s*{\s*outline:\s*2px solid/)
  })
})

describe('таблицы', () => {
  it('каждая таблица экранов и общих блоков имеет класс tbl', () => {
    for (const { name, src } of screens) {
      for (const m of src.matchAll(/<table([^>]*)>/g)) expect(m[1], name).toContain('class="tbl"')
    }
  })

  it('у каждой ячейки с данными есть подпись, пустые ячейки только с кнопками действий', () => {
    for (const { name, src } of screens) {
      for (const m of src.matchAll(/<td([^>]*)>([\s\S]*?)<\/td>/g)) {
        const attrs = m[1] ?? ''
        const body = m[2] ?? ''
        expect(attrs.includes('data-label') || /<button|\{#if/.test(body), `${name}: ${m[0].slice(0, 60)}`).toBe(true)
      }
    }
  })

  it('слова и даты в таблице не рвутся посередине, рвётся только колонка текста', () => {
    expect(css).toMatch(/table\.tbl th,\s*table\.tbl td\s*{[^}]*overflow-wrap:\s*break-word/)
    expect(css).toMatch(/table\.tbl th,\s*table\.tbl td\.nowrap\s*{\s*white-space:\s*nowrap/)
    expect(css).toMatch(/table\.tbl td\.wrap\s*{[^}]*overflow-wrap:\s*anywhere/)
  })

  // Справа от таблицы превью Telegram: таблица с полем файла по содержимому шла под него и прятала «Убрать».
  it('таблица фото экранов не шире своей колонки: раскладка fixed, ширины по шапке', () => {
    expect(styleOf(files['./DesignScreens.svelte'] ?? '')).toMatch(/\.tbl\s*{\s*table-layout:\s*fixed/)
  })

  it('метка статуса: точка и слово цветом статуса на фоне метки, строка не подсвечена', () => {
    expect(css).toMatch(/\.pill\s*{[^}]*background:\s*var\(--muted-bg\);\s*color:\s*var\(--muted-fg\)/)
    expect(css).toMatch(/\.pill::before\s*{[^}]*background:\s*var\(--muted\)/)
    for (const t of ['ok', 'warn', 'danger']) {
      expect(css).toMatch(new RegExp(`\\.pill\\.${t}\\s*{\\s*background:\\s*var\\(--${t}-bg\\);\\s*color:\\s*var\\(--${t}-fg\\)`))
      expect(css).toMatch(new RegExp(`\\.pill\\.${t}::before\\s*{\\s*background:\\s*var\\(--${t}\\)`))
    }
    expect(css).not.toMatch(/tr[^{]*\{[^}]*background:\s*var\(--(warn|ok|danger)-bg\)/)
  })
})

describe('телефон', () => {
  it('до 900 точек меню прячется за кнопкой в шапке и выезжает слева, лист во всю ширину', () => {
    expect(files['./ui/Sidebar.svelte']).toMatch(/@media \(max-width: 900px\)\s*{\s*\.side:not\(\.drawer\)\s*{\s*display:\s*none/)
    expect(files['./ui/AppShell.svelte']).toMatch(/@media \(max-width: 900px\)\s*{\s*\.mtop\s*{[^}]*display:\s*flex/)
    expect(files['./ui/AppShell.svelte']).toContain('aria-label="Меню"')
    expect(css).toMatch(/@media \(max-width: 900px\)\s*{[^@]*\.app\s*{\s*grid-template-columns:\s*minmax\(0, 1fr\)/)
  })

  it('таблица превращается в строки по подписям data-label, без прокрутки вбок', () => {
    expect(css).toMatch(/@media \(max-width: 640px\)/)
    expect(css).toMatch(/table\.tbl td::before\s*{[^}]*content:\s*attr\(data-label\)/)
    expect(css).toMatch(/table\.tbl thead\s*{\s*display:\s*none/)
  })

  it('нет жёсткой ширины больше экрана', () => {
    expect(css).not.toMatch(/min-width:\s*\d{3,}px/)
    expect(css).not.toMatch(/(?<!max-)width:\s*\d{3,}px/)
    expect(css).toMatch(/max-width:\s*100%/)
    for (const { name, src } of screens) expect(src, name).not.toMatch(/style="[^"]*width:\s*\d{3,}px/)
  })
})
