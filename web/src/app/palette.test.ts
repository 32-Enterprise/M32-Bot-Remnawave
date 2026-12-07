import { describe, expect, it } from 'vitest'
import base from '../lib/base.css?inline'
import theme from '../lib/theme.css?inline'

// Кабинет, Mini App и страница входа красятся только токенами палитры: сервер вшивает её в страницу, Telegram
// выбирает сторону. Исходники читаются как текст: тест держит правило при правках, вид проверяется глазами.
const files = import.meta.glob(['./*.svelte', './ui/*.svelte', '../lib/*.svelte'], { query: '?raw', eager: true, import: 'default' }) as Record<string, string>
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
  const defined = new Set([...theme.matchAll(/--([a-z0-9-]+):/g)].map((m) => m[1]))

  it('нет своих цветов: hex, rgb, hsl, white и black', () => {
    for (const { name, src } of sources) {
      expect(src, name).not.toMatch(/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/)
      expect(src, name).not.toMatch(/(?:color|background|fill|stroke)\s*[:=]\s*"?(?:white|black)\b/)
    }
  })

  it('без color-mix: старые WebView его не знают, палитра приходит готовыми цветами', () => {
    for (const { name, src } of sources) expect(src, name).not.toMatch(/color-mix\(/)
  })

  it('без градиентов и стекла', () => {
    for (const { name, src } of sources) expect(src, name).not.toMatch(/gradient\(|backdrop-filter|background-clip:\s*text/)
  })

  it('каждая переменная есть в theme.css', () => {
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
