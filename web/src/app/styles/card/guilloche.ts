// Гильош на карте, как защитная печать банкноты, два слоя. Поле: тонкие волны поперёк карты, у соседних линий фаза
// сдвинута, они пересекаются сеткой с муаром. Розетка у правого края: кружево из копий одной волны
// r = R + A·sin(n·t + сдвиг), внутри цветок, снаружи канат. У каждого сида свой рисунок, считается один раз.

export const GUIL_W = 358
export const GUIL_H = 226

export interface Guilloche {
  field: string
  rose: string
}

const cache = new Map<number, Guilloche>()
const f = (n: number) => Math.round(n * 10) / 10

function field(seed: number): string {
  const lines = 30
  let d = ''
  for (let i = 0; i < lines; i++) {
    const y0 = -24 + i * ((GUIL_H + 48) / lines)
    for (let x = -12; x <= GUIL_W + 12; x += 4) {
      const y = y0 + 9 * Math.sin(x / 26 + i * 0.42 + seed) + 4 * Math.sin(x / 61 - i * 0.23)
      d += (x === -12 ? 'M' : 'L') + f(x) + ' ' + f(y)
    }
  }
  return d
}

function rose(seed: number): string {
  const cx = GUIL_W * (0.87 + 0.02 * Math.sin(seed))
  const cy = GUIL_H * (0.46 + 0.04 * Math.cos(seed * 1.7))
  let d = ''
  for (const [R, A, n, copies] of [
    [40, 32, 9, 9],
    [84, 4, 40, 5],
  ] as const) {
    for (let j = 0; j < copies; j++) {
      const ph = (j / copies) * Math.PI * 2 + seed * 0.5
      const steps = n * 14
      for (let s = 0; s <= steps; s++) {
        const t = (s / steps) * Math.PI * 2
        const r = R + A * Math.sin(n * t + ph)
        d += (s ? 'L' : 'M') + f(cx + r * Math.cos(t)) + ' ' + f(cy + r * Math.sin(t))
      }
    }
  }
  const ring = (r: number) => `M${f(cx - r)} ${f(cy)}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0`
  return d + ring(76) + ring(92)
}

/** Рисунок для сида: пути поля и розетки в координатах GUIL_W×GUIL_H. */
export function guilloche(seed: number): Guilloche {
  let g = cache.get(seed)
  if (!g) {
    g = { field: field(seed), rose: rose(seed) }
    cache.set(seed, g)
  }
  return g
}
