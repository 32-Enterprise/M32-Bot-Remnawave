import { describe, expect, it } from 'vitest'
import type { AdminMe, PaletteSideView } from './types.gen'
import { golden } from './testing/golden'
import css from './theme.css?inline'

// Имя CSS-переменной для токена палитры ядра, как в cmd/worker/theme.go.
const cssName: Record<keyof PaletteSideView, string> = {
  bg: 'bg',
  surface: 'surface',
  surface2: 'surface-2',
  text: 'text',
  hint: 'hint',
  line: 'line',
  accent: 'accent',
  accent_text: 'accent-text',
  link: 'link',
  danger: 'danger',
  ok: 'ok',
  warn: 'warn',
}

function block(selector: string): Record<string, string> {
  const start = css.indexOf(selector + ' {')
  expect(start, selector).toBeGreaterThanOrEqual(0)
  const body = css.slice(start, css.indexOf('}', start))
  return Object.fromEntries([...body.matchAll(/--([a-z0-9-]+):\s*(#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]))
}

describe('theme.css', () => {
  // Запасные цвета нужны, только если сервер не вшил палитру, и равны набору forest из ядра.
  it('запасные цвета это forest из ядра, 12 токенов на сторону', () => {
    const palette = golden<AdminMe>('admin_me_owner').palette
    expect(palette.name).toBe('forest')
    for (const [side, selector] of [
      ['light', ':root'],
      ['dark', ":root[data-theme='dark']"],
    ] as const) {
      const vars = block(selector)
      expect(Object.keys(vars), side).toHaveLength(12)
      for (const [token, name] of Object.entries(cssName)) {
        expect(vars[name], `${side} ${token}`).toBe(palette[side][token as keyof PaletteSideView])
      }
    }
  })

  it('тёмная сторона описана один раз', () => {
    expect(css.match(/--bg:/g)).toHaveLength(2)
    expect(css).not.toMatch(/@media[^{]*prefers-color-scheme/)
  })

  it('шрифт Onest вшит: кириллица и латиница, swap, свой диапазон знаков', () => {
    const faces = [...css.matchAll(/@font-face\s*{([^}]*)}/g)].map((m) => m[1] ?? '')
    expect(faces).toHaveLength(2)
    for (const f of faces) {
      expect(f).toMatch(/font-family:\s*'Onest'/)
      expect(f).toMatch(/font-display:\s*swap/)
      expect(f).toMatch(/font-weight:\s*100 900/)
      expect(f).toMatch(/unicode-range:/)
      // Vite в тестах переписывает путь от корня проекта, в файле он относительный: сверяется хвост.
      expect(f).toMatch(/url\('[^']*\/fonts\/onest-(cyrillic|latin)-wght-normal\.woff2'\)\s*format\('woff2'\)/)
    }
    expect(css).toMatch(/--font:\s*'Onest',/)
  })
})
