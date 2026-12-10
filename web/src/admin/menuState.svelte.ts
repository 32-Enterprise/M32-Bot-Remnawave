import type { AdminMenu } from '../lib/types.gen'
import { api } from './api'
import type { StateKey } from './menu'

// Живое состояние пунктов меню одним запросом /api/admin/menu. Каркас спрашивает его при каждом переходе
// между экранами, но не чаще раза в MENU_EVERY: быстрые переходы не гоняют сервер.

export const MENU_EVERY = 15_000

/** Подпись справа от пункта. warn: проблема, подпись цветом «внимание». */
export interface Meta {
  text: string
  warn: boolean
}

const num = (n: number) => n.toLocaleString('ru-RU')

/** Подпись состояния пункта. head: на свёрнутом разделе, там короче. null: показывать нечего или нет права. */
export function metaOf(key: StateKey | undefined, s: AdminMenu | null, head = false): Meta | null {
  if (!key || !s) return null
  switch (key) {
    case 'pending':
      return s.pending_payments ? { text: head ? num(s.pending_payments) : `${num(s.pending_payments)} ждут`, warn: true } : null
    case 'withdrawals':
      return s.open_withdrawals ? { text: head ? num(s.open_withdrawals) : `${num(s.open_withdrawals)} ждут`, warn: true } : null
    case 'gateways':
      return s.gateways ? { text: `${s.gateways.on} вкл`, warn: false } : null
    case 'active':
      return s.active_subs === null ? null : { text: num(s.active_subs), warn: false }
    case 'broadcast':
      return s.broadcast_running ? { text: 'идёт', warn: false } : null
    case 'miniapp':
      return s.miniapp === null ? null : { text: s.miniapp ? 'вкл' : 'выкл', warn: false }
    case 'maintenance':
      return s.maintenance === null ? null : { text: s.maintenance ? 'вкл' : 'выкл', warn: s.maintenance }
  }
}

export const menuLive = $state<{ data: AdminMenu | null }>({ data: null })

let last = -Infinity
let busy = false

/** Перечитывает состояние меню, если с прошлого раза прошло MENU_EVERY. Не ответил сервер: числа остаются
 * прежними, следующий переход спросит снова. */
export async function refreshMenu(now = Date.now()): Promise<void> {
  if (busy || now - last < MENU_EVERY) return
  busy = true
  last = now
  try {
    menuLive.data = await api<AdminMenu>('GET', '/menu')
  } catch {
    last = -Infinity
  } finally {
    busy = false
  }
}

/** Забывает состояние: после выхода и в тестах. */
export function resetMenu(): void {
  last = -Infinity
  busy = false
  menuLive.data = null
}
