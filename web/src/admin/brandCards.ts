import { GUIL_H, GUIL_W, guillocheLines, type Pt } from '../lib/guilloche'
import { sizeText } from './designView'

// Картинка экрана бота из бренда в стиле фирменной карты Mini App: фон цветом бренда с мягким уходом в темноту,
// свет слева сверху, гильош теми же линиями, что у карты, знак (иконка в круге), название крупно и подпись экрана,
// блик стекла поверх. Холст 1280×640, как советует строка фото экрана. Здесь раскладка и рисование по контексту
// canvas; шрифт, файл и сохранение делает вызывающий.

export const CARD_W = 1280
export const CARD_H = 640
/** Поле от края картинки до знака и текста. */
export const PAD = 80
const TEXT_W = CARD_W - 2 * PAD
const NAME_MAX = 72
const NAME_MIN = 44
const CAPTION = 44
const ICON = 120
const FONT = 'Onest, system-ui, sans-serif'

export interface CardInput {
  name: string // название, как его видит абонент: своё или имя бота
  accent: string // цвет бренда, #rrggbb
  accentText: string // цвет текста на цвете бренда, #rrggbb
  icon: CanvasImageSource | null // иконка кабинета; не загрузилась: первая буква названия
  caption: string // подпись экрана, пусто: без подписи
  seed: number // рисунок гильоша
}

type RGB = [number, number, number]
const WHITE: RGB = [255, 255, 255]
const BLACK: RGB = [0, 0, 0]

const font = (weight: number, size: number) => `${weight} ${size}px ${FONT}`

function rgb(hex: string): RGB | null {
  if (!/^#[0-9a-f]{6}$/i.test(hex)) return null
  return [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as RGB
}

const rgba = (c: RGB | null, a: number) => `rgba(${(c ?? WHITE).join(', ')}, ${+a.toFixed(3)})`
const hexOf = (c: RGB) => '#' + c.map((x) => x.toString(16).padStart(2, '0')).join('')

function lum(c: RGB): number {
  const [r, g, b] = c.map((x) => {
    const s = x / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}

function contrast(a: RGB, b: RGB): number {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p)
  return (x! + 0.05) / (y! + 0.05)
}

/** Тёмный край фона: цвет бренда темнее на 28%. Тёмный текст на светлом бренде должен держать 4.5 и там:
 * затемнение меньше, на пределе без него. Не цвет: как есть. */
export function deepOf(accent: string, text: string): string {
  const a = rgb(accent)
  const t = rgb(text)
  if (!a || !t) return accent
  for (let k = 7; k > 0; k--) {
    const c = a.map((x) => Math.round(x * (1 - k * 0.04))) as RGB
    if (contrast(c, t) >= 4.5) return hexOf(c)
  }
  return accent
}

/** Концы линии градиента, как у CSS linear-gradient(<deg>deg) на прямоугольнике w×h. */
export function cssLine(w: number, h: number, deg: number): [number, number, number, number] {
  const r = (deg * Math.PI) / 180
  const dx = Math.sin(r)
  const dy = -Math.cos(r)
  const half = (Math.abs(w * dx) + Math.abs(h * dy)) / 2
  return [w / 2 - dx * half, h / 2 - dy * half, w / 2 + dx * half, h / 2 + dy * half]
}

/** Две строки: разрыв, при котором длинная строка короче всего, при равенстве длиннее первая. Сначала между
 * словами, слово шире поля рвётся по буквам. Не влезло и так: первая строка сколько влезет, вторая с многоточием. */
function twoLines(text: string, w: (s: string) => number, width: number): string[] {
  const words = text.split(' ')
  const chars = [...text]
  const byWords = words.slice(1).map((_, i): [string, string] => [words.slice(0, i + 1).join(' '), words.slice(i + 1).join(' ')])
  const byChars = chars.slice(1).map((_, i): [string, string] => [chars.slice(0, i + 1).join('').trimEnd(), chars.slice(i + 1).join('').trimStart()])
  for (const cuts of [byWords, byChars]) {
    let pick: [string, string] | null = null
    let widest = Infinity
    for (const pair of cuts) {
      const m = Math.max(w(pair[0]), w(pair[1]))
      if (m <= width && m <= widest) [pick, widest] = [pair, m]
    }
    if (pick) return pick
  }
  let n = chars.length
  while (n > 1 && w(chars.slice(0, n).join('')) > width) n--
  const rest = chars.slice(n)
  while (rest.length && w(rest.join('').trim() + '…') > width) rest.pop()
  return [chars.slice(0, n).join('').trimEnd(), rest.join('').trim() + '…']
}

/** Название на картинке: размер и строки. Одной строкой от 72 до 44 точек; не влезло и в 44, две строки по 44. */
export function fitName(ctx: CanvasRenderingContext2D, name: string, width = TEXT_W): { size: number; lines: string[] } {
  const text = name.trim().replace(/\s+/g, ' ')
  if (!text) return { size: NAME_MAX, lines: [] }
  const w = (s: string, size: number) => {
    ctx.font = font(600, size)
    return ctx.measureText(s).width
  }
  const full = w(text, NAME_MAX)
  if (full <= width) return { size: NAME_MAX, lines: [text] }
  // Ширина текста растёт с размером шрифта ровно: размер считается сразу, проверка ловит округление.
  for (let size = Math.floor((NAME_MAX * width) / full); size >= NAME_MIN; size--) {
    if (w(text, size) <= width) return { size, lines: [text] }
  }
  return { size: NAME_MIN, lines: twoLines(text, (s) => w(s, NAME_MIN), width) }
}

// Пятно света, как radial-gradient карты: эллипс растянутым кругом, цвет к краю пятна уходит в прозрачный.
function glow(ctx: CanvasRenderingContext2D, cx: number, cy: number, rx: number, ry: number, color: RGB, alpha: number, end: number) {
  const k = ry / rx
  ctx.save()
  ctx.translate(cx, cy)
  ctx.scale(1, k)
  const g = ctx.createRadialGradient(0, 0, 0, 0, 0, rx)
  g.addColorStop(0, rgba(color, alpha))
  g.addColorStop(end, rgba(color, 0))
  ctx.fillStyle = g
  ctx.fillRect(-cx, -cy / k, CARD_W, CARD_H / k)
  ctx.restore()
}

const LAYERS = [
  { key: 'field', alpha: 0.1, width: 0.45 },
  { key: 'waves', alpha: 0.14, width: 0.8 },
  { key: 'rose', alpha: 0.12, width: 0.5 },
] as const

// Гильош карты на всю картинку с обрезкой по высоте (как xMidYMid slice у карты), белым 10-14%, слева тише,
// как под маской карты под углом 104°.
function guilloche(ctx: CanvasRenderingContext2D, seed: number) {
  const g = guillocheLines(seed)
  const s = Math.max(CARD_W / GUIL_W, CARD_H / GUIL_H)
  const at = ([x, y]: Pt): Pt => [(CARD_W - GUIL_W * s) / 2 + x * s, (CARD_H - GUIL_H * s) / 2 + y * s]
  ctx.lineJoin = 'round'
  for (const layer of LAYERS) {
    ctx.beginPath()
    for (const line of g[layer.key]) line.forEach((p, i) => (i ? ctx.lineTo(...at(p)) : ctx.moveTo(...at(p))))
    if (layer.key === 'rose') {
      for (const ring of g.rings) {
        const [x, y] = at([ring.x, ring.y])
        ctx.moveTo(x + ring.r * s, y)
        ctx.arc(x, y, ring.r * s, 0, Math.PI * 2)
      }
    }
    const fade = ctx.createLinearGradient(...cssLine(CARD_W, CARD_H, 104))
    fade.addColorStop(0.1, rgba(WHITE, layer.alpha * 0.25))
    fade.addColorStop(0.42, rgba(WHITE, layer.alpha * 0.6))
    fade.addColorStop(0.68, rgba(WHITE, layer.alpha))
    ctx.strokeStyle = fade
    ctx.lineWidth = layer.width * s
    ctx.stroke()
  }
}

// Знак, как на карте: иконка в круге 120 точек у левого верхнего края и тонкое кольцо цветом текста. Иконки нет:
// первая буква названия на лёгкой подложке.
function mark(ctx: CanvasRenderingContext2D, c: CardInput) {
  const r = ICON / 2
  const ink = rgb(c.accentText)
  ctx.save()
  ctx.beginPath()
  ctx.arc(PAD + r, PAD + r, r, 0, Math.PI * 2)
  ctx.clip()
  if (c.icon) {
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(c.icon, PAD, PAD, ICON, ICON)
  } else {
    ctx.fillStyle = rgba(ink, 0.14)
    ctx.fillRect(PAD, PAD, ICON, ICON)
    ctx.fillStyle = c.accentText
    ctx.font = font(600, 56)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(([...c.name.trim()][0] ?? '').toUpperCase(), PAD + r, PAD + r)
  }
  ctx.restore()
  ctx.beginPath()
  ctx.arc(PAD + r, PAD + r, r + 1, 0, Math.PI * 2)
  ctx.strokeStyle = rgba(ink, 0.24)
  ctx.lineWidth = 2
  ctx.stroke()
}

// Название крупно и подпись экрана под ним у нижнего левого края, как срок на карте Mini App.
function words(ctx: CanvasRenderingContext2D, c: CardInput) {
  const { size, lines } = fitName(ctx, c.name)
  const step = Math.round(size * 1.16)
  const base = CARD_H - PAD
  const last = c.caption ? base - CAPTION - 22 : base
  ctx.textAlign = 'left'
  ctx.textBaseline = 'alphabetic'
  ctx.fillStyle = c.accentText
  ctx.font = font(600, size)
  lines.forEach((l, i) => ctx.fillText(l, PAD, last - (lines.length - 1 - i) * step))
  if (!c.caption) return
  ctx.font = font(500, CAPTION)
  ctx.globalAlpha = 0.82
  ctx.fillText(c.caption, PAD, base, TEXT_W)
  ctx.globalAlpha = 1
}

// Блик стекла, как у карты: полоса под 102°, у верхнего края ярче (маска карты сверху вниз до 45%).
function glass(ctx: CanvasRenderingContext2D) {
  const g = ctx.createLinearGradient(...cssLine(CARD_W, CARD_H, 102))
  g.addColorStop(0.36, rgba(WHITE, 0))
  g.addColorStop(0.47, rgba(WHITE, 0.1))
  g.addColorStop(0.55, rgba(WHITE, 0.04))
  g.addColorStop(0.64, rgba(WHITE, 0))
  ctx.fillStyle = g
  const strips = 8
  for (let i = 0; i < strips; i++) {
    const mid = (i + 0.5) / strips
    ctx.globalAlpha = mid <= 0.2 ? 1 : 1 - (0.55 * (mid - 0.2)) / 0.8
    ctx.fillRect(0, (i * CARD_H) / strips, CARD_W, CARD_H / strips)
  }
  ctx.globalAlpha = 1
}

/** Рисует картинку экрана на холсте CARD_W×CARD_H. */
export function drawCard(ctx: CanvasRenderingContext2D, c: CardInput): void {
  const bg = ctx.createLinearGradient(...cssLine(CARD_W, CARD_H, 158))
  bg.addColorStop(0, c.accent)
  bg.addColorStop(1, deepOf(c.accent, c.accentText))
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, CARD_W, CARD_H)
  glow(ctx, 0.06 * CARD_W, -0.08 * CARD_H, 1.2 * CARD_W, 0.85 * CARD_H, WHITE, 0.13, 0.55)
  glow(ctx, 1.04 * CARD_W, 1.12 * CARD_H, 0.9 * CARD_W, CARD_H, BLACK, 0.28, 0.62)
  guilloche(ctx, c.seed)
  mark(ctx, c)
  words(ctx, c)
  glass(ctx)
}

/** Качество JPEG по очереди: картинка тяжелее предела фото сжимается сильнее. */
export const QUALITIES = [0.9, 0.8, 0.7]

/** Файл картинки JPEG не тяжелее max: качество 0.9, тяжелее предела 0.8, потом 0.7. Не уложилась и в 0.7 или
 * браузер не отдал файл: ошибка с текстом для владельца, картинка не уходит на сервер. */
export async function cardFile(canvas: Pick<HTMLCanvasElement, 'toBlob'>, max: number): Promise<Blob> {
  let got = false
  for (const q of QUALITIES) {
    const b = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', q))
    got ||= !!b
    if (b && b.size <= max) return b
  }
  throw new Error(got ? `Картинка тяжелее ${sizeText(max)} даже при сжатии` : 'Браузер не отдал файл картинки')
}
