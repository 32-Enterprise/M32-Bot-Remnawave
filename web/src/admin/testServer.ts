// Сервер админки на фейке для тестов экранов: ответ по методу и адресу, запросы записываются. В сборку не попадает.
import { flushSync } from 'svelte'
import { vi } from 'vitest'
import { render } from '../lib/testing/mountTexts'
import TestFrame from './TestFrame.svelte'

export interface Call {
  method: string
  path: string // без /api/admin, со строкой запроса
  body: unknown // JSON разобран, файл как есть
  type?: string // Content-Type запроса
}

/** Ответ на запрос: тело JSON, [статус, тело] или готовый Response (файл как есть). Нет ответа: 404. */
export type Route = (body: unknown, path: string) => unknown

export function fakeServer(routes: Record<string, Route | unknown>) {
  const calls: Call[] = []
  const f = vi.fn(async (url: string, init?: RequestInit) => {
    const method = init?.method ?? 'GET'
    const path = url.replace('/api/admin', '')
    const body = typeof init?.body === 'string' ? JSON.parse(init.body) : (init?.body ?? undefined)
    const type = (init?.headers as Record<string, string> | undefined)?.['Content-Type']
    calls.push(type ? { method, path, body, type } : { method, path, body })
    const bare = path.split('?')[0]
    const hit = routes[`${method} ${path}`] ?? routes[`${method} ${bare}`]
    if (hit === undefined) return new Response('{"code":"E404","text":"нет"}', { status: 404 })
    const out = typeof hit === 'function' ? (hit as Route)(body, path) : hit
    if (out instanceof Response) return out
    if (Array.isArray(out) && typeof out[0] === 'number') return new Response(JSON.stringify(out[1]), { status: out[0] })
    return new Response(JSON.stringify(out), { status: 200 })
  })
  vi.stubGlobal('fetch', f)
  return calls
}

/** Ждёт ответы фейка и перерисовку. */
export async function settle(ms = 0) {
  await new Promise((r) => setTimeout(r, ms))
  flushSync()
  await new Promise((r) => setTimeout(r, 0))
  flushSync()
}

let stop: (() => void) | undefined

/** Монтирует экран. Прошлый экран теста размонтируется. */
export async function showScreen(comp: unknown, props: Record<string, unknown> = {}) {
  stop?.()
  const r = render(TestFrame as never, { comp, props } as never)
  stop = r.unmount
  await settle()
  return r.root
}

export function unmountScreen() {
  stop?.()
  stop = undefined
  vi.unstubAllGlobals()
}

/** Кнопка по тексту. */
export function button(root: HTMLElement, text: string): HTMLButtonElement {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === text)
  if (!b) throw new Error(`нет кнопки «${text}»: ${[...root.querySelectorAll('button')].map((x) => x.textContent?.trim()).join(', ')}`)
  return b
}

export function type(el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement, value: string) {
  el.value = value
  el.dispatchEvent(new Event(el instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true }))
  flushSync()
}
