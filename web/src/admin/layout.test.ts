import { describe, expect, it } from 'vitest'
import css from './style.css?inline'
import theme from '../lib/theme.css?inline'

// Исходники экранов и общих блоков читаются как текст: тест проверяет вёрстку, а не запускает экраны.
const files = import.meta.glob(['./*.svelte', './ui/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
const screens = Object.entries(files).map(([name, src]) => ({ name, src }))
const ui = screens.filter((s) => s.name.startsWith('./ui/'))

// Превью Telegram рисует чужой интерфейс его цветами, это не цвета админки (задача 5.4 переводит его на токены).
const ownColors = screens.filter((s) => s.name !== './RichPreview.svelte')

// Узкий экран 360 пикселей: таблицы становятся карточками, ничего не шире экрана. Сам просмотр глазами
// остаётся ручной проверкой, здесь только то, что ломается тихо при правках.
describe('вёрстка для телефона', () => {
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
