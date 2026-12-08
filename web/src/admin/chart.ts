// Геометрия графика выручки: линия периода, пунктир прошлого периода, круглые деления оси. Только числа
// и пути SVG, рисует AreaChart.svelte.

export type Pt = [number, number]

/** Верх графика: на десятую выше наибольшего значения, чтобы пик не упирался в край. */
export function top(vals: number[]): number {
  return Math.max(0, ...vals) * 1.1 || 1
}

/** Круглые деления оси до верха графика: не больше трёх, шаг вида 5 000, 10 000, не меньше рубля. */
export function ticks(max: number): number[] {
  if (max <= 0) return []
  const limit = top([max])
  const raw = limit / 3
  const pow = 10 ** Math.floor(Math.log10(raw))
  const step = Math.max(100, [1, 2, 2.5, 5, 10].map((f) => f * pow).find((s) => s >= raw) ?? 10 * pow)
  const out: number[] = []
  for (let t = step; t <= limit; t += step) out.push(t)
  return out
}

/** Точки ряда на ширине w и высоте h: отрицательный день (возвраты больше оплат) лежит на нуле. */
export function points(vals: number[], w: number, h: number, topValue: number): Pt[] {
  const n = vals.length
  return vals.map((v, i) => [n > 1 ? (i / (n - 1)) * w : w / 2, h - (Math.max(0, v) / topValue) * h])
}

/** Плавная линия через точки: изгибы с опорами посередине, без выбросов выше и ниже точек. */
export function smooth(pts: Pt[]): string {
  if (pts.length === 0) return ''
  const r = (n: number) => Math.round(n * 100) / 100
  let d = `M${r(pts[0]![0])},${r(pts[0]![1])}`
  for (let i = 0; i < pts.length - 1; i++) {
    const [x0, y0] = pts[i]!
    const [x1, y1] = pts[i + 1]!
    const cx = r((x0 + x1) / 2)
    d += ` C${cx},${r(y0)} ${cx},${r(y1)} ${r(x1)},${r(y1)}`
  }
  return d
}

/** Заливка под линией до нуля. */
export function area(pts: Pt[], h: number): string {
  if (pts.length < 2) return ''
  return `${smooth(pts)} L${pts.at(-1)![0]},${h} L${pts[0]![0]},${h} Z`
}

/** Подпись деления в рублях из копеек: «500», «5 тыс», «1,5 млн». */
export function tickLabel(kop: number): string {
  const rub = kop / 100
  if (rub >= 1_000_000) return `${(rub / 1_000_000).toLocaleString('ru-RU')} млн`
  if (rub >= 1000) return `${(rub / 1000).toLocaleString('ru-RU')} тыс`
  return rub.toLocaleString('ru-RU')
}

/** Номер ближайшей точки к x на ширине w. */
export function nearest(x: number, w: number, n: number): number {
  if (n < 2 || w <= 0) return 0
  return Math.min(n - 1, Math.max(0, Math.round((x / w) * (n - 1))))
}
