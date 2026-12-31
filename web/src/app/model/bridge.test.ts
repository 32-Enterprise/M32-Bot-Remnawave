import { writable } from 'svelte/store'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../../lib/api'
import type { MeResponse } from '../../lib/types.gen'
import { createLoader, type Loader } from '../../lib/view'
import type { SessionState } from '../session'
import { bridgeError, designFailed, sessionMe, watched } from './bridge'
import { FreeTrial } from './trial.svelte'
import { testDeps } from './testDeps'

describe('модель моста своего дизайна', () => {
  it('главная сессии: после входа заново мост видит новый загрузчик', async () => {
    const first = createLoader(async () => ({ lang: 'ru' }) as MeResponse)
    const second = createLoader(async () => ({ lang: 'en' }) as MeResponse)
    await Promise.all([first.reload(), second.reload()])
    const state = writable<SessionState>('ready')
    const revision = writable(0)
    const session: { state: typeof state; revision: typeof revision; me: Loader<MeResponse> | null } = { state, revision, me: first }
    const me = sessionMe(session)
    const seen: string[] = []
    const off = me.subscribe((v) => v.status === 'ready' && seen.push(v.data.lang))
    session.me = second
    revision.set(1)
    off()
    expect(seen).toEqual(['ru', 'en'])
  })

  it('поток через мост: отказ сервера кодом, переход не уходит в роутер кабинета', async () => {
    const { d, go } = testDeps({ trial: vi.fn(async () => Promise.reject(new ApiError(409, { code: 'E3005', text: 'Пробный уже был' }))) })
    const w = watched(d)
    const f = new FreeTrial(w.d)
    await f.start()
    expect(w.failure().e).toEqual({ code: 'E3005', text: 'Пробный уже был' })
    const ok = watched(testDeps({ trial: vi.fn(async () => ({}) as never) }).d)
    await new FreeTrial(ok.d).start()
    expect(ok.d.router.last()).toBe('/connect')
    expect(go).not.toHaveBeenCalled()
  })

  it('недостача денег идёт дизайну с суммами', () => {
    const e = new ApiError(402, { code: 'E2001', text: 'Не хватает', money: { price: 34_900, balance: 100, missing: 34_800 } })
    expect(bridgeError(e, (k) => k)).toEqual({ code: 'E2001', text: 'Не хватает', money: { price: 34_900, balance: 100, missing: 34_800 } })
  })

  it('отказ «подпишитесь на канал» идёт дизайну со ссылкой на канал', () => {
    const e = new ApiError(409, { code: 'E3011', text: 'Подпишитесь', channel: { url: 'https://t.me/news' } })
    expect(bridgeError(e, (k) => k)).toEqual({ code: 'E3011', text: 'Подпишитесь', channel: { url: 'https://t.me/news' } })
  })

  it('сбой дизайна уходит на сервер, обрыв связи не ошибка', async () => {
    const designLog = vi.fn(async () => Promise.reject(new Error('offline')))
    designFailed({ ep: { designLog } as never }, 'load')
    await Promise.resolve()
    expect(designLog).toHaveBeenCalledWith('load')
  })
})
