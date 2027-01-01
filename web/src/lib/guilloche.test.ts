import { describe, expect, it } from 'vitest'
import card from '../app/styles/card/Card.svelte?raw'
import { GUIL_W, guilloche, guillocheLines } from './guilloche'

// Числа пути по порядку: у ломаной x и y каждой точки, у кольца начало и дуги.
const numbers = (d: string) => [...d.matchAll(/-?[0-9.]+/g)].map((m) => Number(m[0]))

describe('гильош карты', () => {
  it('у сида свой рисунок, второй раз тот же объект', () => {
    const a = guilloche(3)
    expect(a.field.startsWith('M')).toBe(true)
    expect(a.rose).toContain('a76 76')
    expect(guilloche(3)).toBe(a)
    expect(guilloche(5).field).not.toBe(a.field)
    expect(guilloche(5).waves).not.toBe(a.waves)
  })

  it('волны редкие и идут через всю карту', () => {
    const { waves } = guilloche(3)
    const lines = waves.split('M').slice(1)
    expect(lines).toHaveLength(9)
    for (const l of lines) {
      const xs = [...l.matchAll(/(-?[0-9.]+) -?[0-9.]+/g)].map((m) => Number(m[1]))
      expect(Math.min(...xs)).toBeLessThan(0)
      expect(Math.max(...xs)).toBeGreaterThan(GUIL_W)
    }
  })

  it('в путях только команды и числа', () => {
    const { field, waves, rose } = guilloche(7)
    expect(field + waves + rose).toMatch(/^[MLa0-9 .-]+$/)
  })
})

// Карта Mini App рисует линии путями SVG, картинка экрана бота в админке теми же линиями на canvas.
describe('одни линии для карты и картинки', () => {
  it('пути карты собраны из ломаных и колец гильоша, точка в точку', () => {
    const lines = guillocheLines(3)
    const svg = guilloche(3)
    expect([lines.field.length, lines.waves.length, lines.rose.length]).toEqual([30, 9, 14])
    expect(svg.field.split('M')).toHaveLength(lines.field.length + 1)
    expect(numbers(svg.field)).toEqual(lines.field.flat(2))
    expect(numbers(svg.waves)).toEqual(lines.waves.flat(2))
    expect(numbers(svg.rose).slice(0, lines.rose.flat(2).length)).toEqual(lines.rose.flat(2))
    expect(lines.rings.map((c) => c.r)).toEqual([76, 92])
    expect(guillocheLines(3)).toBe(lines)
  })

  it('карта Mini App берёт гильош из общего lib', () => {
    expect(card).toContain("from '../../../lib/guilloche'")
    const left = import.meta.glob('../app/styles/card/guilloche.ts')
    expect(Object.keys(left)).toEqual([])
  })
})
