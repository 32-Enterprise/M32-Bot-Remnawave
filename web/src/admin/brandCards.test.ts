import { describe, expect, it } from 'vitest'
import { guillocheLines } from '../lib/guilloche'
import { CARD_H, CARD_W, cardFile, cssLine, deepOf, drawCard, fitName, PAD, type CardInput } from './brandCards'
import { shownName } from './miniappView'

// Холст в happy-dom не рисует: картинку рисует подменённый контекст. Ширина текста по ширине знака (0.6 размера
// шрифта), каждый вызов записывается по порядку со шрифтом, цветом, прозрачностью и выравниванием в момент вызова.
interface Call {
  op: string
  args: unknown[]
  font: string
  fill: unknown
  stroke: unknown
  alpha: number
  align: string
}
interface Grad {
  kind: 'linear' | 'radial'
  args: number[]
  stops: [number, string][]
}

const px = (font: string) => Number(/(\d+(?:\.\d+)?)px/.exec(font)?.[1] ?? 10)
const OPS = ['fillRect', 'fillText', 'beginPath', 'moveTo', 'lineTo', 'arc', 'stroke', 'fill', 'save', 'restore', 'clip', 'drawImage', 'translate', 'scale']

function fakeCtx() {
  const calls: Call[] = []
  const grads: Grad[] = []
  const gradient =
    (kind: Grad['kind']) =>
    (...args: number[]) => {
      const g = { kind, args, stops: [] as [number, string][], addColorStop: (at: number, c: string) => void g.stops.push([at, c]) }
      grads.push(g)
      return g
    }
  const ctx: Record<string, unknown> = {
    font: '10px sans-serif',
    fillStyle: '#000000',
    strokeStyle: '#000000',
    lineWidth: 1,
    globalAlpha: 1,
    textAlign: 'start',
    textBaseline: 'alphabetic',
    lineJoin: 'miter',
    imageSmoothingQuality: 'low',
    measureText: (text: string) => ({ width: [...text].length * px(String(ctx.font)) * 0.6 }),
    createLinearGradient: gradient('linear'),
    createRadialGradient: gradient('radial'),
  }
  for (const op of OPS) {
    ctx[op] = (...args: unknown[]) =>
      void calls.push({ op, args, font: String(ctx.font), fill: ctx.fillStyle, stroke: ctx.strokeStyle, alpha: Number(ctx.globalAlpha), align: String(ctx.textAlign) })
  }
  return { ctx: ctx as unknown as CanvasRenderingContext2D, calls, grads }
}

const icon = { width: 512, height: 512 } as unknown as CanvasImageSource
const card = (over: Partial<CardInput> = {}): CardInput => ({ name: 'Север VPN', accent: '#1f6f5c', accentText: '#ffffff', icon, caption: 'Моя подписка', seed: 3, ...over })
const texts = (calls: Call[]) => calls.filter((c) => c.op === 'fillText')
const width = (c: Call) => [...String(c.args[0])].length * px(c.font) * 0.6

describe('название на картинке', () => {
  // Сначала одной строкой от 72 до 44 точек, дальше перенос в две строки по 44, ни одна строка не шире поля текста.
  const cases: { name: string; title: string; fallback: string; size: number; lines: string[] }[] = [
    { name: 'короткое', title: 'Север VPN', fallback: 'Бот Севера', size: 72, lines: ['Север VPN'] },
    { name: 'ужимается в одну строку', title: 'Северное сияние для дома и работы', fallback: '', size: 56, lines: ['Северное сияние для дома и работы'] },
    {
      name: 'длинное, 45 знаков',
      title: 'Северный ветер: быстрый VPN для дома и друзей',
      fallback: '',
      size: 44,
      lines: ['Северный ветер: быстрый', 'VPN для дома и друзей'],
    },
    { name: 'латиница', title: 'Northern Lights VPN', fallback: '', size: 72, lines: ['Northern Lights VPN'] },
    { name: 'пустое название: имя бота', title: '  ', fallback: 'Бот Севера', size: 72, lines: ['Бот Севера'] },
    { name: 'одно слово в 45 знаков', title: 'Ж'.repeat(45), fallback: '', size: 44, lines: ['Ж'.repeat(23), 'Ж'.repeat(22)] },
  ]

  for (const c of cases) {
    it(c.name, () => {
      const { ctx, calls } = fakeCtx()
      expect(fitName(ctx, shownName(c.title, c.fallback))).toEqual({ size: c.size, lines: c.lines })
      drawCard(ctx, card({ name: shownName(c.title, c.fallback) }))
      const name = texts(calls).filter((t) => t.font.startsWith('600'))
      expect(name.map((t) => t.args[0])).toEqual(c.lines)
      for (const t of name) {
        expect(px(t.font), t.font).toBe(c.size)
        expect(Number(t.args[1])).toBeGreaterThanOrEqual(PAD)
        expect(Number(t.args[1]) + width(t)).toBeLessThanOrEqual(CARD_W - PAD)
      }
    })
  }

  it('не влезло и в две строки: конец второй многоточием, за край ничего', () => {
    const { ctx } = fakeCtx()
    const { size, lines } = fitName(ctx, 'Ж'.repeat(120))
    expect([size, lines.length]).toEqual([44, 2])
    expect(lines[1]!.endsWith('…')).toBe(true)
    for (const l of lines) expect([...l].length * size * 0.6).toBeLessThanOrEqual(CARD_W - 2 * PAD)
  })
})

describe('картинка экрана в стиле карты', () => {
  it('1280 на 640 по порядку: фон бренда, свет, гильош, знак, название, подпись, блик поверх', () => {
    const { ctx, calls, grads } = fakeCtx()
    drawCard(ctx, card())
    expect(calls[0]).toMatchObject({ op: 'fillRect', args: [0, 0, CARD_W, CARD_H] })
    expect(grads[0]).toMatchObject({ kind: 'linear', args: cssLine(CARD_W, CARD_H, 158) })
    expect(grads[0]!.stops[0]).toEqual([0, '#1f6f5c'])
    const at = (op: string, from = 0) => calls.findIndex((c, i) => i >= from && c.op === op)
    const lastStroke = calls.map((c) => c.op).lastIndexOf('stroke')
    const img = at('drawImage')
    const firstText = at('fillText')
    expect(at('stroke')).toBeGreaterThan(0)
    expect(img).toBeGreaterThan(at('stroke'))
    expect(firstText).toBeGreaterThan(img)
    expect(texts(calls).map((t) => [t.args[0], t.font.split(' ').slice(0, 2).join(' '), t.fill])).toEqual([
      ['Север VPN', '600 72px', '#ffffff'],
      ['Моя подписка', '500 44px', '#ffffff'],
    ])
    // Блик стекла после текста, как у карты Mini App; за ним ничего не рисуется.
    const blick = calls.findIndex((c, i) => i > firstText && c.op === 'fillRect')
    expect(blick).toBeGreaterThan(lastStroke)
    expect(calls.slice(blick).every((c) => c.op === 'fillRect' || c.op === 'save' || c.op === 'restore')).toBe(true)
  })

  it('гильош теми же линиями, что у карты Mini App, белым 10-14%', () => {
    const { ctx, calls, grads } = fakeCtx()
    drawCard(ctx, card({ seed: 7 }))
    const g = guillocheLines(7)
    const strokes = calls.filter((c) => c.op === 'stroke')
    const lines = calls.slice(0, calls.indexOf(strokes[2]!)).filter((c) => c.op === 'moveTo')
    expect(lines).toHaveLength(g.field.length + g.waves.length + g.rose.length + g.rings.length)
    for (const s of strokes.slice(0, 3)) {
      const grad = grads.find((x) => x === (s.stroke as unknown))
      const alphas = grad!.stops.map(([, c]) => Number(/rgba\(255, 255, 255, ([0-9.]+)\)/.exec(c)?.[1]))
      expect(Math.max(...alphas)).toBeGreaterThanOrEqual(0.1)
      expect(Math.max(...alphas)).toBeLessThanOrEqual(0.14)
    }
  })

  it('иконка 120 точек в круге у левого верхнего края, без иконки буква названия', () => {
    const own = fakeCtx()
    drawCard(own.ctx, card())
    const clip = own.calls.findIndex((c) => c.op === 'clip')
    expect(own.calls[clip - 1]).toMatchObject({ op: 'arc', args: [PAD + 60, PAD + 60, 60, 0, Math.PI * 2] })
    expect(own.calls.find((c) => c.op === 'drawImage')?.args).toEqual([icon, PAD, PAD, 120, 120])

    const none = fakeCtx()
    drawCard(none.ctx, card({ icon: null }))
    expect(none.calls.some((c) => c.op === 'drawImage')).toBe(false)
    expect(texts(none.calls)[0]).toMatchObject({ args: ['С', PAD + 60, PAD + 60], align: 'center' })
  })

  it('подпись и название цветом текста бренда: тёмный текст на светлом своём цвете', () => {
    const { ctx, calls } = fakeCtx()
    drawCard(ctx, card({ accent: '#f0b452', accentText: '#1f1404' }))
    expect(texts(calls).map((t) => t.fill)).toEqual(['#1f1404', '#1f1404'])
  })
})

describe('тёмный край фона', () => {
  // Фон уходит к цвету бренда темнее на 28%; тёмный текст на светлом бренде держит там 4.5, иначе край светлее.
  const cases: { name: string; accent: string; text: string; want: string }[] = [
    { name: 'белый текст: темнее на 28%', accent: '#1f6f5c', text: '#ffffff', want: '#165042' },
    { name: 'тёмный текст на ярком: тоже на 28%, текст держит 4.5', accent: '#f0b452', text: '#1f1404', want: '#ad823b' },
    { name: 'тёмный текст ближе к пределу: темнее на 8%', accent: '#a07a40', text: '#000000', want: '#93703b' },
    { name: 'тёмный текст на пределе: без затемнения', accent: '#957240', text: '#000000', want: '#957240' },
    { name: 'не цвет: как есть', accent: 'чужое', text: '#ffffff', want: 'чужое' },
  ]
  for (const c of cases) it(c.name, () => expect(deepOf(c.accent, c.text)).toBe(c.want))
})

describe('файл картинки под предел фото', () => {
  // Холст отдаёт файл заданного веса на каждое качество и записывает, что у него просили.
  function encoder(sizes: Record<number, number | null>) {
    const asked: [string, number][] = []
    const toBlob = (cb: (b: Blob | null) => void, type: string, q: number) => {
      asked.push([type, q])
      const n = sizes[q]
      setTimeout(() => cb(n === null || n === undefined ? null : new Blob([new Uint8Array(n)], { type })), 0)
    }
    return { canvas: { toBlob } as unknown as HTMLCanvasElement, asked }
  }

  const max = 1000
  const cases: { name: string; sizes: Record<number, number | null>; asked: number[]; size: number | null; problem?: string }[] = [
    { name: 'лёгкая: JPEG 0.9', sizes: { 0.9: 400 }, asked: [0.9], size: 400 },
    { name: 'ровно предел: 0.9', sizes: { 0.9: 1000 }, asked: [0.9], size: 1000 },
    { name: 'тяжелее предела: 0.8', sizes: { 0.9: 1800, 0.8: 900 }, asked: [0.9, 0.8], size: 900 },
    { name: 'и 0.8 тяжела: 0.7', sizes: { 0.9: 1800, 0.8: 1200, 0.7: 990 }, asked: [0.9, 0.8, 0.7], size: 990 },
    { name: 'не уложилась и в 0.7: отказ', sizes: { 0.9: 3000, 0.8: 2500, 0.7: 2000 }, asked: [0.9, 0.8, 0.7], size: null, problem: 'тяжелее 1 КБ' },
    { name: 'браузер не отдал файл: отказ', sizes: { 0.9: null, 0.8: null, 0.7: null }, asked: [0.9, 0.8, 0.7], size: null, problem: 'не отдал' },
  ]

  for (const c of cases) {
    it(c.name, async () => {
      const { canvas, asked } = encoder(c.sizes)
      const got = await cardFile(canvas, max).then(
        (b) => ({ size: b.size, type: b.type, problem: '' }),
        (e: Error) => ({ size: null, type: '', problem: e.message }),
      )
      expect(asked).toEqual(c.asked.map((q) => ['image/jpeg', q]))
      expect(got.size).toBe(c.size)
      if (c.size !== null) expect(got.type).toBe('image/jpeg')
      if (c.problem) expect(got.problem).toContain(c.problem)
    })
  }
})
