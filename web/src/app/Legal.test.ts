import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '../lib/api'
import { flushSync, fakeApp, render } from '../lib/testing/mountTexts'
import { golden } from '../lib/testing/golden'
import type { MeResponse } from '../lib/types.gen'
import Legal from './Legal.svelte'

const dict = {
  'app.legal_title': 'Оферта и политика',
  'app.legal_text': 'Примите условия, чтобы покупать.',
  'app.legal_offer': 'Оферта',
  'app.legal_privacy': 'Политика',
  'app.legal_accept': 'Согласен',
  'app.legal_help': 'Помощь',
  'app.offline': 'Нет связи',
}

let stop: (() => void) | undefined
afterEach(() => stop?.())

async function show(me: MeResponse, ep: Record<string, unknown> = {}, win?: Window) {
  const f = fakeApp(me, ep as never, win ? { win } : {})
  await f.loader.reload()
  const r = render(Legal, {}, dict, f.extra)
  stop = r.unmount
  return { ...r, ...f }
}

describe('Legal', () => {
  it('ссылки на оферту и политику и кнопка согласия', async () => {
    const { root } = await show(golden<MeResponse>('me_legal_needed'))
    const links = [...root.querySelectorAll('a')].map((a) => a.getAttribute('href'))
    expect(links).toEqual(['https://example.com/offer', 'https://example.com/privacy'])
    expect([...root.querySelectorAll('button')].map((b) => b.textContent?.trim())).toContain('Согласен')
  })

  it('согласие отправляет показанную версию и обновляет главную', async () => {
    const legalAccept = vi.fn(async () => ({}))
    const { root, loader } = await show(golden<MeResponse>('me_legal_needed'), { legalAccept })
    const refresh = vi.spyOn(loader, 'refresh')
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Согласен')?.click()
    flushSync()
    await vi.waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(legalAccept).toHaveBeenCalledWith('2026-12')
  })

  it('отказ сервера показывает ошибку с кодом', async () => {
    const legalAccept = vi.fn(async () => Promise.reject(new ApiError(400, { code: 'E1003', text: 'Неверные данные', details: null } as never)))
    const { root } = await show(golden<MeResponse>('me_legal_needed'), { legalAccept })
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Согласен')?.click()
    await vi.waitFor(() => expect(root.querySelector('[role=alert]')?.textContent).toContain('E1003'))
  })

  it('помощь открывает чат бота', async () => {
    const open = vi.fn()
    const { root } = await show(golden<MeResponse>('me_legal_needed'), {}, { open } as unknown as Window)
    ;[...root.querySelectorAll('button')].find((b) => b.textContent === 'Помощь')?.click()
    expect(open).toHaveBeenCalled()
  })
})
