// Зависимости модели для тестов: роутер и главная записывают вызовы, тексты отдают ключ. В сборку не попадает:
// его берут только тесты модели.
import { readable, writable } from 'svelte/store'
import { vi } from 'vitest'
import { format, type Translate } from '../../lib/texts'
import type { MeResponse } from '../../lib/types.gen'
import type { Loader, View } from '../../lib/view'
import type { Endpoints } from '../endpoints'
import type { ModelDeps } from './deps'

export function testDeps(ep: Partial<Endpoints> = {}, me?: MeResponse, dict: Record<string, string> = {}) {
  const view = writable<View<MeResponse>>(me ? { status: 'ready', data: me } : { status: 'loading' })
  const loader: Loader<MeResponse> = { subscribe: view.subscribe, reload: vi.fn(async () => {}), refresh: vi.fn(async () => {}) }
  const go = vi.fn<(path: string) => void>()
  const t: Translate = (key, vars) => format(dict[key] ?? key, vars)
  const router = { path: readable('/'), go, replace: vi.fn(), back: vi.fn(), canBack: () => false }
  const d: ModelDeps = { ep: ep as Endpoints, router, me: loader, tg: null, win: window, t: readable(t) }
  return { d, go, loader }
}
