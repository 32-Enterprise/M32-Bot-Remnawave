import { describe, expect, it } from 'vitest'
import { around, dayMonth, deviceIcon, MARK, monogram, months } from './format'

describe('подписи вида «Карта»', () => {
  it('дата днём и месяцем', () => {
    expect(dayMonth('2026-12-30T10:00:00Z', 'ru')).toBe('30 декабря')
    expect(dayMonth('2026-03-02T10:00:00Z', 'en')).toBe('March 2')
  })

  it('срок в месяцах', () => {
    expect([30, 90, 180, 365, 7, 45].map(months)).toEqual([1, 3, 6, 12, null, null])
  })

  it('буква бренда и значок устройства', () => {
    expect(monogram(' север VPN')).toBe('С')
    expect(monogram('')).toBe('')
    expect(['iOS', 'Android', 'macOS', 'Windows', 'AndroidTV', ''].map(deviceIcon)).toEqual(['phone', 'android', 'laptop', 'monitor', 'tv', 'phone'])
  })

  it('выделенная часть текста', () => {
    expect(around(`до ${MARK}!`)).toEqual(['до ', '!'])
    expect(around('без метки')).toEqual(['без метки', ''])
  })
})
