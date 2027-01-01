import { flushSync, mount, unmount } from 'svelte'
import { readable, writable } from 'svelte/store'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import { TEXTS } from '../../lib/context'
import { golden } from '../../lib/testing/golden'
import { fakeApp, fakeTexts } from '../../lib/testing/mountTexts'
import type { MeResponse, RefResponse } from '../../lib/types.gen'
import type { SessionState } from '../session'
import { loadStyle, type DesignPage } from '../styles'
import type { HostOptions } from './host'
import { capsFor } from './methods'
import { METHODS, type MethodName } from './protocol'
import Shell from './Shell.svelte'

// Настоящий хост, но с записью опций и событий дизайну: так видно, что уходит во фрейм.
const hosts = vi.hoisted(() => [] as { o: HostOptions; emits: [string, unknown][] }[])
vi.mock('./host', async (orig) => {
  const real = await orig<typeof import('./host')>()
  return {
    ...real,
    createHost: (o: HostOptions) => {
      const h = real.createHost(o)
      const rec = { o, emits: [] as [string, unknown][] }
      hosts.push(rec)
      return { ...h, emit: (ev: Parameters<typeof h.emit>[0], d: unknown) => (rec.emits.push([ev, d]), h.emit(ev, d as never)) }
    },
  }
})

const sha = 'ab'.repeat(32)
const archive: DesignPage = { source: 'archive', url: `/design/${sha}/index.html`, origin: 'null' }

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  vi.useRealTimers()
})

async function show(page: DesignPage, phase: SessionState = 'ready', ep: Record<string, unknown> = {}, dict: Record<string, string> = {}, tg: unknown = null) {
  const me = golden<MeResponse>('me_en')
  const designLog = vi.fn(async () => ({}))
  const f = fakeApp(me, { designLog, ...ep }, { tg: tg as never })
  await f.loader.reload()
  const logout = vi.fn(async () => {})
  const session = { state: writable<SessionState>(phase), revision: readable(0), failure: readable({ status: 'loading' }), me: f.loader, logout }
  f.ctx.session = session as never
  const onFallback = vi.fn()
  // Корень вне документа: happy-dom не грузит страницы фреймов и пишет об этом в консоль, а страница дизайна
  // здесь и не нужна, проверяются атрибуты фрейма и хост.
  const root = document.createElement('div')
  const texts = fakeTexts({ 'app.login_title': 'Вход', ...dict })
  const app = mount(Shell, { target: root, props: { view: await loadStyle('card'), page, texts, onFallback }, context: new Map<unknown, unknown>([[TEXTS, texts.t], ...f.extra]) })
  flushSync()
  stop = () => void unmount(app)
  return { root, designLog, onFallback, session, texts }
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

  it('лист денег и окно Worker поверх фрейма: дизайн получает visible false, после закрытия true', async () => {
    const { root } = await show(archive)
    const h = hosts.at(-1)!
    const visible = () => h.emits.filter(([ev]) => ev === 'visible').at(-1)?.[1]
    const button = (text: string) => [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text)!
    expect(visible()).toEqual({ visible: true })

    const paid = h.o.methods.topup!({ amount: 10_000 } as never).catch((e: unknown) => e)
    flushSync()
    expect(visible()).toEqual({ visible: false })
    button('app.wd_cancel').click()
    flushSync()
    expect(await paid).toMatchObject({ e: { code: 'E7005' } })
    expect(visible()).toEqual({ visible: true })

    const alerted = h.o.methods.alert!({ text: 'Привет' } as never)
    flushSync()
    expect(visible()).toEqual({ visible: false })
    button('app.wd_ok').click()
    flushSync()
    expect(await alerted).toBeNull()
    expect(visible()).toEqual({ visible: true })
  })

  it('дизайн просит вывод: Worker показывает лист с суммой и маской, заявка только из нажатия «Вывести», отмена E7005', async () => {
    const ref = golden<RefResponse>('ref_withdraw')
    const withdraw = vi.fn(async () => ref)
    const dict = { 'app.money': '{amount} ₽', 'app.wd_withdraw_ask': 'Вывести {amount} на {details}?' }
    const { root } = await show(archive, 'ready', { withdraw, ref: vi.fn(async () => ref) }, dict)
    const h = hosts.at(-1)!
    const button = (text: string) => [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === text)!
    const details = 'Карта 0000 0000 0000 1234'
    expect(capsFor(Object.keys(METHODS) as MethodName[], golden<MeResponse>('me_en'), false, true)).toContain('withdraw')

    const done = h.o.methods.withdraw!({ amount: 100_050, details } as never)
    flushSync()
    const sheet = root.querySelector('[role="dialog"]')!
    expect(sheet.textContent).toContain('Вывести 1,000.50 ₽ на •••• 1234?') // язык абонента английский
    expect(sheet.textContent).not.toContain('0000 0000')
    expect(withdraw).not.toHaveBeenCalled()
    button('app.withdraw_btn').click()
    expect(await done).toEqual(ref)
    expect(withdraw).toHaveBeenCalledWith(100_050, details, expect.any(String))
    flushSync()
    expect(root.querySelector('[role="dialog"]')).toBeNull()

    const canceled = h.o.methods.withdraw!({ amount: 100_050, details } as never).catch((e: unknown) => e)
    flushSync()
    button('app.wd_cancel').click()
    expect(await canceled).toMatchObject({ e: { code: 'E7005' } })
    expect(withdraw).toHaveBeenCalledTimes(1)

    // Отказ сервера остаётся в листе текстом, а закрытый лист отдаёт дизайну этот отказ.
    withdraw.mockRejectedValueOnce(new ApiError(409, { code: 'E5092', text: 'Столько вывести нельзя' }))
    const refused = h.o.methods.withdraw!({ amount: 100_050, details } as never).catch((e: unknown) => e)
    flushSync()
    button('app.withdraw_btn').click()
    await new Promise((r) => setTimeout(r, 0))
    flushSync()
    expect(root.querySelector('[role="alert"]')?.textContent).toContain('E5092')
    button('app.wd_cancel').click()
    expect(await refused).toMatchObject({ e: { code: 'E5092' } })
  })

  it('в браузере поверх готового дизайна кнопка Worker «Выйти», место под неё дизайн получает отступом сверху; в Telegram её нет', async () => {
    const out = (root: HTMLElement) => [...root.querySelectorAll('button')].find((b) => b.textContent?.trim() === 'app.logout')
    const web = await show(archive)
    const h = hosts.at(-1)!
    expect(out(web.root)).toBeUndefined() // пока дизайн не готов, видна заставка Worker
    await h.o.methods.ready!({} as never)
    flushSync()
    out(web.root)!.click()
    expect(web.session.logout).toHaveBeenCalledWith(false)
    const init = await h.o.init()
    expect(init.insets.top).toBeGreaterThan(0)
    stop?.()

    const tg = { platform: 'ios', version: '8.0', BackButton: { show() {}, hide() {}, onClick() {}, offClick() {} }, onEvent() {}, offEvent() {} }
    const inTg = await show(archive, 'ready', {}, {}, tg)
    const th = hosts.at(-1)!
    await th.o.methods.ready!({} as never)
    flushSync()
    expect(out(inTg.root)).toBeUndefined()
    expect((await th.o.init()).insets).toEqual({ top: 0, right: 0, bottom: 0, left: 0 })
  })

  it('язык абонента сменился после init: событие texts несёт новый язык вместе с новыми текстами', async () => {
    const { texts } = await show(archive)
    const h = hosts.at(-1)!
    texts.set({ lang: 'en', texts: { 'app.home_connect': 'Connect' } })
    expect(h.emits.filter(([ev]) => ev === 'texts').at(-1)?.[1]).toEqual({ lang: 'en', texts: { 'app.home_connect': 'Connect' } })
  })

  it('ошибка JS дизайна: одна запись в журнал сервера за сессию', async () => {
    const s = await show(archive)
    const h = hosts.at(-1)!
    expect(await h.o.methods.reportError!({ message: 'TypeError: x is undefined', stack: 'at app.js:1' } as never)).toBeNull()
    await h.o.methods.reportError!({ message: 'ReferenceError: y' } as never)
    expect(s.designLog).toHaveBeenCalledTimes(1)
    expect(s.designLog).toHaveBeenCalledWith('error', 'TypeError: x is undefined')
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
