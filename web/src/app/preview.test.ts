import { flushSync, mount, tick, unmount } from 'svelte'
import { readable } from 'svelte/store'
import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { golden } from '../lib/testing/golden'
import type { MeResponse } from '../lib/types.gen'
import { homeKind, type HomeKind } from './model/home'
import { previewApp, previewData } from './preview'
import { loadStyle, STYLE_NAMES, type StyleName } from './styles'

const palette = golden<MeResponse>('me_with_sub').palette
const t = readable((key: string) => key)
const now = new Date('2026-03-12T12:00:00Z')
const STATES: HomeKind[] = ['active', 'ending', 'expired', 'none']

let fetchSpy: MockInstance
let xhrSpy: MockInstance
let openSpy: MockInstance
beforeEach(() => {
  window.location.hash = ''
  fetchSpy = vi.spyOn(globalThis, 'fetch').mockRejectedValue(new Error('запрос из примера'))
  xhrSpy = vi.spyOn(XMLHttpRequest.prototype, 'open')
  openSpy = vi.spyOn(window, 'open').mockReturnValue(null)
})
afterEach(() => vi.restoreAllMocks())

async function settle() {
  for (let i = 0; i < 5; i++) {
    await tick()
    await Promise.resolve()
  }
  flushSync()
}

async function show(style: StyleName, state: HomeKind) {
  const p = previewApp({ style, t, palette, appName: 'Сеть', state, now })
  const target = document.createElement('div')
  document.body.append(target)
  const app = mount((await loadStyle(style)).home, { target, props: { params: {} }, context: p.context })
  await settle()
  return {
    target,
    rename: p.rename,
    stop() {
      void unmount(app)
      target.remove()
    },
  }
}

function untouched() {
  expect(fetchSpy).not.toHaveBeenCalled()
  expect(xhrSpy).not.toHaveBeenCalled()
  expect(openSpy).not.toHaveBeenCalled()
  expect(window.location.hash).toBe('')
}

describe('кабинет на примере', () => {
  it('пример в каждом состоянии главной такой, как его видит модель', () => {
    for (const state of STATES) expect(homeKind(previewData({ style: 'card', t, palette, state, now }).me), state).toBe(state)
  })

  it('главная каждого вида рисуется без единого запроса, нажатия ничего не делают', async () => {
    for (const style of STYLE_NAMES) {
      for (const state of STATES) {
        const r = await show(style, state)
        const home = r.target.querySelector('.home')
        expect(home, `${style} ${state}`).not.toBeNull()
        expect(r.target.textContent).toContain('Сеть')
        for (const b of r.target.querySelectorAll('button')) b.click()
        await settle()
        untouched()
        r.stop()
      }
    }
  })

  it('главная показывает действие по состоянию примера', async () => {
    const want: Record<HomeKind, string> = { active: 'app.home_connect', ending: 'app.home_connect', expired: 'app.home_renew', none: 'app.home_trial' }
    for (const state of STATES) {
      const r = await show('card', state)
      expect(r.target.querySelector('.actions')?.textContent, state).toContain(want[state])
      r.stop()
    }
  })

  it('чтение отдаёт пример, действие не завершается и в сеть не идёт', async () => {
    const { ctx } = previewApp({ style: 'wallet', t, palette, now })
    expect((await ctx.ep.tariffs()).tariffs.length).toBeGreaterThan(0)
    expect((await ctx.ep.devices()).devices).toHaveLength(2)
    expect((await ctx.ep.me()).style).toBe('wallet')
    let done = 0
    for (const call of [ctx.ep.buy(1, 30, 25_000, 'k'), ctx.ep.trial(), ctx.ep.deleteDevice('sample-1'), ctx.ep.promo('CODE')]) {
      void call.then(() => done++, () => done++)
    }
    ctx.router.go('/buy')
    await ctx.session.logout(true)
    await settle()
    expect(done).toBe(0)
    let path = ''
    ctx.router.path.subscribe((p) => (path = p))()
    expect(path).toBe('/')
    untouched()
  })

  it('история и друзья на примере: главная каждого вида показывает последние движения без запросов', async () => {
    const { ctx } = previewApp({ style: 'card', t, palette, now })
    expect((await ctx.ep.history()).items.map((i) => i.reason)).toEqual(['buy', 'topup', 'referral'])
    expect((await ctx.ep.ref()).invited).toBe(3)
    expect((await ctx.ep.gifts()).gifts).toEqual([])
    expect(previewData({ style: 'card', t, palette, state: 'none', now }).history.items).toEqual([])
    for (const style of STYLE_NAMES) {
      const r = await show(style, 'active')
      expect(r.target.textContent, style).toContain('app.reason_buy')
      untouched()
      r.stop()
    }
  })

  it('название сервиса меняется на главной каждого вида без перезапуска экрана', async () => {
    for (const style of STYLE_NAMES) {
      const r = await show(style, 'active')
      const home = r.target.querySelector('.home')
      r.rename('Тундра')
      await settle()
      expect(r.target.textContent, style).toContain('Тундра')
      expect(r.target.textContent, style).not.toContain('Сеть')
      expect(r.target.querySelector('.home'), style).toBe(home)
      untouched()
      r.stop()
    }
  })

  it('ответ примера нельзя испортить: каждое чтение отдаёт свою копию', async () => {
    const { ctx } = previewApp({ style: 'aura', t, palette, now })
    const a = await ctx.ep.tariffs()
    a.tariffs.length = 0
    expect((await ctx.ep.tariffs()).tariffs.length).toBeGreaterThan(0)
  })
})
