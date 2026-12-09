// Помощники рисунков значков на сетке 24: контуры для атрибута d и элементы разметки svg. Детали внутри формы
// вырезаются вложенным контуром (на svg правило evenodd), поэтому прорезь пересекать другую прорезь не должна.

const n = (v: number) => String(Math.round(v * 100) / 100)

/** Скруглённый прямоугольник одним контуром. */
export function rr(x: number, y: number, w: number, h: number, r: number): string {
  const a = `${n(r)} ${n(r)} 0 0 1`
  return (
    `M${n(x + r)} ${n(y)}H${n(x + w - r)}A${a} ${n(x + w)} ${n(y + r)}V${n(y + h - r)}A${a} ${n(x + w - r)} ${n(y + h)}` +
    `H${n(x + r)}A${a} ${n(x)} ${n(y + h - r)}V${n(y + r)}A${a} ${n(x + r)} ${n(y)}Z`
  )
}

/** Круг одним контуром. */
export function ci(cx: number, cy: number, r: number): string {
  return `M${n(cx - r)} ${n(cy)}a${n(r)} ${n(r)} 0 1 0 ${n(2 * r)} 0a${n(r)} ${n(r)} 0 1 0 ${n(-2 * r)} 0Z`
}

/** Эллипс одним контуром. */
export function el(cx: number, cy: number, rx: number, ry: number): string {
  return `M${n(cx - rx)} ${n(cy)}a${n(rx)} ${n(ry)} 0 1 0 ${n(2 * rx)} 0a${n(rx)} ${n(ry)} 0 1 0 ${n(-2 * rx)} 0Z`
}

/** Капсула толщиной w между двумя точками: прорезь или черта. */
export function bar(x1: number, y1: number, x2: number, y2: number, w: number): string {
  const len = Math.hypot(x2 - x1, y2 - y1) || 1
  const r = w / 2
  const nx = (-(y2 - y1) / len) * r
  const ny = ((x2 - x1) / len) * r
  const a = `${n(r)} ${n(r)} 0 0 0`
  return `M${n(x1 + nx)} ${n(y1 + ny)}L${n(x2 + nx)} ${n(y2 + ny)}A${a} ${n(x2 - nx)} ${n(y2 - ny)}L${n(x1 - nx)} ${n(y1 - ny)}A${a} ${n(x1 + nx)} ${n(y1 + ny)}Z`
}

/** Многоугольник со скруглёнными углами: r отступ от вершины вдоль сторон. */
export function poly(pts: [number, number][], r: number): string {
  const at = (i: number) => pts[(i + pts.length) % pts.length] as [number, number]
  const toward = (p: [number, number], q: [number, number]) => {
    const d = Math.hypot(q[0] - p[0], q[1] - p[1]) || 1
    const k = Math.min(r, d / 2) / d
    return `${n(p[0] + (q[0] - p[0]) * k)} ${n(p[1] + (q[1] - p[1]) * k)}`
  }
  let d = `M${toward(at(0), at(1))}`
  for (let i = 1; i <= pts.length; i++) d += `L${toward(at(i), at(i - 1))}Q${n(at(i)[0])} ${n(at(i)[1])} ${toward(at(i), at(i + 1))}`
  return d + 'Z'
}

/** Крест одним контуром с круглыми концами: плюс внутри формы вырезается целиком. */
export function cross(cx: number, cy: number, len: number, w: number): string {
  const h = w / 2
  const l = len / 2
  const a = `${n(h)} ${n(h)} 0 0 1`
  return (
    `M${n(cx - h)} ${n(cy - l + h)}A${a} ${n(cx + h)} ${n(cy - l + h)}V${n(cy - h)}H${n(cx + l - h)}A${a} ${n(cx + l - h)} ${n(cy + h)}` +
    `H${n(cx + h)}V${n(cy + l - h)}A${a} ${n(cx - h)} ${n(cy + l - h)}V${n(cy + h)}H${n(cx - l + h)}A${a} ${n(cx - l + h)} ${n(cy - h)}H${n(cx - h)}Z`
  )
}

/** Вершины пятиконечной звезды: внешний радиус ro, внутренний ri. */
export function starPoints(cx: number, cy: number, ro: number, ri: number): [number, number][] {
  const pts: [number, number][] = []
  for (let i = 0; i < 10; i++) {
    const r = i % 2 ? ri : ro
    const a = (Math.PI / 5) * i - Math.PI / 2
    pts.push([cx + r * Math.cos(a), cy + r * Math.sin(a)])
  }
  return pts
}

/** Залитый контур; cls: `b` вторичная часть. */
export const p = (d: string, cls = '') => `<path${cls ? ` class="${cls}"` : ''} d="${d}"/>`
/** Толстая линия простого знака; cls: `b` вторичная часть. */
export const line = (d: string, cls = '') => p(d, cls ? `s ${cls}` : 's')
