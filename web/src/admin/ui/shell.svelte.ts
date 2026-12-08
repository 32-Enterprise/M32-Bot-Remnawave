import type { Snippet } from 'svelte'
import type { AdminMe } from '../../lib/types.gen'

// Общее состояние каркаса: заголовок и действия экрана для шапки страницы, окно поиска и выезжающее меню телефона.
// head ставит ScreenHead экрана (название и пояснение), actions ставит BarActions.
export const shell = $state<{ actions: Snippet | null; head: { title: string; note: string } | null; search: boolean; menu: boolean }>({
  actions: null,
  head: null,
  search: false,
  menu: false,
})

/** Открывает поиск по всей админке и закрывает меню телефона. */
export function openSearch(): void {
  shell.menu = false
  shell.search = true
}

/** Кто вошёл, для подписи внизу меню: владелец со всеми правами или помощник со своим Telegram ID. */
export function whoOf(me: AdminMe): { name: string; note: string; letter: string } {
  return me.owner ? { name: 'Владелец', note: 'все права', letter: 'В' } : { name: 'Помощник', note: `ID ${me.tg_id}`, letter: 'П' }
}

/** Мак показывает ⌘, остальные Ctrl. */
export function modKey(nav: { platform?: string; userAgent?: string } = navigator): string {
  return /Mac|iPhone|iPad/.test(nav.platform || nav.userAgent || '') ? '⌘' : 'Ctrl '
}
