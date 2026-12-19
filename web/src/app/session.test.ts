import { get } from 'svelte/store'
import { describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../lib/api'
import { createTexts } from '../lib/texts'
import { golden } from '../lib/testing/golden'
import type { ErrorBody, MeResponse, SessionResponse, TextsResponse } from '../lib/types.gen'
import type { Endpoints } from './endpoints'
import { createSession } from './session'

const me = golden<MeResponse>('me_with_sub')
const texts = golden<TextsResponse>('texts_en')

function err(status: number, code: string): ApiError {
  const base = golden<ErrorBody>('error_not_found')
  return new ApiError(status, { ...base, code })
}

function fakeEp(over: Partial<Endpoints> = {}): Endpoints {
  return {
    texts: vi.fn(async () => texts),
    me: vi.fn(async () => me),
    sessionTg: vi.fn(async (): Promise<SessionResponse> => ({ token: 'tg-token', lang: 'ru', expires_at: '2026-03-11T12:00:00Z' })),
    logout: vi.fn(async () => ({})),
    logoutAll: vi.fn(async () => ({})),
    ...over,
  } as unknown as Endpoints
}

function memStorage(init: Record<string, string> = {}) {
  const m = new Map(Object.entries(init))
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), removeItem: (k: string) => void m.delete(k), m }
}

/** Данные запуска Mini App от Telegram с этим ID. */
function launch(id: number): string {
  return `query_id=x&user=${encodeURIComponent(JSON.stringify({ id, first_name: 'A' }))}&auth_date=1&hash=y`
}

function make(ep: Endpoints, initData: string | null = null, storage = memStorage()) {
  const s = createSession({ initData, storage, texts: createTexts() })
  s.attach(ep)
  return { s, storage }
}

/** sessionStorage вкладки, где прошлая загрузка страницы вошла по данным запуска Telegram id и получила token. */
async function remembered(id: number, token: string) {
  const storage = memStorage()
  const ep = fakeEp({ sessionTg: vi.fn(async () => ({ token, lang: 'ru', expires_at: '2026-03-11T12:00:00Z' })) })
  await make(ep, launch(id), storage).s.boot()
  return storage
}

describe('вход в Mini App', () => {
  it('меняет initData на токен, запоминает его и открывает кабинет', async () => {
    const ep = fakeEp()
    const { s, storage } = make(ep, launch(1))
    await s.boot()
    expect(ep.sessionTg).toHaveBeenCalledWith(launch(1))
    expect(get(s.state)).toBe('ready')
    expect(s.token()).toBe('tg-token')
    expect(make(fakeEp(), launch(1), storage).s.token()).toBe('tg-token')
  })

  it('забаненный видит блокировку', async () => {
    const ep = fakeEp({ sessionTg: vi.fn(async () => Promise.reject(err(403, 'E3006'))) })
    const { s } = make(ep, 'x')
    await s.boot()
    expect(get(s.state)).toBe('banned')
  })

  it('данные запуска устарели или подделаны: понятный экран «откройте кабинет из бота заново»', async () => {
    const ep = fakeEp({ sessionTg: vi.fn(async () => Promise.reject(err(401, 'E6040'))) })
    const { s } = make(ep, 'x')
    await s.boot()
    expect(get(s.state)).toBe('stale')
  })

  it('сеть недоступна при входе: «Нет связи» с повтором, а не экран про устаревшие данные', async () => {
    const ep = fakeEp({ sessionTg: vi.fn(async () => Promise.reject(new NetworkError())) })
    const { s } = make(ep, 'x')
    await s.boot()
    expect(get(s.state)).toBe('failed')
    expect(get(s.failure)).toEqual({ status: 'offline' })
  })

  it('токен из sessionStorage ещё жив: используется он, данные запуска не тратятся', async () => {
    const ep = fakeEp()
    const { s } = make(ep, launch(1), await remembered(1, 'old'))
    await s.boot()
    expect(get(s.state)).toBe('ready')
    expect(ep.sessionTg).not.toHaveBeenCalled()
    expect(s.token()).toBe('old')
  })

  it('токен из sessionStorage не признан (401): входим заново по данным запуска', async () => {
    let first = true
    const ep = fakeEp({ me: vi.fn(async () => (first ? ((first = false), Promise.reject(err(401, 'E6008'))) : me)) })
    const { s, storage } = make(ep, launch(1), await remembered(1, 'old'))
    await s.boot()
    expect(ep.sessionTg).toHaveBeenCalledTimes(1)
    expect(get(s.state)).toBe('ready')
    expect(make(fakeEp(), launch(1), storage).s.token()).toBe('tg-token')
  })

  it('устаревший токен и устаревшие данные запуска: экран «откройте заново»', async () => {
    const ep = fakeEp({
      me: vi.fn(async () => Promise.reject(err(401, 'E6008'))),
      sessionTg: vi.fn(async () => Promise.reject(err(401, 'E6040'))),
    })
    const { s } = make(ep, launch(1), await remembered(1, 'old'))
    await s.boot()
    expect(get(s.state)).toBe('stale')
  })

  it('401 посреди работы: вход тихо повторяется и экраны перечитываются', async () => {
    const ep = fakeEp()
    const { s } = make(ep, 'x')
    await s.boot()
    s.expired()
    s.expired() // второй 401 подряд не запускает второй вход
    await vi.waitFor(() => expect(get(s.revision)).toBe(1))
    expect(ep.sessionTg).toHaveBeenCalledTimes(2)
    expect(get(s.state)).toBe('ready')
  })

  it('токен из прошлой загрузки страницы берётся из sessionStorage', async () => {
    const { s } = make(fakeEp(), launch(1), await remembered(1, 'old'))
    expect(s.token()).toBe('old')
  })

  it('токен другого Telegram не открывает его кабинет: вход заново по данным запуска', async () => {
    const storage = await remembered(1, 'tok-u1')
    const ep = fakeEp() // me отдаёт кабинет по любому токену: каким токеном входить, решает страница
    const { s } = make(ep, launch(2), storage)
    await s.boot()
    expect(ep.sessionTg).toHaveBeenCalledWith(launch(2))
    expect(s.token()).toBe('tg-token')
  })

  it('токен без отметки Telegram при данных запуска не используется', async () => {
    const ep = fakeEp()
    const { s } = make(ep, launch(1), memStorage({ worker_token: 'old' }))
    expect(s.token()).toBeNull()
    await s.boot()
    expect(ep.sessionTg).toHaveBeenCalledTimes(1)
    expect(s.token()).toBe('tg-token')
  })
})

describe('вход в браузере', () => {
  it('есть cookie: кабинет открывается, токена в странице нет', async () => {
    const ep = fakeEp()
    const { s } = make(ep)
    await s.boot()
    expect(get(s.state)).toBe('ready')
    expect(s.token()).toBeNull()
    expect(ep.sessionTg).not.toHaveBeenCalled()
  })

  it('нет сессии: нужен вход', async () => {
    const ep = fakeEp({ me: vi.fn(async () => Promise.reject(err(401, 'E6008'))) })
    const { s } = make(ep)
    await s.boot()
    expect(get(s.state)).toBe('login')
  })

  it('401 посреди работы возвращает на вход', async () => {
    const { s } = make(fakeEp())
    await s.boot()
    s.expired()
    expect(get(s.state)).toBe('login')
  })

  it('401 при самой загрузке не считается «сессия кончилась» дважды', async () => {
    const ep = fakeEp({
      me: vi.fn(async () => {
        s.expired() // api зовёт onUnauthorized на 401 до того, как boot разберёт ответ
        return Promise.reject(err(401, 'E6008'))
      }),
    })
    const { s } = make(ep)
    await s.boot()
    expect(get(s.state)).toBe('login')
  })

  it('сеть недоступна: «Нет связи» с повтором, а не вход', async () => {
    const ep = fakeEp({ me: vi.fn(async () => Promise.reject(new NetworkError())) })
    const { s } = make(ep)
    await s.boot()
    expect(get(s.state)).toBe('failed')
    expect(get(s.failure)).toEqual({ status: 'offline' })
  })

  it('после подтверждения входа кабинет открывается', async () => {
    let signedIn = false
    const ep = fakeEp({ me: vi.fn(async () => (signedIn ? me : Promise.reject(err(401, 'E6008')))) })
    const { s } = make(ep)
    await s.boot()
    signedIn = true
    await s.loggedIn()
    expect(get(s.state)).toBe('ready')
  })

  it('выход: просит сервер, забывает токен и показывает вход, даже если сеть упала', async () => {
    const ep = fakeEp({ logout: vi.fn(async () => Promise.reject(err(401, 'E6008'))) })
    const { s } = make(ep)
    await s.boot()
    await s.logout(false)
    expect(get(s.state)).toBe('login')
    await s.logout(true)
    expect(ep.logoutAll).toHaveBeenCalled()
  })
})

describe('тексты', () => {
  it('после входа перечитываются, если язык абонента не тот, что был', async () => {
    const ep = fakeEp()
    const { s } = make(ep)
    await s.boot()
    // me.lang = ru, а тексты пришли английские: страница просит их заново уже с сессией
    expect(ep.texts).toHaveBeenCalledTimes(2)
    expect(get(s.state)).toBe('ready')
  })
})
