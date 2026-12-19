import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { flushSync, render } from '../lib/testing/mountTexts'
import type { ErrorBody } from '../lib/types.gen'
import LoginEmail from './LoginEmail.svelte'

const dict = {
  'app.email_label': 'Ваша почта',
  'app.email_send': 'Получить код',
  'app.email_sent': 'Мы отправили код на {email}.',
  'app.email_code_label': 'Код из письма',
  'app.email_confirm': 'Войти',
  'app.email_other': 'Другая почта',
}

let stop: (() => void) | undefined
afterEach(() => stop?.())

function show(over: Record<string, unknown> = {}) {
  const ep = {
    emailStart: vi.fn(async () => golden<Record<string, never>>('email_start')),
    emailVerify: vi.fn(async () => golden<Record<string, never>>('email_verify')),
    ...over,
  }
  const onDone = vi.fn()
  const r = render(LoginEmail, { ep, onDone } as never, dict)
  stop = r.unmount
  return { ...r, ep, onDone }
}

async function type(root: HTMLElement, selector: string, value: string) {
  const input = root.querySelector(selector) as HTMLInputElement
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  flushSync()
}

async function submit(root: HTMLElement) {
  ;(root.querySelector('form') as HTMLFormElement).dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  await Promise.resolve()
  await Promise.resolve()
  flushSync()
}

describe('LoginEmail: вход по почте', () => {
  it('просит почту, потом код, и зовёт onDone', async () => {
    const { root, ep, onDone } = show()
    await type(root, 'input[type=email]', ' ivan@example.com ')
    await submit(root)
    expect(ep.emailStart).toHaveBeenCalledWith('ivan@example.com', expect.any(String))
    expect(root.textContent).toContain('Мы отправили код на ivan@example.com.')
    await type(root, 'input.code', '123456')
    await submit(root)
    const [, lang] = ep.emailStart.mock.calls[0] as unknown as [string, string]
    expect(ep.emailVerify).toHaveBeenCalledWith('ivan@example.com', '123456', lang)
    expect(onDone).toHaveBeenCalledTimes(1)
  })

  it('кнопка кода закрыта, пока в нём не шесть цифр', async () => {
    const { root } = show()
    await type(root, 'input[type=email]', 'a@b.cc')
    await submit(root)
    const btn = root.querySelector('button[type=submit]') as HTMLButtonElement
    expect(btn.disabled).toBe(true)
    await type(root, 'input.code', '12345')
    expect(btn.disabled).toBe(true)
    await type(root, 'input.code', '123456')
    expect(btn.disabled).toBe(false)
  })

  it('неверный код: текст ошибки сервера, onDone не зовётся', async () => {
    const e = golden<ErrorBody>('error_bad_email')
    const emailVerify = vi.fn().mockRejectedValue(new ApiError(400, { ...e, text: 'Код неверный' }))
    const { root, onDone } = show({ emailVerify })
    await type(root, 'input[type=email]', 'a@b.cc')
    await submit(root)
    await type(root, 'input.code', '000000')
    await submit(root)
    expect(root.querySelector('[role=alert]')?.textContent).toBe('Код неверный')
    expect(onDone).not.toHaveBeenCalled()
  })

  it('неверный адрес: ошибка на первом шаге, до кода не доходит', async () => {
    const e = golden<ErrorBody>('error_bad_email')
    const { root } = show({ emailStart: vi.fn().mockRejectedValue(new ApiError(400, e)) })
    await type(root, 'input[type=email]', 'bad')
    await submit(root)
    expect(root.querySelector('[role=alert]')).not.toBeNull()
    expect(root.querySelector('input.code')).toBeNull()
  })

  it('«Другая почта» возвращает к адресу', async () => {
    const { root } = show()
    await type(root, 'input[type=email]', 'a@b.cc')
    await submit(root)
    const other = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Другая почта') as HTMLButtonElement
    other.click()
    flushSync()
    expect(root.querySelector('input[type=email]')).not.toBeNull()
  })
})
