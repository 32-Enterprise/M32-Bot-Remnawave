import { describe, expect, it } from 'vitest'
import { golden } from '../lib/testing/golden'
import blocks from './blocks.css?inline'
import controls from './controls.css?inline'
import lists from './lists.css?inline'
import responsive from './responsive.css?inline'
import base from './style.css?inline'
import tables from './tables.css?inline'
import tokens from './tokens.css?inline'

// Вид админки: основа из поверхностей палитры (они одни на все наборы), цвет бренда, ссылка и фокус из палитры,
// статусы своими цветами с контрастом 4.5 на любой палитре, цвет бренда только в разрешённых местах.

type Side = Record<string, string>
interface PaletteSet {
  name: string
  light: Side
  dark: Side
}

const sets: PaletteSet[] = [...golden<{ sets: PaletteSet[] }>('admin_palette').sets, golden<PaletteSet>('palette_custom_blue')]

// Объявления блока стиля по селектору: имя переменной без «--» и значение.
function block(css: string, sel: string): Side {
  const at = css.indexOf(sel + ' {')
  if (at < 0) return {}
  const body = css.slice(css.indexOf('{', at) + 1, css.indexOf('}', at))
  return Object.fromEntries([...body.matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)].map((m) => [m[1]!, m[2]!.replace(/\s+/g, ' ').trim()]))
}

const light = block(tokens, 'html:root')
const dark = { ...light, ...block(tokens, "html:root[data-theme='dark']") }

// Переменные стороны палитры так, как их вшивает сервер: surface2 -> --surface-2, accent_text -> --accent-text.
const paletteVars = (side: Side): Side => Object.fromEntries(Object.entries(side).map(([k, v]) => [k.replace('surface2', 'surface-2').replace('_', '-'), v]))

type RGB = [number, number, number]
const hex = (h: string): RGB => [0, 2, 4].map((i) => parseInt(h.slice(1 + i, 3 + i), 16)) as RGB

// Цвет значения в окружении: hex, var() и color-mix(in srgb, A p%, B) из сплошных цветов.
function color(v: string, env: Side, depth = 0): RGB {
  expect(depth, v).toBeLessThan(20)
  v = v.trim()
  if (/^#[0-9a-f]{6}$/i.test(v)) return hex(v)
  const ref = v.match(/^var\(--([a-z0-9-]+)\)$/)
  if (ref) return color(env[ref[1]!] ?? `нет --${ref[1]}`, env, depth + 1)
  const mix = v.match(/^color-mix\(in srgb, (.+) (\d+)%, (.+)\)$/)
  if (mix) {
    const a = color(mix[1]!, env, depth + 1)
    const b = color(mix[3]!, env, depth + 1)
    const p = Number(mix[2]) / 100
    return a.map((x, i) => x * p + b[i]! * (1 - p)) as RGB
  }
  throw new Error(`не цвет: ${v}`)
}

const lum = (c: RGB) => {
  const [r, g, b] = c.map((x) => {
    const s = x / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!
}
const contrast = (a: RGB, b: RGB) => {
  const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p)
  return (x! + 0.05) / (y! + 0.05)
}

// Каждая палитра на каждой стороне: палитра, поверх токены админки той же стороны (как в браузере).
const cases = sets.flatMap((s) =>
  (['light', 'dark'] as const).map((side) => ({ name: `${s.name} ${side}`, env: { ...paletteVars(s[side]), ...(side === 'light' ? light : dark) } })),
)

describe('основа из палитры', () => {
  const darkOwn = block(tokens, "html:root[data-theme='dark']")
  // Палитра даёт фон, поверхности, линию, текст и подсказку; админка их не перекрывает, а выводит из них шкалу.
  const fromPalette = /^(var\(--(surface|bg|surface-2|line|hint|text)\)|color-mix\(in srgb, var\(--(surface|bg|surface-2|line|hint|text)\) \d+%, var\(--(surface|bg|surface-2|line|hint|text)\)\))$/

  it('шкала из 11 ступеней выведена из токенов палитры, своих цветов в ней нет', () => {
    for (let i = 1; i <= 11; i++) expect(light[`n${i}`], `--n${i}`).toMatch(fromPalette)
    for (let i = 1; i <= 11; i++) expect(darkOwn[`n${i}`], `тёмная --n${i}`).toBeUndefined()
  })

  it('фон, поверхности, линию, текст и подсказку админка не перекрывает', () => {
    for (const k of ['bg', 'surface', 'surface-2', 'line', 'text', 'hint']) {
      expect(light[k], k).toBeUndefined()
      expect(darkOwn[k], `тёмная ${k}`).toBeUndefined()
    }
  })

  it('из палитры основа, цвет бренда и ссылка; статусы свои; фокус выведен из ссылки', () => {
    const palette = ['bg', 'surface', 'surface-2', 'text', 'hint', 'line', 'accent', 'accent-text', 'link', 'danger', 'ok', 'warn']
    const own = new Set(Object.keys(dark))
    expect(palette.filter((k) => !own.has(k))).toEqual(['bg', 'surface', 'surface-2', 'text', 'hint', 'line', 'accent', 'accent-text', 'link'])
    expect(light.focus).toBe('var(--link)')
  })

  it('на любой палитре основа одна и та же', () => {
    for (const side of ['light', 'dark']) {
      const all = cases.filter((c) => c.name.endsWith(side))
      for (const k of ['bg', 'surface', 'text', 'hint', 'line', 'n4', 'n10', 'ok-fg', 'warn-bg']) {
        const seen = new Set(all.map((c) => color(`var(--${k})`, c.env).join()))
        expect(seen.size, `${side} ${k}`).toBe(1)
      }
    }
  })
})

describe('контраст', () => {
  it('слово на метке статуса держит 4.5 к её фону на всех палитрах в обеих темах', () => {
    for (const { name, env } of cases) {
      for (const st of ['ok', 'warn', 'danger', 'muted']) {
        const c = contrast(color(`var(--${st}-fg)`, env), color(`var(--${st}-bg)`, env))
        expect(c, `${name} ${st}`).toBeGreaterThanOrEqual(4.5)
      }
    }
  })

  // Плашки «Нужно внимание»: суть цветом повода (у обычного дела цветом текста), пояснение вторым текстом, номера
  // абонентов цветом текста с подчёркиванием.
  it('плашки «Нужно внимание» держат 4.5 на всех палитрах в обеих темах', () => {
    const plates: [string, string][] = [
      ['danger-bg', 'danger-fg'],
      ['warn-bg', 'warn-fg'],
      ['accent-bg', 'text'],
    ]
    for (const { name, env } of cases) {
      for (const [bg, title] of plates) {
        for (const ink of [title, 'ink-2', 'text']) {
          const c = contrast(color(`var(--${ink})`, env), color(`var(--${bg})`, env))
          expect(c, `${name} ${ink} на ${bg}`).toBeGreaterThanOrEqual(4.5)
        }
      }
    }
  })

  it('фон метки: 12% цвета статуса поверх поверхности', () => {
    for (const st of ['ok', 'warn', 'danger']) expect(light[`${st}-bg`]).toBe(`color-mix(in srgb, var(--${st}) 12%, var(--surface))`)
  })

  it('текст, подсказка, второй текст, ссылка и статусы держат 4.5 к карточке, фону и подложке меню', () => {
    for (const { name, env } of cases) {
      for (const under of ['sheet', 'surface', 'bg', 'side']) {
        // На подложке меню только пункты, подписи групп и кто вошёл: текст, второй текст и подсказка.
        const inks = under === 'side' ? ['text', 'ink-2', 'hint'] : ['text', 'ink-2', 'hint', 'link', 'ok-fg', 'warn-fg', 'danger-fg']
        for (const ink of inks) {
          const c = contrast(color(`var(--${ink})`, env), color(`var(--${under})`, env))
          expect(c, `${name} ${ink} на ${under}`).toBeGreaterThanOrEqual(4.5)
        }
      }
      // Главная кнопка и выбранный пункт меню залиты брендом: подпись, значок и счётчик цветом accent-text.
      expect(contrast(color('var(--accent-text)', env), color('var(--accent)', env)), `${name} кнопка и пункт`).toBeGreaterThanOrEqual(4.5)
    }
  })
})

// Правила стиля без вложенных @media: селектор и тело.
const rules = (c: string) => [...c.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ sel: m[1]!.trim(), body: m[2]! }))
const styleOf = (src: string) => [...src.matchAll(/<style>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n')
const files = import.meta.glob(['./*.svelte', './ui/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>

// Где цвет бренда законен, по свойству: главная кнопка, выбранный пункт меню и включённый переключатель заливкой,
// выбранная вкладка линией, ссылка цветом текста, счётчик выбранного пункта цветом бренда на светлом, фокус
// обводкой, образец ряда в легенде графика заливкой. Образцы кабинета и Telegram рисуют палитру абонента, графики
// рисуют данные цветом бренда: там своё правило.
const ALLOW: { prop: RegExp; sel: RegExp }[] = [
  { prop: /^background/, sel: /primary|:checked \+ \.track|\[aria-pressed='true'\]::after|\.tab\b.*\[aria-selected='true'\]|\.sw$|\.meter i$|^\.nav a\.on$/ },
  { prop: /^color$/, sel: /^a$|^a:hover$|button\.link|^\.nav a\.on \.count$/ },
  { prop: /^border(-bottom)?(-color)?$/, sel: /focus|\.tabs button\.on/ },
  { prop: /^(outline|box-shadow)$/, sel: /focus/ },
  { prop: /^accent-color$/, sel: /checkbox|radio|progress/ },
]
const PREVIEWS = ['./ChatMock.svelte', './PaletteSample.svelte', './RichPreview.svelte', './KabPhone.svelte']
const CHARTS = ['./BarChart.svelte']

describe('цвет бренда только в разрешённых местах', () => {
  const sources = [
    { name: 'css', src: [base, controls, blocks, tables, lists, responsive].join('\n') },
    ...Object.entries(files)
      .filter(([n]) => !PREVIEWS.includes(n) && !CHARTS.includes(n))
      .map(([name, src]) => ({ name, src: styleOf(src) })),
  ]

  it('accent, link, focus и кольцо только у кнопки, выбранного пункта меню, переключателя, вкладки, ссылки и фокуса', () => {
    for (const { name, src } of sources) {
      for (const r of rules(src)) {
        for (const m of r.body.matchAll(/([a-z-]+):\s*([^;]+)/g)) {
          if (!/var\(--(accent|link|focus|ring)\)/.test(m[2]!)) continue
          const ok = ALLOW.some((a) => a.prop.test(m[1]!) && a.sel.test(r.sel))
          expect(ok, `${name} ${r.sel} { ${m[1]}: ${m[2]} }`).toBe(true)
        }
      }
    }
  })

  it('заливка цветом бренда только у кнопки, выбранного пункта меню и переключателя, не у карточек, плиток и строк', () => {
    for (const { name, src } of sources) {
      for (const r of rules(src)) {
        if (!/background[^:]*:[^;]*var\(--accent\)/.test(r.body)) continue
        expect(r.sel, name).toMatch(/primary|:checked \+ \.track|\.sw$|^\.nav a\.on$/)
      }
    }
  })

  it('графики берут цвет бренда только знаками данных: столбик заливкой, линия обводкой', () => {
    for (const name of CHARTS) {
      for (const r of rules(styleOf(files[name] ?? ''))) {
        if (/var\(--(accent|link)\)/.test(r.body)) expect(r.body, `${name} ${r.sel}`).toMatch(/^\s*(fill|stroke): var\(--link\);\s*$/)
        if (/var\(--(accent|link)\)/.test(r.body)) expect(r.sel, name).toMatch(/^\.(bar|cur)$/)
      }
    }
  })

  it('тон бренда только у подложки меню (5% к фону в светлой, 7% в тёмной) и плашки обычного дела', () => {
    const darkOwn = block(tokens, "html:root[data-theme='dark']")
    expect(tokens).not.toMatch(/--(tint|nav-on):/)
    expect(light.side).toBe('color-mix(in srgb, var(--accent) 5%, var(--bg))')
    expect(darkOwn.side).toBe('color-mix(in srgb, var(--accent) 7%, var(--bg))')
    for (const [k, v] of [...Object.entries(light), ...Object.entries(darkOwn)]) if (/var\(--accent\)/.test(v)) expect(['side', 'accent-bg'], k).toContain(k)
    expect(light['accent-bg']).toBe('color-mix(in srgb, var(--accent) 7%, var(--surface))')
    const users = sources.filter((x) => /var\(--side\)/.test(x.src)).map((x) => x.name)
    expect(users).toEqual(['./ui/Sidebar.svelte'])
  })

  it('выбранный пункт меню залит брендом, подписи групп заглавными', () => {
    const at = (sel: string) => rules(base).find((r) => r.sel === sel)?.body ?? ''
    expect(at('.nav a.on')).toMatch(/background:\s*var\(--accent\);\s*color:\s*var\(--accent-text\)/)
    expect(at('.nav a.on svg.i')).toMatch(/color:\s*currentColor/)
    expect(at('.nav .grp-t')).toMatch(/text-transform:\s*uppercase/)
    expect(rules(styleOf(files['./ui/Sidebar.svelte'] ?? '')).find((r) => r.sel === '.side')?.body).toMatch(/background:\s*var\(--side\)/)
  })
})
