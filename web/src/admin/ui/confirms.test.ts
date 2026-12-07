import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AdminConfirm, AdminConfirmList } from '../../lib/types.gen'
import { golden } from '../../lib/testing/golden'
import { createConfirmWatch, pendingOf, POLL_MS, waitText, type ConfirmState } from './confirms'

function item(id: number, status: string, expires = '2026-01-01T12:02:00Z'): AdminConfirm {
  return { id, kind: 'tariff_prices', status, created_at: '2026-01-01T12:00:00Z', expires_at: expires, answered_at: null }
}

// Сервер по очереди отдаёт заготовленные списки, последний повторяется.
function server(...lists: AdminConfirm[][]) {
  const load = vi.fn(async (): Promise<AdminConfirmList> => ({ items: lists.length > 1 ? lists.shift()! : lists[0]! }))
  return load
}

function setup(load: () => Promise<AdminConfirmList>, now = Date.parse('2026-01-01T12:00:30Z')) {
  const state: ConfirmState = { wait: [], note: '' }
  const onYes = vi.fn()
  const watch = createConfirmWatch({ state, load, onYes, now: () => now })
  return { state, onYes, watch }
}

const hhmm = (iso: string) => {
  const d = new Date(iso)
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('ожидание «Да»', () => {
  it('эталон API: заявка ждёт, плашка со сроком', async () => {
    const list = golden<AdminConfirmList>('admin_confirms')
    const { state, watch } = setup(async () => list)
    await watch.start()
    expect(state.wait).toEqual([{ id: 7, expiresAt: '2026-01-01T12:02:00Z' }])
    expect(waitText(state.wait)).toBe(`Ждёт «Да» в боте до ${hhmm('2026-01-01T12:02:00Z')}`)
    watch.stop()
  })

  it('без заявок не опрашивает', async () => {
    const load = server([])
    const { state, watch } = setup(load)
    await watch.start()
    await vi.advanceTimersByTimeAsync(POLL_MS * 5)
    expect(load).toHaveBeenCalledTimes(1)
    expect(state.wait).toEqual([])
    expect(waitText(state.wait)).toBe('')
  })

  it('ответ с pending: плашка сразу, опрос раз в 2 секунды, после «Да» экран перечитывается и опрос стоит', async () => {
    const load = server([item(7, 'wait')], [item(7, 'wait')], [item(7, 'yes')])
    const { state, onYes, watch } = setup(load)
    expect(watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })).toBe(true)
    expect(state.wait).toEqual([{ id: 7, expiresAt: '2026-01-01T12:02:00Z' }])
    expect(load).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(load).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(load).toHaveBeenCalledTimes(2)
    expect(onYes).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(onYes).toHaveBeenCalledTimes(1)
    expect(state.wait).toEqual([])
    expect(state.note).toBe('')
    await vi.advanceTimersByTimeAsync(POLL_MS * 5)
    expect(load).toHaveBeenCalledTimes(3)
  })

  it.each([
    ['no', 'В боте ответили «Нет», ничего не изменилось'],
    ['expired', 'Срок «Да» вышел, ничего не изменилось'],
  ])('ответ %s: короткое сообщение, экран не перечитывается', async (status, note) => {
    const { state, onYes, watch } = setup(server([item(7, status)]))
    watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(state.wait).toEqual([])
    expect(state.note).toBe(note)
    expect(onYes).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(10_000)
    expect(state.note).toBe('')
  })

  it('«Да» нажато, действие ещё идёт: экран не перечитывается, плашка пишет, что выполняется', async () => {
    const load = server([item(7, 'running')], [item(7, 'yes')])
    const { state, onYes, watch } = setup(load)
    watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(onYes).not.toHaveBeenCalled()
    expect(waitText(state.wait)).toBe('Выполняется после «Да» в боте')
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(onYes).toHaveBeenCalledTimes(1)
    expect(state.wait).toEqual([])
  })

  it('после «Да» действие не выполнилось: сообщение с причиной, экран не перечитывается', async () => {
    const failed = { ...item(7, 'failed'), error: { code: 'E4010', text: 'Токен не подошёл' } }
    const { state, onYes, watch } = setup(server([failed]))
    watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(onYes).not.toHaveBeenCalled()
    expect(state.wait).toEqual([])
    expect(state.note).toBe('«Да» нажато, но действие не выполнилось: Токен не подошёл (E4010)')
    watch.stop()
  })

  it('ответ без pending: ничего не ждём', async () => {
    const load = server([])
    const { state, watch } = setup(load)
    expect(watch.track({ pending: false })).toBe(false)
    expect(watch.track({})).toBe(false)
    expect(watch.track({ pending: true })).toBe(false) // без номера заявки следить не за чем
    await vi.advanceTimersByTimeAsync(POLL_MS * 2)
    expect(load).not.toHaveBeenCalled()
    expect(state.wait).toEqual([])
  })

  it('заявка ещё не видна в списке: держится до своего срока', async () => {
    const { state, watch } = setup(server([]), Date.parse('2026-01-01T12:01:00Z'))
    watch.track({ pending: true, confirm_id: 9, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(state.wait.map((w) => w.id)).toEqual([9])
    watch.stop()
  })

  it('заявка пропала из списка после срока: плашка уходит', async () => {
    const { state, watch } = setup(server([]), Date.parse('2026-01-01T12:03:00Z'))
    watch.track({ pending: true, confirm_id: 9, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(state.wait).toEqual([])
  })

  it('сеть упала: опрос продолжается, пока заявка ждёт', async () => {
    let fail = true
    const load = vi.fn(async (): Promise<AdminConfirmList> => {
      if (fail) throw new Error('offline')
      return { items: [item(7, 'yes')] }
    })
    const { onYes, watch } = setup(load)
    watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    fail = false
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(load).toHaveBeenCalledTimes(2)
    expect(onYes).toHaveBeenCalledTimes(1)
  })

  it('две заявки: ближайший срок и число', async () => {
    const { state, watch } = setup(server([item(8, 'wait', '2026-01-01T12:05:00Z'), item(7, 'wait', '2026-01-01T12:02:00Z')]))
    await watch.start()
    expect(state.wait.map((w) => w.id)).toEqual([7, 8])
    expect(waitText(state.wait)).toBe(`Ждут «Да» в боте: 2, ближайшая до ${hhmm('2026-01-01T12:02:00Z')}`)
    watch.stop()
  })

  it('track во время запроса не запускает второй опрос', async () => {
    const load = server([item(7, 'wait')])
    const { watch } = setup(load)
    watch.track({ pending: true, confirm_id: 7, expires_at: '2026-01-01T12:02:00Z' })
    watch.track({ pending: true, confirm_id: 8, expires_at: '2026-01-01T12:02:00Z' })
    await vi.advanceTimersByTimeAsync(POLL_MS)
    expect(load).toHaveBeenCalledTimes(1)
    watch.stop()
  })
})

describe('выход', () => {
  it('stop во время запроса: ответ не возвращает плашку и опрос не идёт дальше', async () => {
    let answer: (l: AdminConfirmList) => void = () => {}
    const load = vi.fn(() => new Promise<AdminConfirmList>((r) => (answer = r)))
    const { state, watch } = setup(load)
    const first = watch.start()
    watch.stop()
    answer({ items: [item(7, 'wait')] })
    await first
    await vi.advanceTimersByTimeAsync(POLL_MS * 3)
    expect(state.wait).toEqual([])
    expect(load).toHaveBeenCalledTimes(1)
  })
})

describe('pendingOf', () => {
  it('берёт номер и срок из ответа', () => {
    expect(pendingOf({ pending: true, confirm_id: 3, expires_at: '2026-01-01T12:02:00Z' })).toEqual({ id: 3, expiresAt: '2026-01-01T12:02:00Z' })
    expect(pendingOf({ pending: true, confirm_id: 3, expires_at: null })).toBeNull()
    expect(pendingOf({ pending: false, confirm_id: 3, expires_at: '2026-01-01T12:02:00Z' })).toBeNull()
  })
})
