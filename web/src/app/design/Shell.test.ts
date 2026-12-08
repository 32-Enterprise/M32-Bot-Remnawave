import { flushSync, mount, unmount } from 'svelte'
import { readable, writable } from 'svelte/store'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { TEXTS } from '../../lib/context'
import { golden } from '../../lib/testing/golden'
import { fakeApp, fakeTexts } from '../../lib/testing/mountTexts'
import type { MeResponse } from '../../lib/types.gen'
import type { SessionState } from '../session'
import { loadStyle, type DesignPage } from '../styles'
import Shell from './Shell.svelte'

const sha = 'ab'.repeat(32)
const archive: DesignPage = { source: 'archive', url: `/design/${sha}/index.html`, origin: 'null' }

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.useRealTimers()
})

async function show(page: DesignPage, phase: SessionState = 'ready') {
  const me = golden<MeResponse>('me_en')
  const designLog = vi.fn(async () => ({}))
  const f = fakeApp(me, { designLog })
  await f.loader.reload()
  const session = { state: writable<SessionState>(phase), revision: readable(0), failure: readable({ status: 'loading' }), me: f.loader }
  f.ctx.session = session as never
  const onFallback = vi.fn()
  // Корень вне документа: happy-dom не грузит страницы фреймов и пишет об этом в консоль, а страница дизайна
  // здесь и не нужна, проверяются атрибуты фрейма и хост.
  const root = document.createElement('div')
  const texts = fakeTexts({ 'app.login_title': 'Вход' })
  const app = mount(Shell, { target: root, props: { view: await loadStyle('card'), page, texts, onFallback }, context: new Map<unknown, unknown>([[TEXTS, texts.t], ...f.extra]) })
  flushSync()
  stop = () => void unmount(app)
  return { root, designLog, onFallback, session }
}

describe('оболочка своего дизайна', () => {
  it('архив во фрейме-песочнице без allow-same-origin, без разрешений и без адреса страницы', async () => {
    const { root } = await show(archive)
    const frame = root.querySelector('iframe')!
    expect(frame.getAttribute('src')).toBe(archive.url)
    expect(frame.getAttribute('sandbox')).toBe('allow-scripts allow-forms')
    expect(frame.getAttribute('referrerpolicy')).toBe('no-referrer')
    expect(frame.hasAttribute('allow')).toBe(false)
    expect(frame.hasAttribute('allowfullscreen')).toBe(false)
  })

  it('свой хостинг: allow-same-origin на чужом источнике', async () => {
    const { root } = await show({ source: 'url', url: 'https://design.example.org/', origin: 'https://design.example.org' })
    expect(root.querySelector('iframe')!.getAttribute('sandbox')).toBe('allow-scripts allow-forms allow-same-origin')
  })

  it('пока дизайн не готов, фрейм скрыт под заставкой; вход Worker поверх фрейма', async () => {
    const { root } = await show(archive, 'login')
    expect(root.querySelector('iframe')!.classList.contains('shown')).toBe(false)
    expect(root.querySelector('.wd-cover')).not.toBeNull()
    expect(root.querySelector('.wd-cover')!.textContent).toContain('Вход')
  })

  it('нет hello за 15 секунд: откат на встроенный вид и запись сбоя', async () => {
    vi.useFakeTimers()
    const s = await show(archive)
    vi.advanceTimersByTime(15_000)
    flushSync()
    expect(s.onFallback).toHaveBeenCalledTimes(1)
    expect(s.designLog).toHaveBeenCalledWith('timeout')
  })
})
