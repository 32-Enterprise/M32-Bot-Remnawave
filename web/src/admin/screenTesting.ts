// Помощники тестов экранов админки: настройки для экранов, сервер на фейке, монтирование. В сборку не попадает.
import { vi } from 'vitest'
import { flushSync } from 'svelte'
import { render } from '../lib/testing/mountTexts'
import TestFrame from './TestFrame.svelte'
import type { AdminSetting } from '../lib/types.gen'

export const setting = (key: string, value: string, over: Partial<AdminSetting> = {}): AdminSetting => ({
  key,
  kind: 'string',
  group: 'bot',
  desc: '',
  default: '',
  value,
  changed: false,
  secret: false,
  confirm: false,
  restart: false,
  screen: 'settings',
  ...over,
})

export const botSettings: AdminSetting[] = [
  setting('bot.mode', 'text', { screen: 'miniapp' }),
  setting('app.miniapp', 'false', { kind: 'bool', screen: 'miniapp' }),
  setting('app.name', 'Север', { screen: 'miniapp' }),
  setting('support.contact', '@help', { desc: 'Контакт поддержки: @имя или ссылка. Его видят заблокированные абоненты' }),
  setting('connect.apps', 'happ', { desc: 'Приложения на экране подключения через запятую' }),
  setting('bot.token', '', { secret: true }),
  setting('trial.days', '3', { kind: 'int', group: 'trial', screen: '', desc: 'Сколько дней длится пробный период' }),
  setting('stars.rate', '150', { kind: 'money', group: 'pay', screen: '', desc: 'Сколько копеек стоит одна звезда Telegram' }),
  setting('bot.polling', 'false', { kind: 'bool', screen: '', restart: true, desc: 'Опрос getUpdates вместо вебхука' }),
]

type Reply = { status?: number; body: unknown }
type Route = (body: unknown) => Reply

// Сервер на фейке: ответ по адресу, запросы записываются.
export function fakeServer(routes: Record<string, Route>) {
  const calls: { path: string; body: unknown }[] = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, init?: RequestInit) => {
      const path = url.replace('/api/admin', '')
      const body = init?.body ? JSON.parse(String(init.body)) : undefined
      calls.push({ path, body })
      const r = routes[path]?.(body) ?? { body: {} }
      return new Response(JSON.stringify(r.body), { status: r.status ?? 200 })
    }),
  )
  return calls
}

const wait = (ms = 0) => new Promise((r) => setTimeout(r, ms))
export const settle = async (ms = 0) => {
  await wait(ms)
  flushSync()
}

let stop: (() => void) | undefined

/** Убирает экран, фейк сервера и перекраску страницы: зовётся в afterEach. */
export function cleanup() {
  stop?.()
  stop = undefined
  vi.unstubAllGlobals()
  document.documentElement.removeAttribute('style')
}

export function show(comp: unknown) {
  const r = render(TestFrame as never, { comp } as never)
  stop = r.unmount
  return r.root
}

export const button = (root: HTMLElement, text: string) =>
  [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text) as HTMLButtonElement

export function type(input: HTMLInputElement, value: string) {
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  flushSync()
}

