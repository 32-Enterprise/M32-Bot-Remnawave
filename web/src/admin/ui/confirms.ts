import type { AdminConfirm, AdminConfirmList } from '../../lib/types.gen'

// Ожидание «Да» в боте. Действие, которое ждёт «Да», отвечает pending, confirm_id и expires_at. Помощник ставит
// заявку на плашку и раз в 2 секунды спрашивает GET /api/admin/confirms, пока хоть одна заявка ждёт.
// Пока после «Да» действие идёт (running), плашка пишет, что выполняется. После выполнения (yes) зовёт onYes,
// экран перечитывается. Действие не выполнилось (failed), «Нет» или конец срока: короткое сообщение, экран прежний.
// Сроки приходят с сервера, своих сроков здесь нет.

/** Ответ действия, которое может ждать «Да». Так выглядят ответы настроек, тарифов, техработ, команды и рассылок. */
export interface PendingLike {
  pending?: boolean | null
  confirm_id?: number
  expires_at?: string | null
}

export interface Wait {
  id: number
  expiresAt: string
  running?: boolean // «Да» нажато, действие ещё идёт
}

export interface ConfirmState {
  wait: Wait[] // ждут ответа, ближайший срок первым
  note: string // короткое сообщение после «Нет» или конца срока
}

export const POLL_MS = 2000
export const NOTE_MS = 6000

const NOTES: Record<string, string> = {
  no: 'В боте ответили «Нет», ничего не изменилось',
  expired: 'Срок «Да» вышел, ничего не изменилось',
}

export function pendingOf(res: PendingLike): Wait | null {
  if (res.pending !== true || !res.confirm_id || !res.expires_at) return null
  return { id: res.confirm_id, expiresAt: res.expires_at }
}

function hhmm(iso: string): string {
  const d = new Date(iso)
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

/** Текст плашки: «Ждёт «Да» в боте до 21:42». Пустая строка, если ничего не ждёт. */
export function waitText(wait: Wait[]): string {
  const left = wait.filter((w) => !w.running)
  const first = left[0]
  if (!first) return wait.length ? 'Выполняется после «Да» в боте' : ''
  if (left.length === 1) return `Ждёт «Да» в боте до ${hhmm(first.expiresAt)}`
  return `Ждут «Да» в боте: ${left.length}, ближайшая до ${hhmm(first.expiresAt)}`
}

function failText(c: AdminConfirm): string {
  const why = c.error ? `: ${c.error.text} (${c.error.code})` : ', подробности в журнале'
  return `«Да» нажато, но действие не выполнилось${why}`
}

export interface WatchDeps {
  state: ConfirmState
  load: () => Promise<AdminConfirmList>
  onYes: () => void
  now?: () => number
}

export function createConfirmWatch({ state, load, onYes, now = Date.now }: WatchDeps) {
  const waiting = new Map<number, { expiresAt: string; running: boolean }>() // номер заявки, срок, идёт ли действие
  let timer: ReturnType<typeof setTimeout> | null = null
  let noteTimer: ReturnType<typeof setTimeout> | null = null
  let busy = false
  let round = 0 // stop() меняет номер: ответ запроса, начатого до остановки, не возвращает плашку

  function publish() {
    state.wait = [...waiting]
      .map(([id, w]) => (w.running ? { id, expiresAt: w.expiresAt, running: true } : { id, expiresAt: w.expiresAt }))
      .sort((a, b) => Date.parse(a.expiresAt) - Date.parse(b.expiresAt))
  }

  function say(text: string) {
    state.note = text
    if (noteTimer) clearTimeout(noteTimer)
    noteTimer = setTimeout(() => (state.note = ''), NOTE_MS)
  }

  // apply сверяет список с сервера с тем, что ждём. Заявка, которой ещё нет в списке (ответ действия пришёл
  // раньше, чем она попала в список), держится до своего срока.
  function apply(items: AdminConfirm[]) {
    const byId = new Map(items.map((c) => [c.id, c]))
    let yes = false
    for (const [id, w] of waiting) {
      const c = byId.get(id)
      if (!c) {
        if (Date.parse(w.expiresAt) <= now()) waiting.delete(id)
        continue
      }
      if (c.status === 'wait' || c.status === 'running') continue
      waiting.delete(id)
      if (c.status === 'yes') yes = true
      else if (c.status === 'failed') say(failText(c))
      else say(NOTES[c.status] ?? NOTES.expired!)
    }
    for (const c of items) {
      if (c.status === 'wait' || c.status === 'running') waiting.set(c.id, { expiresAt: c.expires_at, running: c.status === 'running' })
    }
    publish()
    if (yes) onYes()
  }

  function schedule() {
    if (timer || busy || waiting.size === 0) return
    timer = setTimeout(() => {
      timer = null
      void poll()
    }, POLL_MS)
  }

  async function poll() {
    const mine = round
    busy = true
    try {
      const list = await load()
      if (mine === round) apply(list.items)
    } catch {
      // Сеть или сервер не ответили: плашка остаётся, следующий опрос через 2 секунды.
    } finally {
      busy = false
    }
    if (mine === round) schedule()
  }

  return {
    /** Первый опрос при входе: подхватывает заявки, созданные до перезагрузки страницы. */
    start: () => poll(),
    /** Принимает ответ действия. true, если действие ждёт «Да»: плашка уже стоит, опрос идёт. */
    track(res: PendingLike): boolean {
      const w = pendingOf(res)
      if (!w) return false
      waiting.set(w.id, { expiresAt: w.expiresAt, running: false })
      publish()
      schedule()
      return true
    },
    stop() {
      round++
      if (timer) clearTimeout(timer)
      if (noteTimer) clearTimeout(noteTimer)
      timer = noteTimer = null
      waiting.clear()
      publish()
      state.note = ''
    },
  }
}

export type ConfirmWatch = ReturnType<typeof createConfirmWatch>
