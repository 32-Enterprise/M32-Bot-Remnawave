import type { Snippet } from 'svelte'
import type { AdminMe } from '../../lib/types.gen'

// Общее состояние каркаса: действия экрана в шапке листа, окно поиска и лист «Ещё» на телефоне.
export const shell = $state<{ actions: Snippet | null; search: boolean; more: boolean }>({ actions: null, search: false, more: false })

/** Открывает поиск по всей админке и закрывает лист «Ещё». */
export function openSearch(): void {
  shell.more = false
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
