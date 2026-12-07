import { describe, expect, it } from 'vitest'
import { guilloche } from './guilloche'

describe('гильош карты', () => {
  it('у сида свой рисунок, второй раз тот же объект', () => {
    const a = guilloche(3)
    expect(a.field.startsWith('M')).toBe(true)
    expect(a.rose).toContain('a76 76')
    expect(guilloche(3)).toBe(a)
    expect(guilloche(5).field).not.toBe(a.field)
  })

  it('в путях только команды и числа', () => {
    const { field, rose } = guilloche(7)
    expect(field + rose).toMatch(/^[MLa0-9 .-]+$/)
  })
})
