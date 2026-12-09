import { describe, expect, it } from 'vitest'
import { ICONS as CARD } from '../styles/card/icons'
import { AURA_ICONS as AURA } from '../styles/aura/ui/icons'
import { W_ICONS as WALLET } from '../styles/wallet/icons'
import { G } from './glyphs'
import { ICONS as SHARED } from './icons'

// Простые знаки рисуются толстой линией без заливки, остальные значки плотной формой.
const LINES = new Set(['plus', 'minus', 'check', 'x', 'chev', 'back', 'chevDown', 'ext', 'power', 'infinity'])

const tags = (markup: string) => [...markup.matchAll(/<(\w+)([^>]*)\/>/g)].map((m) => ({ name: m[1], attrs: m[2] ?? '' }))
const cls = (attrs: string) => /class="([^"]*)"/.exec(attrs)?.[1] ?? ''

describe('рисунки значков', () => {
  it('каждый рисунок собран из путей и фигур без своих стилей и цветов', () => {
    for (const [name, markup] of Object.entries(G)) {
      const parts = tags(markup)
      expect(parts.length, name).toBeGreaterThan(0)
      expect(markup.replace(/<\w+[^>]*\/>/g, ''), name).toBe('')
      for (const { name: tag, attrs } of parts) {
        expect(['path', 'rect', 'circle'], name).toContain(tag)
        // Встроенный style режет CSP, а свои цвет и толщина сломали бы тему: всё задаёт компонент значка.
        expect(attrs, name).not.toMatch(/style=|stroke|fill=|on\w+=/)
        expect(cls(attrs), name).toMatch(/^(|s|b|s b)$/)
      }
    }
  })

  it('основа набора залитая: тонкий контур остался только у простых знаков', () => {
    for (const [name, markup] of Object.entries(G)) {
      const filled = tags(markup).some(({ attrs }) => !cls(attrs).includes('s'))
      expect(filled, name).toBe(!LINES.has(name))
    }
  })

  it('у значков вкладок есть вторичная часть: у невыбранной вкладки тот же силуэт легче', () => {
    for (const name of ['home', 'tag', 'device', 'more'] as const) expect(tags(SHARED[name]).some(({ attrs }) => cls(attrs) === 'b'), name).toBe(true)
  })

  it('наборы видов берут рисунки только из общего набора', () => {
    const known = new Set<string>(Object.values(G))
    for (const [set, icons] of Object.entries({ CARD, AURA, WALLET, SHARED })) {
      for (const [name, markup] of Object.entries(icons)) expect(known.has(markup), `${set}.${name}`).toBe(true)
    }
  })
})
