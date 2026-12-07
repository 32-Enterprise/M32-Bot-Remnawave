import { describe, expect, it } from 'vitest'
import base from './style.css?inline'
import controls from './controls.css?inline'
import blocks from './blocks.css?inline'
import tables from './tables.css?inline'
import responsive from './responsive.css?inline'
import theme from '../lib/theme.css?inline'

// Стиль админки в пяти файлах в порядке подключения (main.ts): проверки смотрят их вместе.
const css = [base, controls, blocks, tables, responsive].join('\n')

// Исходники экранов и общих блоков читаются как текст: тест проверяет вёрстку, а не запускает экраны.
const files = import.meta.glob(['./*.svelte', './ui/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
const screens = Object.entries(files).map(([name, src]) => ({ name, src }))
const ui = screens.filter((s) => s.name.startsWith('./ui/'))

// Превью Telegram рисует чужой интерфейс цветами Telegram, а не админки: свои цвета там законны.
const ownColors = screens.filter((s) => s.name !== './RichPreview.svelte')

// Узкий экран 360 пикселей: таблицы становятся карточками, ничего не шире экрана. Сам просмотр глазами
// остаётся ручной проверкой, здесь только то, что ломается тихо при правках.
describe('общие классы не ломают чужую вёрстку', () => {
  it('нет глобального .code: им же превью Telegram рисует моноширинный текст, а Промокоды и Тексты код', () => {
    expect(css).not.toMatch(/(^|[\s,}])\.code\s*[{,]/)
    expect(files['./Login.svelte']).toContain('class="login-code"')
  })

  it('в превью Telegram ссылки и подпись своим цветом, читаемым на белом пузыре', () => {
    const src = files['./RichPreview.svelte']!
    expect(src).toMatch(/\.msg a\s*{[^}]*color:\s*#2a6db0/)
    expect(src).toMatch(/\.foot\s*{[^}]*color:\s*#5f6170/)
  })
})

describe('подсказка не лежит на surface-2: ядро держит её контраст только к фону и поверхности', () => {
  const styleOf = (src: string) => src.match(/<style>([\s\S]*)<\/style>/)?.[1] ?? src
  const rules = (c: string) => [...c.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ sel: (m[1] ?? '').trim(), body: m[2] ?? '' }))

  it('ни в одном правиле фон surface-2 и цвет hint вместе', () => {
    for (const { name, src } of [{ name: 'style.css', src: css }, ...screens]) {
      for (const r of rules(styleOf(src))) {
        const both = /background:\s*var\(--surface-2\)/.test(r.body) && /(^|[\s;])color:\s*var\(--hint\)/.test(r.body)
        expect(both, `${name} ${r.sel}`).toBe(false)
      }
    }
  })

  it('тихая кнопка при наведении и подпись в примере техработ цветом текста', () => {
    expect(css).toMatch(/button\.quiet:hover:not\(:disabled\)\s*{[^}]*color:\s*var\(--text\)/)
    expect(files['./MaintenanceScreen.svelte']).toMatch(/figcaption\s*{[^}]*color:\s*var\(--text\)/)
  })

  it('кнопка-ссылка описана в общем стиле', () => {
    expect(css).toMatch(/button\.link\s*{[^}]*color:\s*var\(--link\)/)
  })
})

describe('каркас и таблицы', () => {
  it('боковое меню тёмное цвета текста, открытый раздел с меткой акцентом', () => {
    expect(css).toMatch(/\.side\s*{[^}]*background:\s*var\(--text\);[^}]*color:\s*var\(--bg\)/)
    expect(css).toMatch(/\.side a\.on\s*{[^}]*box-shadow:\s*inset 3px 0 0 [^;]*var\(--accent\)/)
    expect(responsive).toMatch(/\.side\s*{[^}]*background:\s*var\(--text\)/)
    for (const t of ['accent', 'ok', 'warn', 'link', 'hint']) expect(css).toMatch(new RegExp(`\\.glyph\\.${t}\\s*{[^}]*var\\(--${t}\\)`))
  })

  it('слова и даты в таблице не рвутся посередине, рвётся только колонка текста', () => {
    expect(css).toMatch(/table\.tbl th,\s*table\.tbl td\s*{[^}]*overflow-wrap:\s*break-word/)
    expect(css).not.toMatch(/table\.tbl th,\s*table\.tbl td\s*{[^}]*overflow-wrap:\s*anywhere/)
    expect(css).toMatch(/table\.tbl th,\s*table\.tbl td\.nowrap\s*{\s*white-space:\s*nowrap/)
    expect(css).toMatch(/table\.tbl td\.wrap\s*{[^}]*overflow-wrap:\s*anywhere/)
  })

  it('заголовок первым в блоке без пустого отступа сверху', () => {
    expect(css).toMatch(/\.box > :first-child,\s*\.box > :first-child > :first-child\s*{\s*margin-top:\s*0/)
  })

  it('ряд кнопок в форме не растягивает кнопки во всю ширину', () => {
    expect(css).toMatch(/\.field\.row\s*{[^}]*display:\s*flex/)
  })

  it('метка состояния на каждый тон палитры', () => {
    for (const t of ['ok', 'warn', 'danger']) expect(css).toMatch(new RegExp(`\\.pill\\.${t}\\s*{[^}]*color:\\s*var\\(--${t}\\)`))
    expect(css).toMatch(/\.pill\.info\s*{[^}]*color:\s*var\(--link\)/)
  })
})

describe('вёрстка для телефона', () => {
  it('спрятанное меню вне порядка Tab, кнопка меню знает, что открывает', () => {
    expect(css).toMatch(/\.side\s*{[^}]*transform:\s*translateX\(-100%\);[^}]*visibility:\s*hidden/)
    expect(css).toMatch(/\.shell\.open \.side\s*{[^}]*visibility:\s*visible/)
    expect(files['./App.svelte']).toContain('aria-controls="side-menu"')
    expect(files['./ui/Sidebar.svelte']).toContain('id="side-menu"')
  })

  it('полоса цифр: линии между ячейками не зависят от числа колонок', () => {
    expect(css).not.toMatch(/\.stat[^{]*{[^}]*border-(left|top)/)
    expect(css).toMatch(/\.stat\s*{[^}]*box-shadow:\s*-1px -1px 0 var\(--line\)/)
  })

  it('таблица превращается в карточки по подписям data-label', () => {
    expect(css).toMatch(/@media \(max-width: 640px\)/)
    expect(css).toMatch(/table\.tbl td::before\s*{[^}]*content:\s*attr\(data-label\)/)
    expect(css).toMatch(/table\.tbl thead\s*{\s*display:\s*none/)
  })

  it('каждая таблица экранов и общих блоков имеет класс tbl', () => {
    for (const { name, src } of screens) {
      for (const m of src.matchAll(/<table([^>]*)>/g)) expect(m[1], name).toContain('class="tbl"')
    }
    expect(ui.some((s) => s.src.includes('<table class="tbl">'))).toBe(true)
  })

  it('у каждой ячейки с данными есть подпись, пустые ячейки только с кнопками действий', () => {
    for (const { name, src } of screens) {
      for (const m of src.matchAll(/<td([^>]*)>([\s\S]*?)<\/td>/g)) {
        const attrs = m[1] ?? ''
        const body = m[2] ?? ''
        const actions = /<button|\{#if/.test(body)
        expect(attrs.includes('data-label') || actions, `${name}: ${m[0].slice(0, 60)}`).toBe(true)
      }
    }
  })

  it('нет жёсткой ширины больше экрана', () => {
    expect(css).not.toMatch(/min-width:\s*\d{3,}px/)
    expect(css).not.toMatch(/(?<!max-)width:\s*\d{3,}px/)
    expect(css).toMatch(/max-width:\s*100%/)
    for (const { name, src } of screens) expect(src, name).not.toMatch(/style="[^"]*width:\s*\d{3,}px/)
  })

  it('меню на телефоне прячется в кнопку', () => {
    const phone = css.slice(css.indexOf('@media (max-width: 860px)'))
    expect(css).toMatch(/\.scrim,\s*\.menu-btn\s*{\s*display:\s*none/)
    expect(phone).toMatch(/\.side\s*{[^}]*transform:\s*translateX\(-100%\)/)
    expect(phone).toMatch(/\.shell\.open \.side\s*{\s*transform:\s*none/)
    expect(phone).toMatch(/\.menu-btn\s*{\s*display:\s*inline-flex/)
  })
})

describe('цвета только из палитры', () => {
  // Имена CSS-переменных, которые задают theme.css и вставка сервера: 12 токенов палитры и размеры.
  const defined = new Set([...theme.matchAll(/--([a-z0-9-]+):/g)].map((m) => m[1]))

  it('у админки нет своей палитры и своих цветов', () => {
    expect(css).not.toMatch(/--[a-z0-9-]+\s*:/)
    expect(css).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/)
    for (const { name, src } of ownColors) {
      const style = src.match(/<style>([\s\S]*)<\/style>/)?.[1] ?? ''
      expect(style, name).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/)
    }
  })

  it('каждая переменная в админке есть в theme.css', () => {
    expect(defined.size).toBeGreaterThanOrEqual(12)
    for (const { name, src } of [{ name: 'style.css', src: css }, ...screens]) {
      for (const m of src.matchAll(/var\(--([a-z0-9-]+)/g)) expect(defined.has(m[1]), `${name}: --${m[1]}`).toBe(true)
    }
  })

  it('без градиентов, стекла и эмодзи', () => {
    for (const { name, src } of [{ name: 'style.css', src: css }, ...screens]) {
      expect(src, name).not.toMatch(/gradient\(|backdrop-filter|background-clip:\s*text/)
      expect(src, name).not.toMatch(/\p{Emoji_Presentation}/u)
    }
  })

  it('фокус виден', () => {
    expect(css).toMatch(/:focus-visible\s*{\s*outline:\s*2px solid var\(--accent\)/)
  })
})
