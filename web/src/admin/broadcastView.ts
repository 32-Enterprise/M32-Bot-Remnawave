import type { AdminBroadcast } from '../lib/types.gen'
import { dt } from './format'
import { plain } from './labels'
import type { Tone } from './ui/Pill.svelte'

import { segments } from './segments'

export { segments }

export const statusTitle: Record<string, string> = {
  draft: 'Черновик',
  running: 'Идёт',
  done: 'Готово',
  cancelled: 'Отменена',
}

const statusTone: Record<string, Tone> = { draft: 'muted', running: 'info', done: 'ok', cancelled: 'warn' }

// countsText: сколько доставлено из скольких, неудачи и блокировки только если были. Черновик ещё ничего не слал.
function countsText(b: AdminBroadcast): string {
  if (b.status === 'draft') return 'Ещё не запускалась'
  const parts = [`Доставлено ${b.sent} из ${b.total}`]
  if (b.failed > 0) parts.push(`не удалось ${b.failed}`)
  if (b.blocked > 0) parts.push(`заблокировали бота ${b.blocked}`)
  return parts.join(', ')
}

// bcView это рассылка для экрана: прогресс в процентах и что с ней можно сделать.
export function bcView(b: AdminBroadcast) {
  const handled = b.sent + b.failed + b.blocked
  const text = plain(b.text) // в таблице текст без разметки Telegram
  return {
    id: b.id,
    segment: segments.find((s) => s.id === b.segment)?.title ?? b.segment,
    status: statusTitle[b.status] ?? b.status,
    tone: statusTone[b.status] ?? 'muted',
    text: text.length > 80 ? text.slice(0, 80).trimEnd() + '…' : text,
    progress: b.total > 0 ? Math.min(100, Math.round((handled / b.total) * 100)) : 0,
    counts: countsText(b),
    created: dt(b.created_at),
    draft: b.status === 'draft',
    canStart: b.status === 'draft',
    canTest: b.status === 'draft',
    canCancel: b.status === 'draft' || b.status === 'running',
    running: b.status === 'running',
  }
}
