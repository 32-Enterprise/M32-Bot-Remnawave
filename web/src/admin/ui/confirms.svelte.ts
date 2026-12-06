import { api } from '../api'
import type { AdminConfirmList } from '../../lib/types.gen'
import { createConfirmWatch, type ConfirmState, type PendingLike } from './confirms'

// Одна плашка «Да» на всю админку. После «Да» на window уходит событие RELOAD: каркас перечитывает экран.
export const RELOAD = 'admin:reload'

export const confirmState = $state<ConfirmState>({ wait: [], note: '' })

export const confirms = createConfirmWatch({
  state: confirmState,
  load: () => api<AdminConfirmList>('GET', '/confirms'),
  onYes: () => dispatchEvent(new Event(RELOAD)),
})

/** Для экранов: отдать ответ действия. true, если оно ждёт «Да», плашка в шапке уже стоит. */
export function trackPending(res: PendingLike): boolean {
  return confirms.track(res)
}
