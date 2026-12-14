import { describe, expect, it } from 'vitest'
import { guilloche } from './guilloche'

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
      expect(Math.max(...xs)).toBeGreaterThan(358)
    }
  })

  it('в путях только команды и числа', () => {
    const { field, waves, rose } = guilloche(7)
    expect(field + waves + rose).toMatch(/^[MLa0-9 .-]+$/)
  })
})
