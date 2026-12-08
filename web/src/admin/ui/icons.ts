// Значки админки: тот же язык, что в кабинете (app/ui/glyphs.ts): сетка 24, плотные формы цветом текста,
// вторичная часть с прозрачностью, простые знаки толстой линией. Общие понятия берутся из набора кабинета,
// свои значки админки рисуются здесь. Заливку и толщину линий задаёт Icon.svelte.
import { bar, ci, line, p, poly, rr } from '../../lib/glyph'
import { G } from '../../app/ui/glyphs'

/** Полумесяц: круг c без части круга cut, контур по двум дугам между точками пересечения. */
function crescent(cx: number, cy: number, r: number, kx: number, ky: number, kr: number): string {
  const d = Math.hypot(kx - cx, ky - cy)
  const a = (d * d + r * r - kr * kr) / (2 * d)
  const h = Math.sqrt(r * r - a * a)
  const mx = cx + (a * (kx - cx)) / d
  const my = cy + (a * (ky - cy)) / d
  const ox = (h * (ky - cy)) / d
  const oy = (h * (kx - cx)) / d
  const f = (v: number) => String(Math.round(v * 100) / 100)
  const p1 = `${f(mx + ox)} ${f(my - oy)}`
  const p2 = `${f(mx - ox)} ${f(my + oy)}`
  return `M${p1}A${f(r)} ${f(r)} 0 1 0 ${p2}A${f(kr)} ${f(kr)} 0 0 1 ${p1}Z`
}

/** Голова гаечного ключа: круг с прорезью по диагонали вправо вверх. */
function jaw(cx: number, cy: number, r: number, w: number, depth: number): [number, number][] {
  const u: [number, number] = [Math.SQRT1_2, -Math.SQRT1_2]
  const nv: [number, number] = [Math.SQRT1_2, Math.SQRT1_2]
  const half = Math.asin(w / r)
  const from = -Math.PI / 4 + half
  const pts: [number, number][] = []
  for (let i = 0; i <= 20; i++) {
    const a = from + ((2 * Math.PI - 2 * half) * i) / 20
    pts.push([cx + r * Math.cos(a), cy + r * Math.sin(a)])
  }
  pts.push([cx + u[0] * depth - nv[0] * w, cy + u[1] * depth - nv[1] * w], [cx + u[0] * depth + nv[0] * w, cy + u[1] * depth + nv[1] * w])
  return pts
}

const rays = Array.from({ length: 8 }, (_, i) => {
  const a = (Math.PI / 4) * i
  const c = Math.cos(a)
  const s = Math.sin(a)
  return bar(12 + c * 7.25, 12 + s * 7.25, 12 + c * 9.25, 12 + s * 9.25, 2.25)
}).join('')

export const ICONS = {
  pulse: p(rr(3, 12, 4.75, 9, 1.75), 'b') + p(rr(9.63, 3, 4.75, 18, 1.75)) + p(rr(16.25, 8, 4.75, 13, 1.75), 'b'),
  rub: p(ci(12, 12, 9.25), 'b') + line('M10 17.5V6.75h3.25a2.9 2.9 0 0 1 0 5.8H7.75M7.75 15h5.5'),
  users: G.users,
  tag: G.tag,
  chat: G.chat,
  server: p(rr(2.75, 3.25, 18.5, 7.75, 2.5) + ci(7.25, 7.13, 1.4)) + p(rr(2.75, 13, 18.5, 7.75, 2.5) + ci(7.25, 16.88, 1.4), 'b'),
  sliders: line('M3.5 7h17M3.5 17h17', 'b') + p(ci(15, 7, 3.5) + ci(9, 17, 3.5)),
  search: p(ci(10.25, 10.25, 4.5), 'b') + p(ci(10.25, 10.25, 7.25) + ci(10.25, 10.25, 4.5)) + p(bar(15.6, 15.6, 20.25, 20.25, 3)),
  chev: G.chev,
  check: G.check,
  x: G.x,
  more: p(ci(5, 12, 2) + ci(12, 12, 2) + ci(19, 12, 2)),
  clock: G.clock,
  key: G.key,
  alert: G.alert,
  send: G.send,
  cal: G.calendarPlus,
  coinp: p(ci(10, 14, 7.5) + ci(10, 14, 4.75) + ci(10, 14, 3.5), 'b') + line('M18.5 2.75v6.5M15.25 6h6.5'),
  ticket: G.ticket,
  link: G.link,
  up: line('M12 19.5V5M6.75 10 12 4.75 17.25 10'),
  dn: line('M12 4.5V19M6.75 14 12 19.25 17.25 14'),
  bell:
    p('M12 2.5a6.5 6.5 0 0 1 6.5 6.5v3.5l1.65 2.75a1.1 1.1 0 0 1-.95 1.65H4.8a1.1 1.1 0 0 1-.95-1.65L5.5 12.5V9A6.5 6.5 0 0 1 12 2.5z') +
    p('M9.25 18.5h5.5a2.75 2.75 0 0 1-5.5 0z', 'b'),
  wrench: p(bar(4.5, 19.5, 13, 11, 4.25)) + p(poly(jaw(15.25, 8.75, 6, 1.9, 0.75), 0.3)),
  shield: G.shield,
  refresh: G.refresh,
  list: p(ci(4.75, 6, 1.75) + ci(4.75, 12, 1.75) + ci(4.75, 18, 1.75)) + p(bar(9.5, 6, 20, 6, 2.5) + bar(9.5, 12, 20, 12, 2.5) + bar(9.5, 18, 16, 18, 2.5), 'b'),
  sun: p(ci(12, 12, 4.75)) + p(rays, 'b'),
  moon: p(crescent(11, 13, 8.5, 17.5, 7, 6.75)) + p(poly([[18.5, 2.5], [19.4, 4.6], [21.5, 5.5], [19.4, 6.4], [18.5, 8.5], [17.6, 6.4], [15.5, 5.5], [17.6, 4.6]], 0.35), 'b'),
  laptop: G.laptop,
  out: G.out,
  doc: G.doc,
  drop: p('M12 2.5s6.75 6.6 6.75 11.5a6.75 6.75 0 0 1-13.5 0C5.25 9.1 12 2.5 12 2.5z' + bar(8.75, 13.75, 9.25, 16.75, 1.75)),
  layout: p(rr(2.75, 3, 18.5, 5.5, 2)) + p(rr(2.75, 10.25, 6.5, 10.75, 2), 'b') + p(rr(11, 10.25, 10.25, 10.75, 2)),
  idcard: p(rr(2.25, 4.5, 19.5, 15, 3), 'b') + p(ci(8.25, 10, 2.5) + 'M4.75 16.25a3.5 3.25 0 0 1 7 0z' + bar(14.5, 10, 18.5, 10, 2) + bar(14.5, 14, 17, 14, 2)),
  phone: G.iphone,
  move: line('M4 7.5h13M13.75 4 17.25 7.5 13.75 11') + line('M20 16.5H7M10.25 13 6.75 16.5l3.5 3.5', 'b'),
  chevd: G.chevDown,
  chevu: line('m7 14 5-5 5 5'),
  plus: G.plus,
  copy: G.copy,
  lock: line('M8 10.5V7.75a4 4 0 0 1 8 0v2.75', 'b') + p(rr(4.25, 10, 15.5, 11.5, 3) + bar(12, 14.25, 12, 17.25, 2.25)),
  layers: p(poly([[12, 2.75], [21.25, 8], [12, 13.25], [2.75, 8]], 1.5)) + line('M3.5 12.75 12 17.5l8.5-4.75M3.5 16.75 12 21.5l8.5-4.75', 'b'),
  card: G.card,
  menu: line('M4.5 6.5h15M4.5 12h15M4.5 17.5h15'),
  eye:
    p('M12 4.75c5.5 0 9.25 5.05 9.9 6.65a1.6 1.6 0 0 1 0 1.2c-.65 1.6-4.4 6.65-9.9 6.65S2.75 14.2 2.1 12.6a1.6 1.6 0 0 1 0-1.2C2.75 9.8 6.5 4.75 12 4.75z' + ci(12, 12, 4.25)) +
    p(ci(12, 12, 2.5)),
} as const

export type IconName = keyof typeof ICONS
