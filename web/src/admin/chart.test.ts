import { describe, expect, it } from 'vitest'
import { bars, best, gaps, groups, linePath, linePoints, running, scale, slotAt, spread, sums, tickLabel } from './chart'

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

  it('столбик посередине своего дня, не толще 18 точек и не шире 70% дня, малый день виден, отрицательный без высоты', () => {
    expect(bars([0, 50, 100], 300, 100, 100)).toEqual([
      { i: 0, x: 41, y: 100, w: 18, h: 0 },
      { i: 1, x: 141, y: 50, w: 18, h: 50 },
      { i: 2, x: 241, y: 0, w: 18, h: 100 },
    ])
    expect(bars([1, 1], 20, 10, 1).map((b) => [b.x, b.w])).toEqual([
      [1.5, 7],
      [11.5, 7],
    ])
    expect(bars([1], 100, 50, 1000)[0]!.h).toBe(2)
    expect(bars([-30], 100, 10, 100)[0]!.h).toBe(0)
  })

  it('нарастающий итог идёт от нуля слева, точка в конце своего дня; идущий день короче прошлого периода', () => {
    expect(running([10, 0, 30])).toEqual([10, 10, 40])
    expect(running([])).toEqual([])
    const pts = linePoints([10, 40], 4, 400, 100, 40)
    expect(pts).toEqual([
      { x: 0, y: 100 },
      { x: 100, y: 75 },
      { x: 200, y: 0 },
    ])
    expect(linePath(pts)).toBe('M0,100L100,75L200,0')
    // Возвратов больше оплат: итог ниже нуля лежит на основании.
    expect(linePoints([-10], 1, 100, 100, 40)[1]).toEqual({ x: 100, y: 100 })
  })

  it('просвет: впереди и позади отдельно, на пересечении два треугольника, равные линии не закрашены', () => {
    const line = (...ys: number[]) => ys.map((y, i) => ({ x: i * 10, y }))
    expect(gaps(line(10, 0), line(10, 5))).toEqual({ ahead: 'M0,10L10,0L10,5L0,10Z', behind: '' })
    expect(gaps(line(10, 5), line(10, 0))).toEqual({ ahead: '', behind: 'M0,10L10,5L10,0L0,10Z' })
    expect(gaps(line(0, 10), line(10, 0))).toEqual({ ahead: 'M0,0L5,5L0,10Z', behind: 'M5,5L10,10L10,0Z' })
    expect(gaps(line(5, 5), line(5, 5))).toEqual({ ahead: '', behind: '' })
    // Этот период короче: закрашено только там, где есть обе линии.
    expect(gaps(line(10, 0), line(10, 5, 3)).ahead).toBe('M0,10L10,0L10,5L0,10Z')
  })

  it('подписи концов не ложатся друг на друга и не выходят за график', () => {
    expect(spread(10, 90, 38, 100)).toEqual([10, 90])
    expect(spread(50, 52, 38, 100)).toEqual([32, 70])
    expect(spread(52, 50, 38, 100)).toEqual([70, 32])
    expect(spread(98, 100, 38, 100)).toEqual([62, 100])
    expect(spread(0, 0, 38, 100)).toEqual([0, 38])
  })

  it('лучший день: первый из самых больших, без оплат его нет', () => {
    expect(best([1, 5, 5, 2])).toBe(1)
    expect(best([0, 0])).toBe(-1)
    expect(best([-5, 0])).toBe(-1)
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
