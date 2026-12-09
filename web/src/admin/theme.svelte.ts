// Тема админки: тёмная, если владелец не выбрал светлую; выбор помнит браузер (localStorage). «Как в системе»
// следует prefers-color-scheme. Первый кадр красит web/public/admin/theme.js той же логикой до загрузки скриптов
// страницы, здесь тема ставится заново и меняется по выбору.

import type { PaletteView } from '../lib/types.gen'
import { applyAccent } from './paletteView'

export type ThemeChoice = 'dark' | 'light' | 'system'

export const THEME_KEY = 'admin.theme'

export const THEMES: { id: ThemeChoice; title: string }[] = [
  { id: 'dark', title: 'Тёмная' },
  { id: 'light', title: 'Светлая' },
  { id: 'system', title: 'Как в системе' },
]

/** Выбор из хранилища. Нет его или он чужой: тёмная. Хранилище недоступно (запрещено браузером): тоже тёмная. */
export function readChoice(storage: Pick<Storage, 'getItem'> | null): ThemeChoice {
  let v: string | null = null
  try {
    v = storage?.getItem(THEME_KEY) ?? null
  } catch {
    v = null
  }
  return v === 'light' || v === 'system' ? v : 'dark'
}

/** Сторона палитры для выбора. */
export function sideOf(choice: ThemeChoice, systemDark: boolean): 'dark' | 'light' {
  if (choice === 'system') return systemDark ? 'dark' : 'light'
  return choice
}

export const theme = $state<{ choice: ThemeChoice }>({ choice: 'dark' })

let stop: (() => void) | undefined

// brand это палитра, сохранённая в «Цвет бренда» после загрузки страницы. До этого акцент вшит сервером в стиль
// страницы для обеих сторон, после ставится на корень по стороне темы.
let brand: PaletteView | null = null

/** Перекрашивает админку новой палитрой без перезагрузки: акцент стороны текущей темы, при смене темы акцент
 * другой стороны. */
export function paintBrand(win: Window, p: PaletteView): void {
  brand = p
  accentOf(win.document.documentElement)
}

function accentOf(root: HTMLElement) {
  if (brand) applyAccent(root, brand[root.dataset.theme === 'light' ? 'light' : 'dark'])
}

/** Ставит тему на корень страницы и при «как в системе» следит за сменой системы. */
export function applyTheme(win: Window, choice: ThemeChoice): void {
  stop?.()
  stop = undefined
  theme.choice = choice
  const root = win.document.documentElement
  const mq = win.matchMedia('(prefers-color-scheme: dark)')
  const set = () => {
    root.dataset.theme = sideOf(choice, mq.matches)
    accentOf(root)
  }
  set()
  if (choice === 'system') {
    mq.addEventListener('change', set)
    stop = () => mq.removeEventListener('change', set)
  }
}

/** Запоминает выбор и ставит его. Браузер запретил хранилище: тема меняется до перезагрузки. */
export function chooseTheme(win: Window, choice: ThemeChoice): void {
  try {
    win.localStorage.setItem(THEME_KEY, choice)
  } catch {
    // без хранилища выбор живёт до перезагрузки, тема ставится всё равно
  }
  applyTheme(win, choice)
}

/** Тема при запуске админки: выбор из хранилища. */
export function startTheme(win: Window): void {
  let storage: Storage | null = null
  try {
    storage = win.localStorage
  } catch {
    storage = null
  }
  applyTheme(win, readChoice(storage))
}
