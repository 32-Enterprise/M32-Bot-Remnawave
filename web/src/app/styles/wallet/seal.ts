// Гильош-медальон сцены, как печать на банкноте: кольцо из сплетённых прядей r = R + a·sin(nθ + сдвиг пряди)
// между тонкими ободками. Медальон шире, чем выше: обнимает число и подпись, не залезая на круги действий.

/** Кольцо: радиус, размах волны, число волн, число прядей. */
type Ring = [r: number, a: number, n: number, k: number]

export const SEAL_W = 330
export const SEAL_H = 236
const RINGS: Ring[] = [
  [112, 0, 1, 1],
  [116, 0, 1, 1],
  [137, 14, 30, 8],
  [158, 0, 1, 1],
  [162, 0, 1, 1],
]

/** Путь медальона в координатах с центром в нуле. */
export function sealPath(rings: Ring[] = RINGS, w = SEAL_W, h = SEAL_H): string {
  const sy = h / w
  const out: string[] = []
  for (const [R, a, n, k] of rings) {
    const steps = Math.max(240, n * 16)
    for (let j = 0; j < k; j++) {
      const ph = (j / k) * Math.PI * 2
      for (let s = 0; s <= steps; s++) {
        const t = (s / steps) * Math.PI * 2
        const r = R + a * Math.sin(n * t + ph)
        out.push((s ? 'L' : 'M') + (r * Math.cos(t)).toFixed(1) + ' ' + (r * Math.sin(t) * sy).toFixed(1))
      }
    }
  }
  return out.join('')
}

let cached = ''

/** Путь считается один раз на страницу. */
export function seal(): string {
  if (!cached) cached = sealPath()
  return cached
}
