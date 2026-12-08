import { describe, expect, it } from 'vitest'
import { barPath, bars, groups, scale, slotAt, steps, sums, tickLabel } from './chart'

describe('геометрия графика выручки', () => {
  it('верх шкалы округлён вверх от пика до круглого деления, деления шагом 1, 2, 2,5, 5 × 10ⁿ, не больше трёх', () => {
    expect(scale(600000)).toEqual({ top: 600000, ticks: [200000, 400000, 600000] })
    expect(scale(620000)).toEqual({ top: 750000, ticks: [250000, 500000, 750000] })
    expect(scale(984000)).toEqual({ top: 1000000, ticks: [500000, 1000000] })
    expect(scale(25050)).toEqual({ top: 30000, ticks: [10000, 20000, 30000] })
    expect(scale(0)).toEqual({ top: 1, ticks: [] })
    // Копейка выручки не рисует деление в доли рубля.
    expect(scale(1)).toEqual({ top: 100, ticks: [100] })
    for (const max of [120, 999, 4321, 77777, 123456789]) {
      const s = scale(max)
      expect(s.top).toBeGreaterThanOrEqual(max)
      expect(s.ticks.at(-1)).toBe(s.top)
      expect(s.ticks.length).toBeLessThanOrEqual(3)
    }
  })

  it('столбик посередине своего дня, не толще 24 точек и не шире 60% дня, отрицательный день без высоты', () => {
    expect(bars([0, 50, 100], 300, 100, 100)).toEqual([
      { i: 0, x: 38, y: 100, w: 24, h: 0 },
      { i: 1, x: 138, y: 50, w: 24, h: 50 },
      { i: 2, x: 238, y: 0, w: 24, h: 100 },
    ])
    expect(bars([1, 1], 20, 10, 1).map((b) => [b.x, b.w])).toEqual([
      [2, 6],
      [12, 6],
    ])
    expect(bars([-30], 100, 10, 100)[0]!.h).toBe(0)
  })

  it('столбик скруглён сверху на 4 точки, у основания прямой; низкий скруглён на свою высоту', () => {
    expect(barPath({ i: 0, x: 0, y: 0, w: 24, h: 50 })).toBe('M0,50V4Q0,0 4,0H20Q24,0 24,4V50Z')
    expect(barPath({ i: 0, x: 10, y: 48, w: 24, h: 2 })).toBe('M10,50V50Q10,48 12,48H32Q34,48 34,50V50Z')
  })

  it('прошлый период ступенькой: ровно по каждому дню, без сглаживания', () => {
    expect(steps([0, 50, 100], 300, 100, 100)).toBe('M0,100H100V50H200V0H300')
    expect(steps([], 300, 100, 100)).toBe('')
  })

  it('дни в недели от конца: последняя неделя кончается сегодня, первая может быть короче', () => {
    expect(groups(10, 7)).toEqual([
      [0, 2],
      [3, 9],
    ])
    expect(groups(7, 7)).toEqual([[0, 6]])
    expect(groups(3, 1)).toEqual([
      [0, 0],
      [1, 1],
      [2, 2],
    ])
    expect(sums([1, 2, 3, 4], [[0, 1], [2, 3]])).toEqual([3, 7])
  })

  it('подписи делений в рублях из копеек', () => {
    expect(tickLabel(50000)).toBe('500')
    expect(tickLabel(500000)).toBe('5 тыс')
    expect(tickLabel(150000000)).toBe('1,5 млн')
  })

  it('день под курсором: столбик целиком с полосой своего дня', () => {
    expect(slotAt(0, 300, 3)).toBe(0)
    expect(slotAt(150, 300, 3)).toBe(1)
    expect(slotAt(299, 300, 3)).toBe(2)
    expect(slotAt(-5, 300, 3)).toBe(0)
    expect(slotAt(999, 300, 3)).toBe(2)
    expect(slotAt(10, 0, 3)).toBe(0)
  })
})
