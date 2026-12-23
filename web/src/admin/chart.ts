// Геометрия графика выручки: столбик за день, прошлый период ступенькой, круглая шкала. Только числа и пути
// SVG, рисует BarChart.svelte. Выручка по дням дискретная, поэтому без сглаживания.

export interface Bar {
  i: number
  x: number
  y: number
  w: number
  h: number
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

/** Столбики по дням на ширине w и высоте h: посередине своего дня, не толще 24 точек и не шире 60% дня.
 * Отрицательный день (возвраты больше оплат) без высоты. */
export function bars(vals: number[], w: number, h: number, top: number): Bar[] {
  const slot = vals.length ? w / vals.length : 0
  const bw = Math.min(24, slot * 0.6)
  return vals.map((v, i) => {
    const bh = (Math.max(0, v) / top) * h
    return { i, x: i * slot + (slot - bw) / 2, y: h - bh, w: bw, h: bh }
  })
}

/** Путь столбика: верх скруглён на 4 точки (низкий на свою высоту), у основания прямые углы. */
export function barPath(b: Bar): string {
  const r = Math.min(4, b.w / 2, b.h)
  const x2 = b.x + b.w
  const y2 = b.y + b.h
  return `M${b.x},${y2}V${b.y + r}Q${b.x},${b.y} ${b.x + r},${b.y}H${x2 - r}Q${x2},${b.y} ${x2},${b.y + r}V${y2}Z`
}

/** Прошлый период ступенькой: ровная линия через весь день на его высоте, переход к следующему дню отвесно. */
export function steps(vals: number[], w: number, h: number, top: number): string {
  if (vals.length === 0) return ''
  const slot = w / vals.length
  const y = (v: number) => h - (Math.max(0, v) / top) * h
  let d = `M0,${y(vals[0]!)}H${slot}`
  for (let i = 1; i < vals.length; i++) d += `V${y(vals[i]!)}H${(i + 1) * slot}`
  return d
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

/** Шкала счёта (абоненты) до пика: шаг 1, 2, 5 × 10ⁿ, не меньше одного, не больше трёх делений. */
export function countScale(max: number): { top: number; ticks: number[] } {
  if (max <= 0) return { top: 1, ticks: [] }
  const raw = max / 3
  const pow = 10 ** Math.floor(Math.log10(Math.max(raw, 1)))
  const step = Math.max(1, [1, 2, 5, 10].map((f) => f * pow).find((s) => s >= raw) ?? 10 * pow)
  const n = Math.ceil(max / step)
  return { top: n * step, ticks: Array.from({ length: n }, (_, i) => (i + 1) * step) }
}

/** Подпись деления счёта: «20», «1,5 тыс». */
export function countLabel(n: number): string {
  return n >= 1000 ? `${(n / 1000).toLocaleString('ru-RU')} тыс` : n.toLocaleString('ru-RU')
}

/** Столбик из двух частей: нижняя part (подключились), верхняя остаток до total, между ними до 2 точек фона.
 * Скруглён только верх всего столбика. Какие части есть, решают числа, а не высота: низкий столбик тоже из двух. */
export function stackPaths(b: Bar, total: number, part: number): { low: string; high: string } {
  if (total <= 0) return { low: '', high: '' }
  const p = Math.min(Math.max(part, 0), total)
  if (p === total) return { low: barPath(b), high: '' }
  if (p === 0) return { low: '', high: barPath(b) }
  const lowH = (p / total) * b.h
  const restH = b.h - lowH
  const high = { ...b, h: restH - Math.min(2, restH / 2) }
  return { low: `M${b.x},${b.y + restH}h${b.w}v${lowH}h${-b.w}Z`, high: barPath(high) }
}
