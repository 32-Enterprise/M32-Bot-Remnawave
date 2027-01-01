// Геометрия графика продаж: сверху выручка нарастающим итогом против прошлого периода, снизу столбики по дням.
// Только числа и пути SVG, рисует SalesChart.svelte. Линии без сглаживания: сколько продали, столько и видно.

export interface Bar {
  i: number
  x: number
  y: number
  w: number
  h: number
}

export interface Point {
  x: number
  y: number
}

/** Шкала до пика: шаг 1, 2, 2,5, 5 × 10ⁿ (не меньше рубля), верх округлён вверх до шага, не больше трёх делений. */
export function scale(max: number): { top: number; ticks: number[] } {
  if (max <= 0) return { top: 1, ticks: [] }
  const raw = max / 3
  const pow = 10 ** Math.floor(Math.log10(raw))
  const step = Math.max(100, [1, 2, 2.5, 5, 10].map((f) => f * pow).find((s) => s >= raw) ?? 10 * pow)
  const n = Math.ceil(max / step)
  return { top: n * step, ticks: Array.from({ length: n }, (_, i) => (i + 1) * step) }
}

/** Столбики по дням на ширине w и высоте h: посередине своего дня, не толще 18 точек и не шире 70% дня. День с оплатой
 * не ниже 2 точек, чтобы был виден рядом с рекордным. Отрицательный день (возвраты больше оплат) без высоты. */
export function bars(vals: number[], w: number, h: number, top: number): Bar[] {
  const slot = vals.length ? w / vals.length : 0
  const bw = Math.min(18, slot * 0.7)
  return vals.map((v, i) => {
    const bh = v > 0 ? Math.max(2, (v / top) * h) : 0
    return { i, x: i * slot + (slot - bw) / 2, y: h - bh, w: bw, h: bh }
  })
}

/** Нарастающий итог: сколько набралось к концу каждого дня. */
export function running(vals: number[]): number[] {
  let sum = 0
  return vals.map((v) => (sum += v))
}

/** Точки линии итога: начало периода с нуля, дальше конец каждого дня. n дней периода занимают всю ширину w, у
 * идущего дня точек может быть меньше. Итог ниже нуля лежит на нуле. */
export function linePoints(totals: number[], n: number, w: number, h: number, top: number): Point[] {
  const slot = n ? w / n : 0
  return [{ x: 0, y: h }, ...totals.map((v, i) => ({ x: (i + 1) * slot, y: h - (Math.max(0, v) / top) * h }))]
}

export function linePath(pts: Point[]): string {
  return pts.map((p, i) => `${i ? 'L' : 'M'}${round(p.x)},${round(p.y)}`).join('')
}

/** Просвет между линиями: ahead там, где этот период выше прошлого, behind где ниже. Линии одной сетки, поэтому
 * каждый отрезок это трапеция, а где они пересеклись, два треугольника. */
export function gaps(cur: Point[], prev: Point[]): { ahead: string; behind: string } {
  const out = { ahead: '', behind: '' }
  const n = Math.min(cur.length, prev.length)
  for (let i = 1; i < n; i++) {
    const [a, b, c, d] = [cur[i - 1]!, cur[i]!, prev[i - 1]!, prev[i]!]
    const d0 = c.y - a.y
    const d1 = d.y - b.y
    if (d0 * d1 >= 0) {
      if (d0 || d1) out[d0 + d1 > 0 ? 'ahead' : 'behind'] += poly([a, b, d, c])
      continue
    }
    const f = d0 / (d0 - d1)
    const m = { x: a.x + (b.x - a.x) * f, y: a.y + (b.y - a.y) * f }
    out[d0 > 0 ? 'ahead' : 'behind'] += poly([a, m, c])
    out[d1 > 0 ? 'ahead' : 'behind'] += poly([m, b, d])
  }
  return out
}

const round = (v: number) => Math.round(v * 100) / 100
const poly = (pts: Point[]) => linePath(pts) + 'Z'

/** Разводит две подписи у правого края, чтобы они не легли друг на друга и не вышли за высоту h. */
export function spread(a: number, b: number, gap: number, h: number): [number, number] {
  if (Math.abs(a - b) >= gap) return [a, b]
  const [top, low] = a <= b ? [a, b] : [b, a]
  const mid = Math.min(h - gap / 2, Math.max(gap / 2, (top + low) / 2))
  return a <= b ? [mid - gap / 2, mid + gap / 2] : [mid + gap / 2, mid - gap / 2]
}

/** Номер самого большого дня, -1 без оплат. */
export function best(vals: number[]): number {
  const max = Math.max(0, ...vals)
  return max > 0 ? vals.indexOf(max) : -1
}

/** Дни группами по size от конца: последняя группа кончается сегодня, первая может быть короче. */
export function groups(n: number, size: number): [number, number][] {
  const out: [number, number][] = []
  for (let b = n - 1; b >= 0; b -= size) out.unshift([Math.max(0, b - size + 1), b])
  return out
}

/** Сумма значений в каждой группе дней. */
export function sums(vals: number[], ranges: [number, number][]): number[] {
  return ranges.map(([a, b]) => vals.slice(a, b + 1).reduce((s, v) => s + v, 0))
}

/** Подпись деления в рублях из копеек: «500», «5 тыс», «1,5 млн». */
export function tickLabel(kop: number): string {
  const rub = kop / 100
  if (rub >= 1_000_000) return `${(rub / 1_000_000).toLocaleString('ru-RU')} млн`
  if (rub >= 1000) return `${(rub / 1000).toLocaleString('ru-RU')} тыс`
  return rub.toLocaleString('ru-RU')
}

/** Номер дня под курсором x на ширине w из n дней: весь день целиком, а не только столбик. */
export function slotAt(x: number, w: number, n: number): number {
  if (n < 1 || w <= 0) return 0
  return Math.min(n - 1, Math.max(0, Math.floor((x / w) * n)))
}
