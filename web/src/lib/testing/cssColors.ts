// Правило цвета кабинета для тестов: каждый цвет из токена палитры или выведен из него, плюс белый, чёрный
// и прозрачный для бликов и теней. Тогда градиент и тень перекрашиваются вместе с брендом.
// Свой hex только #fff и #000; color-mix только из разрешённых цветов, смесь с прозрачным только in srgb;
// oklch, lch и hsl только от разрешённого цвета (from) с тоном от него же; именованные цвета кроме белого
// и чёрного нельзя. Только для тестов, в сборку не попадает.

const HEX_OK = new Set(['#fff', '#000', '#ffffff', '#000000'])
const PLAIN = new Set(['white', 'black', 'transparent', 'currentcolor'])
const COLOR_FN = ['color-mix', 'rgba', 'rgb', 'hsla', 'hsl', 'hwb', 'oklab', 'oklch', 'lab', 'lch', 'color']
// Где у цвета от токена тон: у oklch и lch третий канал, у hsl первый.
const HUE_AT: Record<string, number> = { oklch: 2, lch: 2, hsl: 0 }
const MONO = /^rgba?\(\s*(?:255[\s,]+255[\s,]+255|0[\s,]+0[\s,]+0)\s*(?:[,/]\s*[\d.]+%?\s*)?\)$/

const NAMED = new Set(
  `aliceblue antiquewhite aqua aquamarine azure beige bisque blanchedalmond blue blueviolet brown burlywood cadetblue
  chartreuse chocolate coral cornflowerblue cornsilk crimson cyan darkblue darkcyan darkgoldenrod darkgray darkgreen
  darkgrey darkkhaki darkmagenta darkolivegreen darkorange darkorchid darkred darksalmon darkseagreen darkslateblue
  darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey dodgerblue firebrick
  floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey honeydew hotpink
  indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral lightcyan
  lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue lightslategray
  lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon mediumaquamarine mediumblue
  mediumorchid mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred
  midnightblue mintcream mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid
  palegoldenrod palegreen paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple
  rebeccapurple red rosybrown royalblue saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue
  slateblue slategray slategrey snow springgreen steelblue tan teal thistle tomato turquoise violet wheat whitesmoke
  yellow yellowgreen canvas canvastext linktext visitedtext activetext buttonface buttontext buttonborder field
  fieldtext highlight highlighttext selecteditem selecteditemtext mark marktext graytext accentcolor accentcolortext`.split(/\s+/),
)

/** Содержимое скобок вызова, начиная с открывающей скобки на позиции open; null, если скобка не закрыта. */
function inside(src: string, open: number): string | null {
  let depth = 0
  for (let i = open; i < src.length; i++) {
    if (src[i] === '(') depth++
    else if (src[i] === ')' && --depth === 0) return src.slice(open + 1, i)
  }
  return null
}

/** Части по разделителю верхнего уровня, без вложенных скобок. */
function split(s: string, sep: RegExp): string[] {
  const out: string[] = []
  let depth = 0
  let cur = ''
  for (const ch of s) {
    if (ch === '(') depth++
    if (ch === ')') depth--
    if (depth === 0 && sep.test(ch)) {
      if (cur.trim() !== '') out.push(cur.trim())
      cur = ''
    } else cur += ch
  }
  if (cur.trim() !== '') out.push(cur.trim())
  return out
}

function isVar(c: string): boolean {
  const m = c.match(/^var\(\s*--[a-z0-9-]+\s*(?:,(.*))?\)$/is)
  return !!m && (m[1] === undefined || okColor(m[1].trim()))
}

function okMix(args: string): boolean {
  const parts = split(args, /,/)
  if (parts.length !== 3) return false
  const space = (parts[0] ?? '').match(/^in\s+([a-z-]+)(?:\s+(?:shorter|longer|increasing|decreasing)\s+hue)?$/i)
  if (!space) return false
  const colors = parts.slice(1).map((p) => p.replace(/^[\d.]+%\s+|\s+[\d.]+%$/g, '').trim())
  if (!colors.every(okColor)) return false
  return !colors.some((c) => c.toLowerCase() === 'transparent') || space[1]?.toLowerCase() === 'srgb'
}

function okRelative(name: string, args: string): boolean {
  const hue = HUE_AT[name]
  const m = args.match(/^from\s+/i)
  if (hue === undefined || !m) return false
  const rest = args.slice(m[0].length)
  const [origin = '', ...channels] = split(rest, /\s/)
  const color = channels.indexOf('/')
  const own = color === -1 ? channels : channels.slice(0, color)
  return okColor(origin) && own.length === 3 && /\bh\b/.test(own[hue] ?? '')
}

/** Разрешённый цвет целиком: токен, белый, чёрный, прозрачный, смесь или вывод из них. */
export function okColor(c: string): boolean {
  const s = c.trim()
  const low = s.toLowerCase()
  if (PLAIN.has(low) || HEX_OK.has(low) || MONO.test(low) || isVar(s)) return true
  const fn = s.match(/^([a-z-]+)\(/i)
  if (!fn || inside(s, fn[0].length - 1) !== s.slice(fn[0].length, -1)) return false
  const name = (fn[1] ?? '').toLowerCase()
  const args = s.slice(fn[0].length, -1).trim()
  if (name === 'color-mix') return okMix(args)
  return okRelative(name, args)
}

/** Значения CSS: тела правил и атрибуты style и цвета в разметке. */
function cssValues(src: string, css: boolean): string[] {
  const blocks = css ? [src] : [...src.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1] ?? '')
  const out: string[] = []
  for (const b of blocks) {
    for (const body of b.matchAll(/\{([^{}]*)\}/g)) {
      for (const d of (body[1] ?? '').split(';')) out.push(d.slice(d.indexOf(':') + 1))
    }
  }
  if (!css) {
    for (const m of src.matchAll(/\bstyle="([^"]*)"/g)) for (const d of (m[1] ?? '').split(';')) out.push(d.slice(d.indexOf(':') + 1))
    for (const m of src.matchAll(/\b(?:fill|stroke|stop-color|flood-color|color)="([^"{}]*)"/g)) out.push(m[1] ?? '')
  }
  return out
}

/** Нарушения правила цвета в исходнике: .svelte, .css или .ts. Пусто, если всё из токенов. */
export function colorProblems(src: string, kind: 'svelte' | 'css' | 'ts'): string[] {
  const out: string[] = []
  for (const m of src.matchAll(/#[0-9a-fA-F]{3,8}\b/g)) if (!HEX_OK.has(m[0].toLowerCase())) out.push(m[0])
  const fns = new RegExp(`(?<![\\w-])(${COLOR_FN.join('|')})\\(`, 'g')
  for (const m of src.matchAll(fns)) {
    const open = (m.index ?? 0) + m[0].length - 1
    const args = inside(src, open)
    const call = `${m[1]}(${args ?? ''})`
    if (args === null || !okColor(call)) out.push(call.replace(/\s+/g, ' '))
  }
  if (kind === 'ts') return out
  for (const v of cssValues(src, kind === 'css')) {
    const plain = v.replace(/(["'])[^"']*\1/g, '').replace(/--[a-z0-9-]+/gi, '').toLowerCase()
    for (const w of plain.match(/[a-z][a-z0-9-]*/g) ?? []) if (NAMED.has(w)) out.push(w)
  }
  return out
}
