import { describe, expect, it } from 'vitest'
import { deviceIcon } from './device'

describe('значок устройства', () => {
  it.each([
    ['iOS', 'iPhone 15', 'iphone'],
    ['Android', 'Pixel 8', 'android'],
    ['Android', 'Android TV', 'tv'],
    ['macOS', 'MacBook Air', 'laptop'],
    ['Windows', '', 'laptop'],
    ['', '', 'phone'],
  ])('%s %s: %s', (platform, model, icon) => {
    expect(deviceIcon({ platform, model })).toBe(icon)
  })
})
