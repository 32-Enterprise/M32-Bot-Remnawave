// Гильош на карте, как защитная печать банкноты, три слоя. Поле: тонкие волны поперёк карты, у соседних линий фаза
// сдвинута, они пересекаются сеткой с муаром. Поверх поля редкие длинные волны с большим размахом, как рельеф:
// они видны издалека и ведут взгляд по карте. Розетка у правого края: кружево из копий одной волны
// r = R + A·sin(n·t + сдвиг), внутри цветок, снаружи канат. У каждого сида свой рисунок, считается один раз.
// Линии одни: карта Mini App рисует их путями SVG (guilloche), картинка экрана бота в админке на canvas (guillocheLines).

export const GUIL_W = 358
export const GUIL_H = 226

/** Точка линии в координатах GUIL_W×GUIL_H, с точностью до десятой. */
export type Pt = [number, number]

/** Линии рисунка: ломаные поля, волн и розетки, кольца розетки окружностями. */
export interface GuillocheLines {
  field: Pt[][]
  waves: Pt[][]
  rose: Pt[][]
  rings: { x: number; y: number; r: number }[]
}

export interface Guilloche {
  field: string
  waves: string
  rose: string
}

const lineCache = new Map<number, GuillocheLines>()
const pathCache = new Map<number, Guilloche>()
const f = (n: number) => Math.round(n * 10) / 10
const pt = (x: number, y: number): Pt => [f(x), f(y)]

function field(seed: number): Pt[][] {
  const lines = 30
  const out: Pt[][] = []
  for (let i = 0; i < lines; i++) {
    const y0 = -24 + i * ((GUIL_H + 48) / lines)
    const line: Pt[] = []
    for (let x = -12; x <= GUIL_W + 12; x += 4) {
      line.push(pt(x, y0 + 9 * Math.sin(x / 26 + i * 0.42 + seed) + 4 * Math.sin(x / 61 - i * 0.23)))
    }
    out.push(line)
  }
  return out
}

function waves(seed: number): Pt[][] {
  const lines = 9
  const out: Pt[][] = []
  for (let i = 0; i < lines; i++) {
    const y0 = 6 + i * ((GUIL_H - 12) / (lines - 1))
    const line: Pt[] = []
    for (let x = -12; x <= GUIL_W + 12; x += 6) {
      line.push(pt(x, y0 + 13 * Math.sin(x / 72 + seed * 0.7 + i * 0.2) + 4 * Math.sin(x / 29 - i * 0.6 + seed)))
    }
    out.push(line)
  }
  return out
}

function rose(seed: number): Pick<GuillocheLines, 'rose' | 'rings'> {
  const cx = GUIL_W * (0.87 + 0.02 * Math.sin(seed))
  const cy = GUIL_H * (0.46 + 0.04 * Math.cos(seed * 1.7))
  const out: Pt[][] = []
  for (const [R, A, n, copies] of [
    [40, 32, 9, 9],
    [84, 4, 40, 5],
  ] as const) {
    for (let j = 0; j < copies; j++) {
      const ph = (j / copies) * Math.PI * 2 + seed * 0.5
      const steps = n * 14
      const line: Pt[] = []
      for (let s = 0; s <= steps; s++) {
        const t = (s / steps) * Math.PI * 2
        const r = R + A * Math.sin(n * t + ph)
        line.push(pt(cx + r * Math.cos(t), cy + r * Math.sin(t)))
      }
      out.push(line)
    }
  }
  return { rose: out, rings: [76, 92].map((r) => ({ x: cx, y: cy, r })) }
}

/** Линии рисунка для сида в координатах GUIL_W×GUIL_H. */
export function guillocheLines(seed: number): GuillocheLines {
  let g = lineCache.get(seed)
  if (!g) {
    g = { field: field(seed), waves: waves(seed), ...rose(seed) }
    lineCache.set(seed, g)
  }
  return g
}

const path = (lines: Pt[][]) => lines.map((l) => l.map(([x, y], i) => (i ? 'L' : 'M') + x + ' ' + y).join('')).join('')
const ring = ({ x, y, r }: GuillocheLines['rings'][number]) => `M${f(x - r)} ${f(y)}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0`

/** Рисунок для сида: пути поля, волн и розетки в координатах GUIL_W×GUIL_H. */
export function guilloche(seed: number): Guilloche {
  let g = pathCache.get(seed)
  if (!g) {
    const l = guillocheLines(seed)
    g = { field: path(l.field), waves: path(l.waves), rose: path(l.rose) + l.rings.map(ring).join('') }
    pathCache.set(seed, g)
  }
  return g
}
