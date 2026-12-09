import type { AdminPalettePreview, PaletteSideView } from '../lib/types.gen'

// Подписи наборов палитры. Сами цвета и проверки приходят с сервера.
export const PALETTE_TITLES: Record<string, string> = {
  forest: 'Лес',
  petrol: 'Петроль',
  sage: 'Шалфей',
  amber: 'Янтарь',
  graphite: 'Графит',
  ocean: 'Океан',
  custom: 'Свой цвет',
}

export const CUSTOM = 'custom'

export function paletteTitle(name: string): string {
  return PALETTE_TITLES[name] ?? name
}

// Имена CSS-переменных lib/theme.css для полей стороны палитры из ответа сервера.
const VARS: [keyof PaletteSideView, string][] = [
  ['bg', '--bg'],
  ['surface', '--surface'],
  ['surface2', '--surface-2'],
  ['text', '--text'],
  ['hint', '--hint'],
  ['line', '--line'],
  ['accent', '--accent'],
  ['accent_text', '--accent-text'],
  ['link', '--link'],
  ['danger', '--danger'],
  ['ok', '--ok'],
  ['warn', '--warn'],
]

/** Переменные CSS стороны палитры: имя и цвет. */
export function paletteVars(side: PaletteSideView): [string, string][] {
  return VARS.map(([k, name]) => [name, side[k]])
}

/** Перекрашивает элемент (страницу админки или превью) стороной палитры. */
export function applyPalette(el: HTMLElement, side: PaletteSideView): void {
  for (const [name, value] of paletteVars(side)) el.style.setProperty(name, value)
}

// Цвета палитры, которые берёт админка: главная кнопка, переключатель, ссылки и фокус (--focus идёт от --link).
// Фоны, текст и линии у админки свои (tokens.css), чужая сторона палитры их бы сломала.
const ACCENT = new Set(['--accent', '--accent-text', '--link'])

/** Перекрашивает админку акцентом стороны палитры: только переменные ACCENT. */
export function applyAccent(el: HTMLElement, side: PaletteSideView): void {
  for (const [name, value] of paletteVars(side)) if (ACCENT.has(name)) el.style.setProperty(name, value)
}

/** Черновик для превью: свой цвет уходит только с набором custom. */
export function paletteDraft(name: string, accent: string): { palette: string; accent: string } {
  return { palette: name, accent: name === CUSTOM ? accent.trim() : '' }
}

/** Настройки для записи одной правкой. */
export function paletteItems(name: string, accent: string): { key: string; value: string }[] {
  const items = [{ key: 'brand.palette', value: name }]
  if (name === CUSTOM) items.push({ key: 'brand.accent', value: accent.trim() })
  return items
}

/** Почему черновик не запишется: тексты сервера через точку. Пусто: можно сохранять. */
export function previewProblem(p: AdminPalettePreview): string {
  return p.problems.map((x) => x.text).join('. ')
}
