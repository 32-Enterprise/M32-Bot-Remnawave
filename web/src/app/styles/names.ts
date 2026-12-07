// Имена видов кабинета и как вид попадает на страницу. Вид выбирает владелец (app.style), сервер вшивает его
// метатегом worker-style; скрипт ставит data-style на корень до первой отрисовки, дальше вид не меняется.

export const STYLE_NAMES = ['card', 'wallet', 'aura'] as const
export type StyleName = (typeof STYLE_NAMES)[number]
export const DEFAULT_STYLE: StyleName = 'card'

/** Вид по имени. Неизвестное или пустое имя: вид по умолчанию. */
export function styleName(v: string | null | undefined): StyleName {
  return STYLE_NAMES.find((n) => n === v) ?? DEFAULT_STYLE
}

/** Вид из метатега worker-style страницы. */
export function pageStyle(doc: Document): StyleName {
  return styleName(doc.querySelector('meta[name="worker-style"]')?.getAttribute('content'))
}

/** Ставит вид на корень: по [data-style] вид красит общие части. */
export function applyStyle(root: HTMLElement, name: StyleName): void {
  root.dataset.style = name
}
