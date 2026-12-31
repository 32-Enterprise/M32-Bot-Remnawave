import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Component } from 'svelte'
import { ApiError } from '../lib/api'
import { golden } from '../lib/testing/golden'
import { fakeApp, flushSync, render } from '../lib/testing/mountTexts'
import type { ErrorBody, LinkTgResponse, MeResponse } from '../lib/types.gen'
import Link from './Link.svelte'

const dict = {
  'app.link_title': 'Вход и аккаунт',
  'app.link_email_title': 'Почта',
  'app.link_email_none': 'Почта не привязана. Привяжите её, чтобы входить без Telegram и получать письма.',
  'app.link_email_off': 'Вход по почте сейчас недоступен.',
  'app.link_email_set': 'Привязана: {email}',
  'app.link_email_confirm': 'Привязать почту',
  'app.link_email_done': 'Почта привязана',
  'app.link_tg_title': 'Telegram',
  'app.link_tg_none': 'Telegram не привязан.',
  'app.link_tg_set': 'Telegram привязан',
  'app.link_tg_named': 'Telegram привязан: @{name}',
  'app.link_tg_undo_hint': 'Отмените до {time}.',
  'app.link_tg_undo': 'Отменить привязку',
  'app.link_tg_button': 'Привязать Telegram',
  'app.link_tg_wait': 'Откройте бота и нажмите «Да, это я».',
  'app.link_tg_open': 'Открыть бота',
  'app.link_tg_check': 'Готово, проверить',
  'app.email_label': 'Ваша почта',
  'app.email_send': 'Получить код',
  'app.email_sent': 'Код отправлен на {email}.',
  'app.email_code_label': 'Код из письма',
  'app.email_other': 'Другая почта',
  'app.link_mail_title': 'Письма',
  'app.link_mail_copy': 'Дублировать на почту',
  'app.link_mail_off': 'Вы отписаны от напоминаний.',
  'app.link_mail_on': 'Вернуть напоминания',
  'app.link_mail_unsub': 'Отписаться от напоминаний',
}

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  window.location.hash = ''
})

async function show(me: MeResponse, ep: Record<string, unknown>) {
  const f = fakeApp(me, ep as never)
  await f.loader.reload()
  const r = render(Link as unknown as Component<Record<string, unknown>>, {}, dict, f.extra)
  stop = r.unmount
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
  return { ...r, loader: f.loader }
}

async function type(root: HTMLElement, selector: string, value: string) {
  const input = root.querySelector(selector) as HTMLInputElement
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  flushSync()
}

async function submit(root: HTMLElement) {
  ;(root.querySelector('form') as HTMLFormElement).dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  await new Promise((res) => setTimeout(res, 0))
  flushSync()
}

const tgUser = () => ({ ...golden<MeResponse>('me_with_sub'), email: '', has_telegram: true, email_on: true })

describe('Link: вход и аккаунт', () => {
  it('аккаунт из бота: привязка почты кодом из письма', async () => {
    const linkEmailStart = vi.fn(async () => ({}))
    const linkEmailVerify = vi.fn(async () => ({}))
    const { root, loader } = await show(tgUser(), { linkEmailStart, linkEmailVerify })
    expect(root.textContent).toContain('Telegram привязан')
    await type(root, 'input[type=email]', ' me@example.com ')
    await submit(root)
    expect(linkEmailStart).toHaveBeenCalledWith('me@example.com')
    expect(root.textContent).toContain('Код отправлен на me@example.com.')
    const reload = vi.spyOn(loader, 'refresh')
    await type(root, 'input.code', '123456')
    await submit(root)
    expect(linkEmailVerify).toHaveBeenCalledWith('me@example.com', '123456')
    expect(reload).toHaveBeenCalled()
  })

  it('почта выключена: формы нет, экран говорит, что вход по почте недоступен, и не зовёт привязать', async () => {
    const { root } = await show({ ...tgUser(), email_on: false }, {})
    expect(root.querySelector('input[type=email]')).toBeNull()
    expect(root.textContent).toContain('Вход по почте сейчас недоступен.')
    expect(root.textContent).not.toContain('Привяжите')
  })

  it('ошибка сервера показывается текстом, переход к коду не происходит', async () => {
    const e = golden<ErrorBody>('error_bad_email')
    const linkEmailStart = vi.fn().mockRejectedValue(new ApiError(409, { ...e, text: 'Занято' }))
    const { root } = await show(tgUser(), { linkEmailStart })
    await type(root, 'input[type=email]', 'me@example.com')
    await submit(root)
    expect(root.querySelector('[role=alert]')?.textContent).toBe('Занято')
    expect(root.querySelector('input.code')).toBeNull()
  })

  it('почтовый аккаунт: Telegram привязывается через ссылку в бота', async () => {
    const linkTg = vi.fn(async () => golden<LinkTgResponse>('link_tg'))
    const { root } = await show(golden<MeResponse>('me_email_only'), { linkTg })
    expect(root.textContent).toContain('Привязана: mail@example.com')
    expect(root.querySelector('input[type=email]')).toBeNull()
    const button = [...root.querySelectorAll('button')].find((b) => b.textContent === 'Привязать Telegram') as HTMLButtonElement
    button.click()
    await new Promise((res) => setTimeout(res, 0))
    flushSync()
    expect(linkTg).toHaveBeenCalledTimes(1)
    expect(root.textContent).toContain('нажмите «Да, это я»')
    expect([...root.querySelectorAll('button')].some((b) => b.textContent === 'Готово, проверить')).toBe(true)
  })

  it('оба канала привязаны: кнопок привязки нет', async () => {
    const { root } = await show({ ...tgUser(), email: 'a@b.cc' }, {})
    expect(root.textContent).toContain('Привязана: a@b.cc')
    expect(root.textContent).toContain('Telegram привязан')
    expect([...root.querySelectorAll('button')].filter((b) => /Привязать/.test(b.textContent ?? ''))).toHaveLength(0)
  })
})

describe('Link: письма', () => {
  const withMail = () => ({ ...golden<MeResponse>('me_with_sub'), email: 'a@b.cc', has_telegram: true, email_on: true, notify_mail: false, mail_off: false })

  it('абонент с Telegram включает дублирование на почту', async () => {
    const notifyMail = vi.fn(async () => ({}))
    const { root, loader } = await show(withMail(), { notifyMail })
    const refresh = vi.spyOn(loader, 'refresh')
    const box = root.querySelector('input[type=checkbox]') as HTMLInputElement
    box.checked = true
    box.dispatchEvent(new Event('change', { bubbles: true }))
    await new Promise((res) => setTimeout(res, 0))
    expect(notifyMail).toHaveBeenCalledWith(true)
    expect(refresh).toHaveBeenCalled()
  })

  it('почтовый аккаунт без Telegram: выбора канала нет, отписка есть', async () => {
    const { root } = await show(golden<MeResponse>('me_email_only'), {})
    expect(root.querySelector('input[type=checkbox]')).toBeNull()
    expect(root.textContent).toContain('Отписаться от напоминаний')
  })

  it('отписка и возврат напоминаний', async () => {
    const mailSubscription = vi.fn(async () => ({}))
    const { root } = await show(withMail(), { mailSubscription })
    click(root, 'Отписаться от напоминаний')
    await new Promise((res) => setTimeout(res, 0))
    expect(mailSubscription).toHaveBeenCalledWith(false)
    const off = await show({ ...withMail(), mail_off: true }, { mailSubscription })
    expect(off.root.textContent).toContain('Вы отписаны')
    click(off.root, 'Вернуть напоминания')
    await new Promise((res) => setTimeout(res, 0))
    expect(mailSubscription).toHaveBeenCalledWith(true)
  })
})

function click(root: HTMLElement, text: string) {
  const b = [...root.querySelectorAll('button')].find((x) => x.textContent?.trim() === text)
  expect(b, `нет кнопки «${text}»`).toBeDefined()
  b?.click()
  flushSync()
}

describe('Link: отмена привязки Telegram', () => {
  it('свежая привязка: имя, срок и кнопка отмены', async () => {
    const unlinkTg = vi.fn(async () => ({}))
    const me = { ...golden<MeResponse>('me_tg_just_linked') }
    const { root, loader } = await show(me, { unlinkTg })
    expect(me.unlink_until).toBeTruthy()
    expect(root.textContent).toContain('Telegram привязан: @')
    const refresh = vi.spyOn(loader, 'refresh')
    click(root, 'Отменить привязку')
    await new Promise((res) => setTimeout(res, 0))
    expect(unlinkTg).toHaveBeenCalledTimes(1)
    expect(refresh).toHaveBeenCalled()
  })

  it('срок вышел: кнопки отмены нет', async () => {
    const { root } = await show({ ...golden<MeResponse>('me_tg_just_linked'), unlink_until: null }, {})
    expect([...root.querySelectorAll('button')].some((b) => b.textContent === 'Отменить привязку')).toBe(false)
  })
})
