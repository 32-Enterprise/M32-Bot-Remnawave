import { describe, expect, it } from 'vitest'
import { deviceMark } from './device'

describe('значок устройства', () => {
  it.each([
    ['iOS', 'iPhone 15', 'iphone'],
    ['Android', 'Pixel 8', 'android'],
    ['Android', 'Android TV', 'tv'],
    ['macOS', 'MacBook Air', 'laptop'],
    ['Windows', '', 'laptop'],
    ['', '', 'phone'],
  ])('%s %s: %s', (platform, model, icon) => {
    expect(deviceMark({ platform, model }).icon).toBe(icon)
  })
})
