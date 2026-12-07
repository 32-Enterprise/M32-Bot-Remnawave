import { describe, expect, it } from 'vitest'
import { area, nearest, points, smooth, tickLabel, ticks, top } from './chart'

describe('геометрия графика выручки', () => {
  it('деления круглые, не больше трёх и не выше верха графика', () => {
    expect(ticks(984000)).toEqual([500000, 1000000])
    expect(ticks(1080000)).toEqual([500000, 1000000])
    expect(ticks(25050)).toEqual([10000, 20000])
    expect(ticks(0)).toEqual([])
    // Копейка выручки не рисует деление в доли рубля.
    expect(ticks(1)).toEqual([])
    for (const max of [120, 999, 4321, 77777, 123456789]) {
      const t = ticks(max)
      expect(t.length).toBeGreaterThan(0)
      expect(t.length).toBeLessThanOrEqual(3)
      expect(t.at(-1)!).toBeLessThanOrEqual(top([max]))
    }
  })

  it('верх на десятую выше пика, без значений единица', () => {
    expect(top([100, 200])).toBeCloseTo(220)
    expect(top([])).toBe(1)
    expect(top([0, 0])).toBe(1)
  })

  it('точки по ширине, отрицательный день на нуле, один день посередине', () => {
    expect(points([0, 50, 100], 200, 100, 100)).toEqual([
      [0, 100],
      [100, 50],
      [200, 0],
    ])
    expect(points([-30], 200, 100, 100)).toEqual([[100, 100]])
  })

  it('линия проходит через точки, заливка замыкается на нуле', () => {
    const pts = points([0, 100], 100, 50, 100)
    expect(smooth(pts)).toBe('M0,50 C50,50 50,0 100,0')
    expect(area(pts, 50)).toBe('M0,50 C50,50 50,0 100,0 L100,50 L0,50 Z')
    expect(smooth([])).toBe('')
    expect(area([[0, 0]], 50)).toBe('')
  })

  it('подписи делений в рублях из копеек', () => {
    expect(tickLabel(50000)).toBe('500')
    expect(tickLabel(500000)).toBe('5 тыс')
    expect(tickLabel(150000000)).toBe('1,5 млн')
  })

  it('ближайшая точка к курсору', () => {
    expect(nearest(0, 300, 31)).toBe(0)
    expect(nearest(155, 300, 31)).toBe(16)
    expect(nearest(999, 300, 31)).toBe(30)
    expect(nearest(-5, 300, 31)).toBe(0)
    expect(nearest(10, 300, 1)).toBe(0)
  })
})
