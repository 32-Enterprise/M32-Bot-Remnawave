import { describe, expect, it } from 'vitest'
import type { DeviceView } from '../../../lib/types.gen'
import { around, dayMonth, deviceVia, MARK, monogram, months, shortDay } from './format'

describe('подписи вида «Карта»', () => {
  it('дата днём и месяцем', () => {
    expect(dayMonth('2026-12-30T10:00:00Z', 'ru')).toBe('30 декабря')
    expect(dayMonth('2026-03-02T10:00:00Z', 'en')).toBe('March 2')
    expect(shortDay('2026-12-08T10:00:00Z', 'ru')).toBe('8 дек.')
  })

  it('срок в месяцах', () => {
    expect([30, 90, 180, 365, 7, 45].map(months)).toEqual([1, 3, 6, 12, null, null])
  })

  it('буква бренда', () => {
    expect(monogram(' север VPN')).toBe('С')
    expect(monogram('')).toBe('')
  })

  it('чем подключено устройство: фразой, без повтора платформы из названия', () => {
    const t = (key: string, p?: Record<string, unknown>) => `${key}:${p?.app}/${p?.platform}`
    const dev = (over: Partial<DeviceView>): DeviceView => ({ hwid: 'h', platform: 'iOS', model: 'iPhone 15', created_at: '', name: '', app: 'Happ', seen_days: 0, ...over })
    expect(deviceVia(dev({}), t)).toBe('app.card_device_via:Happ/iOS')
    expect(deviceVia(dev({ app: '' }), t)).toBe('iOS')
    expect(deviceVia(dev({ model: '' }), t)).toBe('Happ')
    expect(deviceVia(dev({ model: '', app: '' }), t)).toBe('')
  })

  it('выделенная часть текста', () => {
    expect(around(`до ${MARK}!`)).toEqual(['до ', '!'])
    expect(around('без метки')).toEqual(['без метки', ''])
  })
})
