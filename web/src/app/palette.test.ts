import { describe, expect, it } from 'vitest'
import base from '../lib/base.css?inline'
import theme from '../lib/theme.css?inline'
import { colorProblems } from '../lib/testing/cssColors'

// Кабинет, Mini App и страница входа красятся только токенами палитры: сервер вшивает её в страницу, Telegram
// выбирает сторону. Виды (app/styles) выводят из токенов свои оттенки. Исходники читаются как текст: тест
// держит правило при правках, вид проверяется глазами.
const files = import.meta.glob(
  ['./*.svelte', './ui/*.svelte', '../lib/*.svelte', './styles/**/*.svelte', './styles/**/*.css', './styles/**/*.ts', '!./styles/**/*.test.ts', './design/*.svelte'],
  { query: '?raw', eager: true, import: 'default' },
) as Record<string, string>
const kindOf = (name: string) => (name.endsWith('.css') ? 'css' : name.endsWith('.ts') ? 'ts' : 'svelte')
const sources = [{ name: 'base.css', src: base }, ...Object.entries(files).map(([name, src]) => ({ name, src }))]

function styleOf(src: string): string {
  if (!src.includes('<style>')) return src
  return src.match(/<style>([\s\S]*)<\/style>/)?.[1] ?? ''
}

// Правила стиля: селектор и тело, без вложенных @media.
function rules(css: string): { sel: string; body: string }[] {
  return [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ sel: (m[1] ?? '').trim(), body: m[2] ?? '' }))
}

describe('цвета кабинета и Mini App только из палитры', () => {
  // Свои переменные видов и экранов объявлены в исходниках и сами проходят правило цвета.
  const defined = new Set([theme, ...sources.map((x) => x.src)].flatMap((src) => [...src.matchAll(/--([a-z0-9-]+):/g)].map((m) => m[1])))

  it('правило смотрит и виды app/styles', () => {
    expect(sources.some((x) => x.name.startsWith('./styles/'))).toBe(true)
  })

  // Градиенты и тени можно: каждый цвет в них из токена, смеси токенов, белого, чёрного или прозрачного, и они
  // перекрашиваются вместе с брендом. Свой hex только #fff и #000.
  it('нет своих цветов: только токены, их смеси и выводы, белый, чёрный, прозрачный', () => {
    for (const { name, src } of sources) expect(colorProblems(src, kindOf(name)), name).toEqual([])
  })

  // Размытие под собой можно только плавающим панелям вида (вкладки, нижняя кнопка, шапка при прокрутке):
  // содержимое уходит под них. Стеклянных карточек и текста градиентом нет нигде.
  it('без стекла и текста градиентом', () => {
    const floating = /tab|bar|dock|top|head/
    for (const { name, src } of sources) {
      expect(src, name).not.toMatch(/background-clip:\s*text/)
      for (const r of rules(styleOf(src))) {
        if (!/backdrop-filter/.test(r.body)) continue
        expect(name.startsWith('./styles/') && floating.test(r.sel), `${name} ${r.sel}`).toBe(true)
      }
    }
  })

  it('каждая переменная есть в theme.css или объявлена в исходниках', () => {
    for (const { name, src } of sources) {
      for (const m of src.matchAll(/var\(--([a-z0-9-]+)/g)) expect(defined.has(m[1]), `${name}: --${m[1]}`).toBe(true)
    }
  })

  // Ядро держит контраст 4.5 только для пар: текст, подсказка, ссылка, состояния к фону и поверхности,
  // текст к surface-2, accent-text к accent. Остальные пары в тексте не встречаются.
  it('текст цветом акцента не пишется: для текста есть link', () => {
    for (const { name, src } of sources) {
      for (const r of rules(styleOf(src))) expect(r.body, `${name} ${r.sel}`).not.toMatch(/(^|[\s;])color:\s*var\(--accent\)/)
    }
  })

  it('подсказка не лежит на surface-2', () => {
    for (const { name, src } of sources) {
      for (const r of rules(styleOf(src))) {
        const onSurface2 = /background:\s*var\(--surface-2\)/.test(r.body)
        expect(onSurface2 && /(^|[\s;])color:\s*var\(--hint\)/.test(r.body), `${name} ${r.sel}`).toBe(false)
      }
    }
  })

  // На тоне (выбранная вкладка, мягкая кнопка, плашка скидки, сегменты) link, ok и hint падали до 3.7 к 1:
  // на синем #3b82f6 в тёмной, на amber и forest у скидок и сегментов. Текст там берёт смесь с текстом из base.css.
  // Значкам хватает 3 к 1, у них цвет как есть.
  it('текст цвета бренда, «нормы» и подсказки на тоне берёт --*-on-tone', () => {
    const icons: Record<string, string[]> = {
      './styles/aura/kit.css': ['.au-ico.acc', '.au-ico.ok'],
      './styles/aura/screens/Devices.svelte': ['.del'],
      './styles/aura/screens/Ref.svelte': ['.copy'],
      './styles/card/Claim.svelte': ['.ok'],
      './styles/card/Promo.svelte': ['.ok'],
      './styles/card/HomeActs.svelte': ['.disc'],
      './styles/card/Pay.svelte': ['.disc', '.paid .disc'],
      './styles/card/Row.svelte': ['.ico.accent', '.ico.ok'],
      './styles/card/style.css': ["[data-style='card'] button.tab.on"],
      './styles/wallet/Drawer.svelte': ['.close'],
      './styles/wallet/Pay.svelte': ['.disc'],
      './styles/wallet/controls.css': ['.w-round.soft', '.w-round.quiet'],
      './styles/wallet/parts.css': ['.w-sq.add'],
    }
    for (const { name, src } of sources) {
      for (const r of rules(styleOf(src).replace(/\/\*[\s\S]*?\*\//g, ''))) {
        const bg = r.body.match(/background(?:-color)?:\s*([^;]+)/)?.[1]?.trim()
        const tone = bg !== undefined && !/^(var\(--(surface|bg)\)|none|transparent)$/.test(bg)
        if (!tone || !/(^|[\s;])color:\s*var\(--(link|ok|hint)\)/.test(r.body)) continue
        expect(icons[name]?.includes(r.sel), `${name} ${r.sel}`).toBe(true)
      }
    }
    for (const t of ['link', 'ok', 'hint']) expect(base).toMatch(new RegExp(`--${t}-on-tone:\\s*color-mix\\(in oklab, var\\(--${t}\\) 75%, var\\(--text\\)\\)`))
    // Тон у родителя: сегменты лежат на своей подложке, подпись выбранного срока на его заливке.
    const body = (file: string, sel: string) => rules(styleOf(files[file] ?? '')).find((r) => r.sel === sel)?.body
    expect(body('./styles/card/Seg.svelte', 'button'), 'card Seg').toMatch(/color:\s*var\(--hint-on-tone\)/)
    expect(body('./styles/aura/buy/Whom.svelte', 'button'), 'aura Whom').toMatch(/color:\s*var\(--hint-on-tone\)/)
    expect(body('./styles/wallet/controls.css', '.w-opt.on .top'), 'wallet .w-opt').toMatch(/color:\s*var\(--link-on-tone\)/)
  })

  it('на кнопке акцентом текст accent-text', () => {
    const btn = rules(base).find((r) => r.sel === '.btn')
    expect(btn?.body).toMatch(/background:\s*var\(--accent\)/)
    expect(btn?.body).toMatch(/color:\s*var\(--accent-text\)/)
  })

  it('фокус виден сплошной линией акцента', () => {
    expect(base).toMatch(/:focus-visible\s*{\s*outline:\s*2px solid var\(--accent\)/)
  })

  it('QR всегда чёрное на белом: свои переменные вне палитры, тёмная сторона их не меняет', () => {
    expect(theme).toMatch(/--qr-ink:\s*#000000/)
    expect(theme).toMatch(/--qr-paper:\s*#ffffff/)
    const dark = theme.slice(theme.indexOf(":root[data-theme='dark']"))
    expect(dark.slice(0, dark.indexOf('}'))).not.toMatch(/--qr-/)
    const qr = files['../lib/Qr.svelte'] ?? ''
    expect(qr).toMatch(/fill:\s*var\(--qr-paper\)/)
    expect(qr).toMatch(/fill:\s*var\(--qr-ink\)/)
  })
})
