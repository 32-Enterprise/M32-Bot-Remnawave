import { readable } from 'svelte/store'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { golden } from '../../lib/testing/golden'
import type { MeResponse } from '../../lib/types.gen'
import { previewDesign, type DesignPreviewOptions } from './preview'

// Превью своего дизайна на настоящем хосте моста: фрейм и окно админки фейковые, порт настоящий.

const palette = golden<MeResponse>('me_with_sub').palette
const t = readable((key: string) => 'текст ' + key)

function fakeFrameWindow() {
  const sent: { msg: unknown; ports: MessagePort[] }[] = []
  return {
    sent,
    postMessage(msg: unknown, _target: string, transfer?: Transferable[]) {
      sent.push({ msg, ports: (transfer ?? []) as MessagePort[] })
    },
  }
}

function fakeWin() {
  let fn: ((e: MessageEvent) => void) | null = null
  return {
    addEventListener: (_: string, f: (e: MessageEvent) => void) => void (fn = f),
    removeEventListener: () => void (fn = null),
    deliver: (data: unknown, source: unknown, origin: string) => fn?.({ data, source, origin } as MessageEvent),
  }
}

const opened: MessagePort[] = []
let fetchSpy: MockInstance
beforeEach(() => {
  fetchSpy = vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('запрос из превью'))
})
afterEach(() => {
  for (const p of opened.splice(0)) p.close()
  vi.restoreAllMocks()
})

async function setup(over: Partial<DesignPreviewOptions> = {}) {
  const frameWin = fakeFrameWindow()
  const win = fakeWin()
  const log = vi.fn()
  const fallback = vi.fn()
  const preview = previewDesign({
    frame: { contentWindow: frameWin },
    origin: 'null',
    win: win as unknown as DesignPreviewOptions['win'],
    palette,
    t,
    texts: { 'app.title': 'Кабинет' },
    appName: 'Север VPN',
    state: 'active',
    scheme: 'light',
    viewport: { width: 375, height: 698 },
    onLog: log,
    onFallback: fallback,
    ...over,
  })
  win.deliver({ wd: 'hello', v: [1], sdk: '1.0.0' }, frameWin, 'null')
  const port = frameWin.sent[0]!.ports[0]!
  opened.push(port)
  const inbox: Record<string, unknown>[] = []
  let wake: (() => void) | null = null
  port.onmessage = (e) => {
    inbox.push(e.data)
    wake?.()
  }
  /** Следующее сообщение по порту. */
  async function next(): Promise<Record<string, unknown>> {
    while (inbox.length === 0) await new Promise<void>((r) => (wake = r))
    return inbox.shift()!
  }
  let id = 0
  async function call(m: string, p?: unknown) {
    port.postMessage(p === undefined ? { id: ++id, m } : { id: ++id, m, p })
    return next()
  }
  return { preview, log, fallback, next, call, frameWin }
}

describe('превью своего дизайна', () => {
  it('init на примере: режим preview, тема, ширина, палитра и тексты админки, деньги в возможностях', async () => {
    const s = await setup()
    const init = (await s.next()) as { ev: string; d: Record<string, unknown> & { me: MeResponse; caps: string[] } }
    expect(init.ev).toBe('init')
    expect(init.d).toMatchObject({ mode: 'preview', platform: 'web', tg: { in: false }, lang: 'ru', scheme: 'light', viewport: { width: 375, height: 698 }, texts: { 'app.title': 'Кабинет' } })
    expect(init.d.palette).toEqual(palette)
    expect(init.d.me).toMatchObject({ app_name: 'Север VPN', style: 'custom', username: 'user' })
    expect(init.d.me.sub?.days_left).toBe(18)
    expect(init.d.caps).toEqual(expect.arrayContaining(['me', 'tariffs', 'buy', 'topup', 'ready', 'reportError']))
    expect(init.d.caps).not.toContain('haptic') // вне Telegram
    expect(s.log).toHaveBeenCalledWith('hello', '1.0.0')
  })

  it('чтение отдаёт пример, покупка и другие действия отказом E7007, в сеть ничего', async () => {
    const s = await setup()
    await s.next()
    const tariffs = (await s.call('tariffs')) as { ok: boolean; r: { tariffs: unknown[] } }
    expect(tariffs.ok).toBe(true)
    expect(tariffs.r.tariffs).toHaveLength(2)
    const gift = (await s.call('tariffs', { gift: true })) as { ok: boolean; r: { tariffs: unknown[] } }
    expect([gift.ok, gift.r.tariffs]).toEqual([true, tariffs.r.tariffs])
    expect(await s.call('buy', { tariff_id: 1, days: 30 })).toMatchObject({ ok: false, e: { code: 'E7007', text: 'текст err.bridge_preview' } })
    expect(await s.call('deviceDelete', { hwid: 'sample-1' })).toMatchObject({ ok: false, e: { code: 'E7007' } })
    expect(s.log).toHaveBeenCalledWith('error', 'E7007', { m: 'buy', text: 'текст err.bridge_preview' })
    expect(fetchSpy).not.toHaveBeenCalled()
  })

  it('переключение состояния, темы и ширины: события me, theme и viewport, чтение уже по новому состоянию', async () => {
    const s = await setup()
    await s.next()
    s.preview.set({ state: 'none' })
    const me = (await s.next()) as { ev: string; d: MeResponse }
    expect(me.ev).toBe('me')
    expect(me.d.sub).toBeNull()
    expect(me.d.trial_available).toBe(true)
    expect(await s.call('history')).toMatchObject({ ok: true, r: { items: [] } })
    s.preview.set({ state: 'expired' })
    expect(((await s.next()) as { d: MeResponse }).d.sub?.state).toBe('expired')
    s.preview.set({ scheme: 'dark' })
    expect(await s.next()).toEqual({ ev: 'theme', d: { scheme: 'dark', palette } })
    s.preview.set({ viewport: { width: 320, height: 595 } })
    expect(await s.next()).toEqual({ ev: 'viewport', d: { width: 320, height: 595 } })
    // То же самое: событий нет, следующее сообщение это ответ на запрос.
    s.preview.set({ scheme: 'dark', viewport: { width: 320, height: 595 }, state: 'expired' })
    expect(await s.call('me')).toMatchObject({ ok: true, r: { sub: { state: 'expired' } } })
  })

  it('ready и ошибка JS дизайна попадают в журнал', async () => {
    const s = await setup()
    await s.next()
    expect(await s.call('ready')).toEqual({ id: 1, ok: true, r: null })
    expect(await s.call('reportError', { message: 'x is not defined', stack: 'at app.js:3' })).toEqual({ id: 2, ok: true, r: null })
    expect(s.log).toHaveBeenCalledWith('ready', '')
    expect(s.log).toHaveBeenCalledWith('js', 'x is not defined')
  })

  it('нет ready после init: откат, как у абонента', async () => {
    vi.useFakeTimers()
    try {
      const s = await setup({ timeoutMs: 1000 })
      await vi.advanceTimersByTimeAsync(1001)
      expect(s.fallback).toHaveBeenCalledWith('ready')
    } finally {
      vi.useRealTimers()
    }
  })
})
