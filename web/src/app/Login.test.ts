import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, NetworkError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { flushSync, render } from '../lib/testing/mountTexts'
import type { ErrorBody, LoginPollResponse, LoginStartResponse } from '../lib/types.gen'
import Login from './Login.svelte'

const start = golden<LoginStartResponse>('login_start')
const dict = {
  'app.login_title': 'Вход',
  'app.login_rejected': 'Вход отклонён, начните заново',
  'app.login_expired': 'Время вышло, начните заново',
  'app.login_restart': 'Начать заново',
  'app.login_button': 'Войти через Telegram',
  'app.login_waiting': 'Ждём подтверждения',
}

let stop: (() => void) | undefined
beforeEach(() => {
  vi.useFakeTimers({ now: new Date('2026-03-10T12:00:00Z') })
})
afterEach(() => {
  stop?.()
  vi.useRealTimers()
})

function show(polls: LoginPollResponse[], over: Record<string, unknown> = {}) {
  const queue = [...polls]
  const ep = {
    loginStart: vi.fn(async () => start),
    loginPoll: vi.fn(async () => queue.shift() ?? golden<LoginPollResponse>('login_pending')),
    ...over,
  }
  const onDone = vi.fn()
  const r = render(Login, { ep, onDone, every: 1000 } as never, dict)
  stop = r.unmount
  return { ...r, ep, onDone }
}

async function tick(ms: number) {
  await vi.advanceTimersByTimeAsync(ms)
  flushSync()
}

describe('Login: вход в браузере', () => {
  it('показывает код и кнопку на бота, скрипт Telegram не нужен', async () => {
    const { root } = show([])
    await tick(0)
    expect(root.querySelector('[data-testid=code]')?.textContent).toBe('42')
    const a = root.querySelector('a.btn') as HTMLAnchorElement
    expect(a.href).toBe('https://t.me/worker_bot?start=web_NONCE')
    expect(a.rel).toContain('noopener')
    expect(document.querySelector('script[src*="telegram"]')).toBeNull()
  })

  it('опрашивает раз в паузу, подтверждённый вход зовёт onDone', async () => {
    const { ep, onDone } = show([golden('login_pending'), golden('login_confirmed')])
    await tick(0)
    await tick(1000)
    expect(onDone).not.toHaveBeenCalled()
    await tick(1000)
    expect(ep.loginPoll).toHaveBeenCalledWith('LOGIN-ID')
    expect(onDone).toHaveBeenCalledTimes(1)
    await tick(5000)
    expect(ep.loginPoll).toHaveBeenCalledTimes(2) // после входа опрос остановлен
  })

  it('отклонённый вход: сообщение и «Начать заново»', async () => {
    const { root, ep } = show([golden('login_rejected')])
    await tick(0)
    await tick(1000)
    expect(root.textContent).toContain('Вход отклонён, начните заново')
    expect(root.querySelector('[data-testid=code]')).toBeNull()
    ;(root.querySelector('button') as HTMLButtonElement).click()
    await tick(0)
    expect(ep.loginStart).toHaveBeenCalledTimes(2)
    expect(root.querySelector('[data-testid=code]')).not.toBeNull()
  })

  it('истёкший запрос: предлагает начать заново', async () => {
    const { root } = show([golden('login_expired')])
    await tick(0)
    await tick(1000)
    expect(root.textContent).toContain('Время вышло, начните заново')
  })

  it('по часам тоже истекает, если ответа не было', async () => {
    const { root } = show([])
    await tick(0)
    await tick(5 * 60 * 1000 + 2000)
    expect(root.textContent).toContain('Время вышло, начните заново')
  })

  it('часы устройства спешат: опрос идёт, вход проходит', async () => {
    vi.setSystemTime(new Date('2026-03-10T12:06:00Z')) // сервер выдал вход в 12:00, срок по его часам 12:05
    const { ep, onDone } = show([golden('login_confirmed')])
    await tick(0)
    await tick(1000)
    expect(ep.loginPoll).toHaveBeenCalledWith('LOGIN-ID')
    expect(onDone).toHaveBeenCalledTimes(1)
  })

  it('окно ожидания считается от ответа сервера, а не по часам устройства', async () => {
    vi.setSystemTime(new Date('2026-03-10T12:04:00Z'))
    const { root } = show([])
    await tick(0)
    await tick(4 * 60 * 1000)
    expect(root.textContent).not.toContain('Время вышло, начните заново')
    expect(root.querySelector('[data-testid=code]')).not.toBeNull()
    await tick(60 * 1000 + 2000)
    expect(root.textContent).toContain('Время вышло, начните заново')
  })

  it('связь моргнула во время опроса: опрос продолжается', async () => {
    const polls = [() => Promise.reject(new NetworkError()), () => Promise.resolve(golden<LoginPollResponse>('login_confirmed'))]
    const ep = { loginStart: vi.fn(async () => start), loginPoll: vi.fn(() => (polls.shift() ?? polls[0])!()) }
    const onDone = vi.fn()
    stop = render(Login, { ep, onDone, every: 1000 } as never, dict).unmount
    await tick(0)
    await tick(1000)
    await tick(1000)
    expect(onDone).toHaveBeenCalled()
  })

  it('запуск входа не удался: текст ошибки сервера и повтор', async () => {
    const e = golden<ErrorBody>('error_not_found')
    const { root, ep } = show([], { loginStart: vi.fn().mockRejectedValueOnce(new ApiError(429, { ...e, text: 'Слишком много попыток' })).mockResolvedValue(start) })
    await tick(0)
    expect(root.textContent).toContain('Слишком много попыток')
    ;(root.querySelector('button') as HTMLButtonElement).click()
    await tick(0)
    expect(root.querySelector('[data-testid=code]')).not.toBeNull()
    expect(ep.loginStart).toHaveBeenCalledTimes(2)
  })

  it('кабинет выключен владельцем (отказ 4xx): текст сервера без «Повторить»', async () => {
    const e = golden<ErrorBody>('error_not_found')
    const { root } = show([], { loginStart: vi.fn().mockRejectedValue(new ApiError(403, { ...e, code: 'E1007', text: 'Этот раздел сейчас недоступен' })) })
    await tick(0)
    expect(root.textContent).toContain('Этот раздел сейчас недоступен')
    expect(root.querySelector('button')).toBeNull()
  })
})

describe('Login: вход по почте', () => {
  const methodsDict = { ...dict, 'app.login_use_email': 'Войти по почте', 'app.login_use_tg': 'Войти через Telegram', 'app.email_label': 'Ваша почта' }

  function showWith(email: boolean) {
    const ep = {
      loginStart: vi.fn(async () => start),
      loginPoll: vi.fn(async () => golden<LoginPollResponse>('login_pending')),
      loginMethods: vi.fn(async () => golden<{ email: boolean }>(email ? 'login_methods_email' : 'login_methods_telegram')),
      emailStart: vi.fn(),
      emailVerify: vi.fn(),
    }
    const r = render(Login, { ep, onDone: vi.fn(), every: 1000 } as never, methodsDict)
    stop = r.unmount
    return { ...r, ep }
  }

  it('почта выключена: переключателя нет', async () => {
    const { root } = showWith(false)
    await tick(0)
    expect(root.textContent).not.toContain('Войти по почте')
  })

  it('почта включена: можно перейти к ней и вернуться к Telegram', async () => {
    const { root, ep } = showWith(true)
    await tick(0)
    const toggle = () => [...root.querySelectorAll('button')].find((b) => /Войти по почте|Войти через Telegram/.test(b.textContent ?? '')) as HTMLButtonElement
    toggle().click()
    await tick(0)
    expect(root.querySelector('input[type=email]')).not.toBeNull()
    expect(root.querySelector('[data-testid=code]')).toBeNull()
    const polls = ep.loginPoll.mock.calls.length
    await tick(5000)
    expect(ep.loginPoll.mock.calls.length).toBe(polls) // пока вводят почту, бота не опрашиваем
    toggle().click()
    await tick(0)
    expect(root.querySelector('[data-testid=code]')).not.toBeNull()
    expect(ep.loginStart).toHaveBeenCalledTimes(2)
  })
})
